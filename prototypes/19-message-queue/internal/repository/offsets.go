package repository

import (
	"encoding/json"
	"os"
	"strconv"

	"prototypes/19-message-queue/internal/domain"
)

// Topic is an append-only key/value stream that can be replayed.
type Topic interface {
	Publish(key string, value []byte) error
	Scan(func(key string, value []byte)) error
}

// TopicOffsets keeps offsets in a replicated topic (like Kafka's
// __consumer_offsets), so they survive broker failure. The map is a cache that
// is rebuilt by replaying the topic: for each key the last value wins.
type TopicOffsets struct {
	topic Topic
	cache map[string]uint64
}

func NewTopicOffsets(t Topic) (*TopicOffsets, error) {
	o := &TopicOffsets{topic: t, cache: map[string]uint64{}}
	return o, t.Scan(func(k string, v []byte) {
		if n, err := strconv.ParseUint(string(v), 10, 64); err == nil {
			o.cache[k] = n
		}
	})
}

func (o *TopicOffsets) Get(key string) uint64 { return o.cache[key] }

func (o *TopicOffsets) Put(key string, next uint64) error {
	if err := o.topic.Publish(key, []byte(strconv.FormatUint(next, 10))); err != nil {
		return err
	}
	o.cache[key] = next
	return nil
}

// FileLedger stores a ledger in one JSON file (a database with transactions in
// production).
type FileLedger struct{ Path string }

func (f FileLedger) Load() (domain.Ledger, error) {
	l := domain.Ledger{Applied: map[string]int{}}
	b, err := os.ReadFile(f.Path)
	if os.IsNotExist(err) {
		return l, nil
	}
	if err != nil {
		return l, err
	}
	return l, json.Unmarshal(b, &l)
}

// Save is atomic: write a temp file, then rename over the old one. A reader
// sees either the whole old state or the whole new state.
func (f FileLedger) Save(l domain.Ledger) error {
	b, err := json.Marshal(l)
	if err != nil {
		return err
	}
	if err := os.WriteFile(f.Path+".tmp", b, 0o644); err != nil {
		return err
	}
	return os.Rename(f.Path+".tmp", f.Path)
}
