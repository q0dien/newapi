
package services

import (
	"context"
	"database/sql"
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
	if strings.TrimSpace(b.Title) == "" ||
		strings.TrimSpace(b.Author) == "" ||
		strings.TrimSpace(b.Genre) == "" ||
		b.Year < 1 ||
		b.Year > time.Now().Year()+1 ||
		b.TotalCopies < 1 ||
		b.AvailableCopies < 0 ||
		b.AvailableCopies > b.TotalCopies {
		return ErrInvalid
	}

	return nil
}

// Старые методы сохраняются для совместимости с существующими тестами.
// Для HTTP-обработчиков далее будем использовать методы с Context.

func (s *BookService) Create(b models.Book) (models.Book, error) {
	return s.CreateContext(context.Background(), b)
}

func (s *BookService) Get(id int) (*models.Book, error) {
	return s.GetContext(context.Background(), id)
}

func (s *BookService) List() []models.Book {
	books, err := s.ListContext(context.Background())
	if err != nil {
		return []models.Book{}
	}
	return books
}

func (s *BookService) Update(id int, b models.Book) (models.Book, error) {
	return s.UpdateContext(context.Background(), id, b)
}

func (s *BookService) Delete(id int) error {
	return s.DeleteContext(context.Background(), id)
}

func (s *BookService) Search(title, author, genre, year string) []models.Book {
	books, err := s.SearchContext(
		context.Background(),
		title,
		author,
		genre,
		year,
	)
	if err != nil {
		return []models.Book{}
	}
	return books
}

// CreateContext создаёт книгу в выбранном хранилище.
func (s *BookService) CreateContext(ctx context.Context, b models.Book) (models.Book, error) {
	if err := validBook(b); err != nil {
		return models.Book{}, err
	}

	if s.repo != nil {
		return s.repo.Create(ctx, b)
	}

	if s.db == nil {
		return models.Book{}, errors.New("book storage is not configured")
	}

	s.db.Mu.Lock()
	defer s.db.Mu.Unlock()

	b.ID = s.db.NextBookID
	s.db.NextBookID++
	b.AvailableCopies = b.TotalCopies
	s.db.Books[b.ID] = b

	return b, nil
}

// GetContext получает книгу по ID.
func (s *BookService) GetContext(ctx context.Context, id int) (*models.Book, error) {
	if s.repo != nil {
		book, err := s.repo.Get(ctx, id)
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return book, err
	}

	if s.db == nil {
		return nil, errors.New("book storage is not configured")
	}

	s.db.Mu.RLock()
	defer s.db.Mu.RUnlock()

	b, ok := s.db.Books[id]
	if !ok {
		return nil, ErrNotFound
	}

	return &b, nil
}

// ListContext возвращает все книги.
func (s *BookService) ListContext(ctx context.Context) ([]models.Book, error) {
	if s.repo != nil {
		return s.repo.List(ctx)
	}

	if s.db == nil {
		return nil, errors.New("book storage is not configured")
	}

	s.db.Mu.RLock()
	defer s.db.Mu.RUnlock()

	out := make([]models.Book, 0, len(s.db.Books))
	for _, b := range s.db.Books {
		out = append(out, b)
	}

	return out, nil
}

// UpdateContext обновляет книгу.
func (s *BookService) UpdateContext(ctx context.Context, id int, b models.Book) (models.Book, error) {
	if err := validBook(b); err != nil {
		return models.Book{}, err
	}

	if s.repo != nil {
		updated, err := s.repo.Update(ctx, id, b)
		if errors.Is(err, sql.ErrNoRows) {
			return models.Book{}, ErrNotFound
		}
		if err != nil && strings.Contains(err.Error(), "less than borrowed copies") {
			return models.Book{}, ErrConflict
		}
		return updated, err
	}

	if s.db == nil {
		return models.Book{}, errors.New("book storage is not configured")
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

// DeleteContext удаляет книгу.
func (s *BookService) DeleteContext(ctx context.Context, id int) error {
	if s.repo != nil {
		err := s.repo.Delete(ctx, id)
		if errors.Is(err, sql.ErrNoRows) {
			return ErrNotFound
		}
		return err
	}

	if s.db == nil {
		return errors.New("book storage is not configured")
	}

	s.db.Mu.Lock()
	defer s.db.Mu.Unlock()

	if _, ok := s.db.Books[id]; !ok {
		return ErrNotFound
	}

	for _, loan := range s.db.Loans {
		if loan.BookID == id && !loan.IsReturned {
			return ErrConflict
		}
	}

	delete(s.db.Books, id)
	return nil
}

// SearchContext ищет книги по заданным параметрам.
func (s *BookService) SearchContext(
	ctx context.Context,
	title, author, genre, year string,
) ([]models.Book, error) {
	if s.repo != nil {
		return s.repo.Search(ctx, title, author, genre, year)
	}

	if s.db == nil {
		return nil, errors.New("book storage is not configured")
	}

	all, err := s.ListContext(ctx)
	if err != nil {
		return nil, err
	}

	out := make([]models.Book, 0)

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

	return out, nil
}
