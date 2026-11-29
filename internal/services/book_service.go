package services

import (
	"errors"
	"fmt"
	"library-management-api/internal/models"
	"strings"
	"time"
)

var ErrNotFound = errors.New("resource not found")
var ErrConflict = errors.New("business rule conflict")
var ErrInvalid = errors.New("invalid data")

func validBook(b models.Book) error {
	if strings.TrimSpace(b.Title) == "" || strings.TrimSpace(b.Author) == "" || strings.TrimSpace(b.Genre) == "" || b.Year < 1 || b.Year > time.Now().Year()+1 || b.TotalCopies < 1 || b.AvailableCopies < 0 || b.AvailableCopies > b.TotalCopies {
		return ErrInvalid
	}
	return nil
}
func (s *BookService) Create(b models.Book) (models.Book, error) {
	if err := validBook(b); err != nil {
		return models.Book{}, err
	}
	s.db.Mu.Lock()
	defer s.db.Mu.Unlock()
	b.ID = s.db.NextBookID
	s.db.NextBookID++
	b.AvailableCopies = b.TotalCopies
	s.db.Books[b.ID] = b
	return b, nil
}
func (s *BookService) Get(id int) (*models.Book, error) {
	s.db.Mu.RLock()
	defer s.db.Mu.RUnlock()
	b, ok := s.db.Books[id]
	if !ok {
		return nil, ErrNotFound
	}
	return &b, nil
}
func (s *BookService) List() []models.Book {
	s.db.Mu.RLock()
	defer s.db.Mu.RUnlock()
	out := make([]models.Book, 0, len(s.db.Books))
	for _, b := range s.db.Books {
		out = append(out, b)
	}
	return out
}
func (s *BookService) Update(id int, b models.Book) (models.Book, error) {
	if err := validBook(b); err != nil {
		return models.Book{}, err
	}
	s.db.Mu.Lock()
	defer s.db.Mu.Unlock()
	old, ok := s.db.Books[id]
	if !ok {
		return models.Book{}, ErrNotFound
	}
	borrowed := old.TotalCopies - old.AvailableCopies
	if b.TotalCopies < borrowed {
		return models.Book{}, ErrConflict
	}
	b.ID = id
	b.AvailableCopies = b.TotalCopies - borrowed
	s.db.Books[id] = b
	return b, nil
}
func (s *BookService) Delete(id int) error {
	s.db.Mu.Lock()
	defer s.db.Mu.Unlock()
	if _, ok := s.db.Books[id]; !ok {
		return ErrNotFound
	}
	for _, l := range s.db.Loans {
		if l.BookID == id && !l.IsReturned {
			return ErrConflict
		}
	}
	delete(s.db.Books, id)
	return nil
}
func (s *BookService) Search(title, author, genre, year string) []models.Book {
	all := s.List()
	out := []models.Book{}
	for _, b := range all {
		if title != "" && !strings.Contains(strings.ToLower(b.Title), strings.ToLower(title)) {
			continue
		}
		if author != "" && !strings.Contains(strings.ToLower(b.Author), strings.ToLower(author)) {
			continue
		}
		if genre != "" && !strings.Contains(strings.ToLower(b.Genre), strings.ToLower(genre)) {
			continue
		}
		if year != "" && year != fmt.Sprint(b.Year) {
			continue
		}
		out = append(out, b)
	}
	return out
}
