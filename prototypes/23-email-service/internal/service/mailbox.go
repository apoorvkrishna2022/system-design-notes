package service

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"prototypes/23-email-service/internal/domain"
	"prototypes/23-email-service/internal/filter"
)

// Reading and organising a mailbox.

type FolderInfo struct {
	ID     string `json:"id"`
	Total  int    `json:"total"`
	Unread int    `json:"unread"`
}

func (m *Mail) Folders(user string) ([]FolderInfo, error) {
	var out []FolderInfo
	for _, name := range domain.Folders {
		all, err := m.Mail.List(user, name, "")
		if err != nil {
			return nil, err
		}
		unread, err := m.Mail.List(user, name, "unread")
		if err != nil {
			return nil, err
		}
		out = append(out, FolderInfo{name, len(all), len(unread)})
	}
	return out, nil
}

// Page uses a cursor: "before this email_id" stays correct while new mail keeps
// arriving, unlike page numbers.
func (m *Mail) Page(user, folder, filter, before string, limit int) ([]domain.Summary, error) {
	list, err := m.Mail.List(user, folder, filter)
	if before != "" {
		i := slices.IndexFunc(list, func(s domain.Summary) bool { return s.ID < before })
		if i < 0 {
			i = len(list)
		}
		list = list[i:]
	}
	if limit <= 0 || limit > 50 {
		limit = 50
	}
	return list[:min(limit, len(list))], err
}

func (m *Mail) Get(user, id string) (domain.Email, error) { return m.Mail.Get(user, id) }

func (m *Mail) Thread(user, id string) ([]domain.Email, error) { return m.Mail.Thread(user, id) }

func (m *Mail) SetRead(user, id string, read bool) (domain.Email, error) {
	return m.Mail.Update(user, id, func(e *domain.Email) { e.Read = read })
}

func (m *Mail) Move(user, id, folder string) (domain.Email, error) {
	if !slices.Contains(domain.Folders, folder) {
		return domain.Email{}, fmt.Errorf("%w: unknown folder", domain.ErrRejected)
	}
	return m.Mail.Update(user, id, func(e *domain.Email) { e.Folder = folder })
}

// Delete moves to trash first; deleting from trash is permanent.
func (m *Mail) Delete(user, id string) error {
	e, err := m.Mail.Get(user, id)
	if err != nil {
		return err
	}
	if e.Folder != domain.Trash {
		_, err = m.Move(user, id, domain.Trash)
		return err
	}
	if e, err = m.Mail.Delete(user, id); err != nil {
		return err
	}
	m.Search.Enqueue(user, e, true)
	return nil
}

// Attachment returns bytes only through a message the user owns.
func (m *Mail) Attachment(user, id string, n int) ([]byte, error) {
	e, err := m.Mail.Get(user, id)
	if err != nil {
		return nil, err
	}
	if n < 0 || n >= len(e.Attachments) {
		return nil, domain.ErrNotFound
	}
	return m.Blobs.Get(e.Attachments[n].Ref)
}

// parseQuery splits "from:alice report is:unread" into terms and filters.
func parseQuery(q string) (terms []string, unreadOnly bool, folder string) {
	for _, f := range strings.Fields(strings.ToLower(q)) {
		field, val, qualified := strings.Cut(f, ":")
		switch {
		case f == "is:unread":
			unreadOnly = true
		case qualified && field == "in":
			folder = val
		case qualified && (field == "from" || field == "subject"):
			for _, w := range filter.Tokenize(val) {
				terms = append(terms, field+":"+w)
			}
		default:
			terms = append(terms, filter.Tokenize(f)...)
		}
	}
	return terms, unreadOnly, folder
}

// Find searches, then applies the filters that live in metadata.
func (m *Mail) Find(user, q string) ([]domain.Summary, error) {
	terms, unread, folder := parseQuery(q)
	ids, err := m.Search.Lookup(user, terms)
	if err != nil {
		return nil, err
	}
	out := []domain.Summary{}
	for _, id := range ids {
		e, err := m.Mail.Get(user, id)
		if errors.Is(err, domain.ErrNotFound) {
			continue // the index lags behind deletions
		}
		if err != nil {
			return nil, err
		}
		if (!unread || !e.Read) && (folder == "" || e.Folder == folder) {
			out = append(out, domain.Summary{ID: e.ID, From: e.From, Subject: e.Subject, Read: e.Read})
		}
	}
	return out, nil
}
