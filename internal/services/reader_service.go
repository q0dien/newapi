package services

import (
	"library-management-api/internal/models"
	"net/mail"
	"strings"
)

func validReader(r models.Reader) error {
	if strings.TrimSpace(r.FirstName) == "" || strings.TrimSpace(r.LastName) == "" || r.Age < 1 || r.Age > 120 {
		return ErrInvalid
	}
	a, e := mail.ParseAddress(r.Email)
	if e != nil || a.Address != r.Email {
		return ErrInvalid
	}
	return nil
}
func (s *ReaderService) Create(r models.Reader) (models.Reader, error) {
	if e := validReader(r); e != nil {
		return models.Reader{}, e
	}
	s.db.Mu.Lock()
	defer s.db.Mu.Unlock()
	for _, x := range s.db.Readers {
		if strings.EqualFold(x.Email, r.Email) {
			return models.Reader{}, ErrConflict
		}
	}
	r.ID = s.db.NextReaderID
	s.db.NextReaderID++
	r.IsActive = true
	s.db.Readers[r.ID] = r
	return r, nil
}
func (s *ReaderService) Get(id int) (*models.Reader, error) {
	s.db.Mu.RLock()
	defer s.db.Mu.RUnlock()
	r, ok := s.db.Readers[id]
	if !ok {
		return nil, ErrNotFound
	}
	return &r, nil
}
func (s *ReaderService) List() []models.Reader {
	s.db.Mu.RLock()
	defer s.db.Mu.RUnlock()
	out := []models.Reader{}
	for _, r := range s.db.Readers {
		out = append(out, r)
	}
	return out
}
func (s *ReaderService) Update(id int, r models.Reader) (models.Reader, error) {
	if e := validReader(r); e != nil {
		return models.Reader{}, e
	}
	s.db.Mu.Lock()
	defer s.db.Mu.Unlock()
	if _, ok := s.db.Readers[id]; !ok {
		return models.Reader{}, ErrNotFound
	}
	for otherID, x := range s.db.Readers {
		if otherID != id && strings.EqualFold(x.Email, r.Email) {
			return models.Reader{}, ErrConflict
		}
	}
	r.ID = id
	s.db.Readers[id] = r
	return r, nil
}
func (s *ReaderService) Delete(id int) error {
	s.db.Mu.Lock()
	defer s.db.Mu.Unlock()
	if _, ok := s.db.Readers[id]; !ok {
		return ErrNotFound
	}
	for _, l := range s.db.Loans {
		if l.ReaderID == id && !l.IsReturned {
			return ErrConflict
		}
	}
	delete(s.db.Readers, id)
	return nil
}
func (s *ReaderService) Loans(id int) ([]models.Loan, error) {
	s.db.Mu.RLock()
	defer s.db.Mu.RUnlock()
	if _, ok := s.db.Readers[id]; !ok {
		return nil, ErrNotFound
	}
	out := []models.Loan{}
	for _, l := range s.db.Loans {
		if l.ReaderID == id {
			out = append(out, l)
		}
	}
	return out, nil
}
