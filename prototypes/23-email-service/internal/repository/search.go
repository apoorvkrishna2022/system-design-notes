package repository

import (
	"slices"
	"strings"
	"sync/atomic"

	"prototypes/23-email-service/internal/domain"
	"prototypes/23-email-service/internal/filter"
	"prototypes/23-email-service/internal/lsm"
)

// Terms are what an email can be found by: plain words from everywhere, plus
// field-qualified ones for from: and subject:.
func Terms(e domain.Email) []string {
	var out []string
	for _, w := range filter.Tokenize(e.From) {
		out = append(out, w, "from:"+w)
	}
	for _, w := range filter.Tokenize(e.Subject) {
		out = append(out, w, "subject:"+w)
	}
	out = append(out, filter.Tokenize(e.Body)...)
	for _, a := range e.Attachments {
		out = append(out, filter.Tokenize(a.Name)...)
	}
	slices.Sort(out)
	return slices.Compact(out)
}

// InvertedIndex maps word -> emails, in its own LSM tree because mail is indexed
// far more often than searched. Keys are user|term|emailID: a lookup is one
// prefix scan inside one user's data.
type InvertedIndex struct {
	db       *lsm.DB
	Examined atomic.Int64 // index entries read
}

func OpenInvertedIndex(dir string) (*InvertedIndex, error) {
	db, err := lsm.Open(dir, 512)
	return &InvertedIndex{db: db}, err
}

func (x *InvertedIndex) Close() { x.db.Close() }

func (x *InvertedIndex) write(user string, e domain.Email, v []byte) error {
	var batch []lsm.KV
	for _, t := range Terms(e) {
		batch = append(batch, lsm.KV{K: key(user, t, e.ID), V: v})
	}
	return x.db.Write(batch...)
}

func (x *InvertedIndex) Index(user string, e domain.Email) error  { return x.write(user, e, []byte{}) }
func (x *InvertedIndex) Remove(user string, e domain.Email) error { return x.write(user, e, nil) }

func (x *InvertedIndex) Lookup(user string, terms []string) ([]string, error) {
	var result []string
	for i, term := range terms {
		var ids []string
		for _, kv := range x.db.Scan(key(user, term, "")) {
			ids = append(ids, kv.K[strings.LastIndex(kv.K, sep)+1:])
		}
		x.Examined.Add(int64(len(ids)))
		if i == 0 {
			result = ids
		} else {
			result = intersect(result, ids)
		}
	}
	slices.Reverse(result) // email search sorts by time, not relevance
	return result, nil
}

// intersect walks two sorted lists together, O(n+m).
func intersect(a, b []string) []string {
	var out []string
	for i, j := 0, 0; i < len(a) && j < len(b); {
		switch {
		case a[i] < b[j]:
			i++
		case a[i] > b[j]:
			j++
		default:
			out = append(out, a[i])
			i, j = i+1, j+1
		}
	}
	return out
}

// ScanSearch is the naive alternative: no index, read every email and check.
// Writes are free; every search costs the whole mailbox.
type ScanSearch struct {
	Mail     MailRepository
	Examined atomic.Int64 // emails read
}

func (*ScanSearch) Index(string, domain.Email) error  { return nil }
func (*ScanSearch) Remove(string, domain.Email) error { return nil }

func (s *ScanSearch) Lookup(user string, terms []string) ([]string, error) {
	var out []string
	for _, folder := range domain.Folders {
		list, err := s.Mail.List(user, folder, "")
		if err != nil {
			return nil, err
		}
		for _, m := range list {
			e, err := s.Mail.Get(user, m.ID)
			if err != nil {
				return nil, err
			}
			s.Examined.Add(1)
			have := Terms(e)
			all := len(terms) > 0
			for _, t := range terms {
				_, found := slices.BinarySearch(have, t)
				all = all && found
			}
			if all {
				out = append(out, m.ID)
			}
		}
	}
	slices.Sort(out)
	slices.Reverse(out)
	return out, nil
}
