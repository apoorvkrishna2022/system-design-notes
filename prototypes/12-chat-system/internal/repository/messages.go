package repository

import (
	"bufio"
	"encoding/json"
	"os"
	"slices"
	"sync"

	"prototypes/12-chat-system/internal/domain"
)

// MemoryMessages keeps each channel's messages sorted by id.
type MemoryMessages struct {
	mu       sync.RWMutex
	channels map[string][]domain.Message // ids are 1,2,3..., index = id-1
	byClient map[string]domain.Message
}

// NewMemoryMessages returns an empty store.
func NewMemoryMessages() *MemoryMessages {
	return &MemoryMessages{channels: map[string][]domain.Message{}, byClient: map[string]domain.Message{}}
}

func clientKey(m domain.Message) string { return m.Channel + "\x00" + m.From + "\x00" + m.ClientID }

func (s *MemoryMessages) Append(m domain.Message) (domain.Message, bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if old, ok := s.byClient[clientKey(m)]; ok {
		return old, true, nil
	}
	m.ID = uint64(len(s.channels[m.Channel])) + 1
	s.put(m)
	return m, false, nil
}

func (s *MemoryMessages) put(m domain.Message) {
	s.channels[m.Channel] = append(s.channels[m.Channel], m)
	s.byClient[clientKey(m)] = m
}

// forget removes the newest message of a channel.
func (s *MemoryMessages) forget(m domain.Message) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.channels[m.Channel] = s.channels[m.Channel][:m.ID-1]
	delete(s.byClient, clientKey(m))
}

func (s *MemoryMessages) History(channel string, before uint64, n int) []domain.Message {
	s.mu.RLock()
	defer s.mu.RUnlock()
	all := s.channels[channel]
	end := len(all)
	if before > 0 {
		end = min(end, int(before-1))
	}
	return slices.Clone(all[max(0, end-n):end])
}

// FileMessages is MemoryMessages made permanent: every new message is appended
// to a file and synced before the sender is told "sent".
type FileMessages struct {
	*MemoryMessages
	mu   sync.Mutex
	file *os.File
}

// OpenFileMessages loads the file (if any) and appends to it.
func OpenFileMessages(path string) (*FileMessages, error) {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR|os.O_APPEND, 0o600)
	if err != nil {
		return nil, err
	}
	s := &FileMessages{MemoryMessages: NewMemoryMessages(), file: f}
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 64*1024), 2<<20)
	for sc.Scan() {
		var m domain.Message
		// A half-written last line fails to parse and is ignored: its sender
		// never got "sent", so will retry.
		if json.Unmarshal(sc.Bytes(), &m) == nil && m.Channel != "" {
			// A retry after a failed fsync can leave the same line twice.
			if _, seen := s.byClient[clientKey(m)]; !seen {
				s.put(m)
			}
		}
	}
	// Start on a fresh line in case the last write was torn.
	if info, err := f.Stat(); err == nil && info.Size() > 0 {
		last := make([]byte, 1)
		if _, err := f.ReadAt(last, info.Size()-1); err == nil && last[0] != '\n' {
			f.WriteString("\n")
		}
	}
	return s, sc.Err()
}

func (s *FileMessages) Append(m domain.Message) (domain.Message, bool, error) {
	s.mu.Lock() // keeps the file in the same order as the ids
	defer s.mu.Unlock()
	stored, dup, err := s.MemoryMessages.Append(m)
	if err != nil || dup {
		return stored, dup, err
	}
	b, err := json.Marshal(stored)
	if err == nil {
		_, err = s.file.Write(append(b, '\n'))
	}
	if err == nil {
		err = s.file.Sync()
	}
	if err != nil {
		s.forget(stored) // or the retry would be answered "already stored"
		return domain.Message{}, false, err
	}
	return stored, false, nil
}

// Close closes the file.
func (s *FileMessages) Close() error { return s.file.Close() }
