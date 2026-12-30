package service

import (
	"prototypes/16-proximity-service/internal/domain"
	"prototypes/16-proximity-service/internal/repository"
)

// Businesses is the write side used by business owners. It touches only the
// primary; search results change after the next LBS.Sync.
type Businesses struct{ repo repository.BusinessRepository }

func NewBusinesses(repo repository.BusinessRepository) *Businesses { return &Businesses{repo} }

// Save creates (ID 0) or updates a business after validating it.
func (s *Businesses) Save(b domain.Business) (domain.Business, error) {
	if b.Name == "" || !b.Loc.Valid() {
		return b, domain.ErrInvalid
	}
	if b.ID != 0 {
		if _, ok := s.repo.Get(b.ID); !ok {
			return b, domain.ErrNotFound
		}
	}
	return s.repo.Upsert(b), nil
}

func (s *Businesses) Get(id int) (domain.Business, error) {
	b, ok := s.repo.Get(id)
	if !ok {
		return b, domain.ErrNotFound
	}
	return b, nil
}

func (s *Businesses) Delete(id int) error {
	if !s.repo.Delete(id) {
		return domain.ErrNotFound
	}
	return nil
}
