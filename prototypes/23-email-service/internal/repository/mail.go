package repository

import (
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"sync"

	"prototypes/23-email-service/internal/domain"
	"prototypes/23-email-service/internal/hashfn"
	"prototypes/23-email-service/internal/hashring"
	"prototypes/23-email-service/internal/lsm"
	"prototypes/23-email-service/internal/timeid"
)

// MailStore implements MailRepository as a wide-column store (Bigtable/Cassandra)
// would: the key starts with the partition key (user) followed by clustering
// columns, so each query is one sorted range scan inside one partition.
//
//	m|user|emailID                  the email itself
//	e|user|folder|r or u|emailID    emails_by_folder, denormalised into READ and
//	                                UNREAD tables (no filtering on other columns)
//	t|user|threadID|emailID         conversation view
//	id|user|in or out|Message-Id    unique Message-Id -> emailID
type MailStore struct {
	ring  *hashring.Ring
	parts []*Partition
	locks [64]sync.Mutex // striped per-user locks for read-modify-write
}

const sep = "\x00"

func key(parts ...string) string { return strings.Join(parts, sep) }

func OpenMailStore(dir string, partitions int) (*MailStore, error) {
	s := &MailStore{ring: hashring.New(partitions, 100)}
	for i := range partitions {
		p, err := openPartition(filepath.Join(dir, fmt.Sprintf("part%d", i)))
		if err != nil {
			return nil, err
		}
		s.parts = append(s.parts, p)
	}
	return s, nil
}

func (s *MailStore) Close() {
	for _, p := range s.parts {
		p.close()
	}
}

// PartitionOf tells which partition a user lives on.
func (s *MailStore) PartitionOf(user string) (int, *Partition) {
	i := s.ring.Lookup(user)
	return i, s.parts[i]
}

func (s *MailStore) partition(user string) *Partition {
	_, p := s.PartitionOf(user)
	return p
}

func (s *MailStore) lock(user string) func() {
	m := &s.locks[hashfn.FNV1a([]byte(user))%uint64(len(s.locks))]
	m.Lock()
	return m.Unlock
}

func folderKey(user string, e domain.Email) string {
	flag := "u"
	if e.Read {
		flag = "r"
	}
	return key("e", user, e.Folder, flag, e.ID)
}

func idKey(user string, outgoing bool, messageID string) string {
	dir := "in"
	if outgoing {
		dir = "out"
	}
	return key("id", user, dir, messageID)
}

func rows(user string, e domain.Email) []lsm.KV {
	full, _ := json.Marshal(e) // plain structs: cannot fail
	sum, _ := json.Marshal(domain.Summary{ID: e.ID, From: e.From, Subject: e.Subject, Read: e.Read})
	return []lsm.KV{
		{K: key("m", user, e.ID), V: full},
		{K: folderKey(user, e), V: sum},
		{K: key("t", user, e.ThreadID, e.ID), V: []byte{}},
	}
}

func (s *MailStore) Add(user string, e domain.Email) (domain.Email, bool, error) {
	defer s.lock(user)()
	p := s.partition(user)
	unique := idKey(user, e.Outgoing, e.MessageID)
	id, ok, err := p.get(unique)
	if err != nil {
		return e, false, err
	}
	if ok {
		old, err := s.Get(user, string(id))
		return old, true, err
	}
	e.ID = timeid.New()
	if e.ThreadID == "" {
		e.ThreadID = e.ID
	}
	return e, false, p.write(append(rows(user, e), lsm.KV{K: unique, V: []byte(e.ID)})...)
}

func (s *MailStore) Get(user, id string) (domain.Email, error) {
	var e domain.Email
	raw, ok, err := s.partition(user).get(key("m", user, id))
	if err != nil {
		return e, err
	}
	if !ok {
		return e, domain.ErrNotFound
	}
	return e, json.Unmarshal(raw, &e)
}

func (s *MailStore) FindByMessageID(user, messageID string) (domain.Email, error) {
	for _, outgoing := range []bool{false, true} {
		id, ok, err := s.partition(user).get(idKey(user, outgoing, messageID))
		if err != nil {
			return domain.Email{}, err
		}
		if ok {
			e, err := s.Get(user, string(id))
			if !errors.Is(err, domain.ErrNotFound) {
				return e, err
			}
		}
	}
	return domain.Email{}, domain.ErrNotFound
}

func (s *MailStore) List(user, folder, filter string) ([]domain.Summary, error) {
	prefix := key("e", user, folder, "")
	switch filter {
	case "read":
		prefix = key("e", user, folder, "r", "")
	case "unread":
		prefix = key("e", user, folder, "u", "")
	}
	kvs, err := s.partition(user).scan(prefix)
	out := make([]domain.Summary, 0, len(kvs))
	for _, kv := range kvs {
		var m domain.Summary
		if err := json.Unmarshal(kv.V, &m); err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	slices.SortFunc(out, func(a, b domain.Summary) int { return strings.Compare(b.ID, a.ID) })
	return out, err
}

// Update moves an email between folders or flips read/unread. The data is
// denormalised, so the old row is deleted and a new one written in one batch.
func (s *MailStore) Update(user, id string, change func(*domain.Email)) (domain.Email, error) {
	defer s.lock(user)()
	e, err := s.Get(user, id)
	if err != nil {
		return e, err
	}
	old := folderKey(user, e)
	change(&e)
	batch := rows(user, e)
	if old != folderKey(user, e) {
		batch = append(batch, lsm.KV{K: old})
	}
	return e, s.partition(user).write(batch...)
}

// Delete removes the email permanently.
func (s *MailStore) Delete(user, id string) (domain.Email, error) {
	defer s.lock(user)()
	e, err := s.Get(user, id)
	if err != nil {
		return e, err
	}
	return e, s.partition(user).write(
		lsm.KV{K: key("m", user, id)},
		lsm.KV{K: folderKey(user, e)},
		lsm.KV{K: key("t", user, e.ThreadID, id)},
		lsm.KV{K: idKey(user, e.Outgoing, e.MessageID)},
	)
}

func (s *MailStore) Thread(user, threadID string) ([]domain.Email, error) {
	kvs, err := s.partition(user).scan(key("t", user, threadID, ""))
	var out []domain.Email
	for _, kv := range kvs {
		e, err := s.Get(user, kv.K[strings.LastIndex(kv.K, sep)+1:])
		if err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, err
}
