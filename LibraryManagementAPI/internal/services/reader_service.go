
package services

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/mail"
	"strings"

	"github.com/jackc/pgx/v5/pgconn"

	"library-management-api/internal/models"
)

func validReader(r models.Reader) error {
	if strings.TrimSpace(r.FirstName) == "" ||
		strings.TrimSpace(r.LastName) == "" {
		return fmt.Errorf("%w: first name and last name are required", ErrInvalid)
	}

	if _, err := mail.ParseAddress(r.Email); err != nil {
		return fmt.Errorf("%w: invalid email", ErrInvalid)
	}

	if r.Age < 1 || r.Age > 120 {
		return fmt.Errorf("%w: age must be between 1 and 120", ErrInvalid)
	}

	return nil
}

func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}

func (s *ReaderService) Create(reader models.Reader) (models.Reader, error) {
	return s.CreateContext(context.Background(), reader)
}

func (s *ReaderService) CreateContext(ctx context.Context, reader models.Reader) (models.Reader, error) {
	if err := validReader(reader); err != nil {
		return models.Reader{}, err
	}

	if s.repo != nil {
		created, err := s.repo.Create(ctx, reader)
		if isUniqueViolation(err) {
			return models.Reader{}, ErrConflict
		}
		return created, err
	}

	s.db.Mu.Lock()
	defer s.db.Mu.Unlock()

	for _, existing := range s.db.Readers {
		if strings.EqualFold(existing.Email, reader.Email) {
			return models.Reader{}, ErrConflict
		}
	}

	reader.ID = s.db.NextReaderID
	s.db.NextReaderID++
	reader.IsActive = true
	s.db.Readers[reader.ID] = reader

	return reader, nil
}

func (s *ReaderService) Get(id int) (models.Reader, error) {
	return s.GetContext(context.Background(), id)
}

func (s *ReaderService) GetContext(ctx context.Context, id int) (models.Reader, error) {
	if s.repo != nil {
		reader, err := s.repo.Get(ctx, id)

		if errors.Is(err, sql.ErrNoRows) {
			return models.Reader{}, ErrNotFound
		}
		if err != nil {
			return models.Reader{}, err
		}
		if reader == nil {
			return models.Reader{}, ErrNotFound
		}

		return *reader, nil
	}

	s.db.Mu.RLock()
	defer s.db.Mu.RUnlock()

	reader, ok := s.db.Readers[id]
	if !ok {
		return models.Reader{}, ErrNotFound
	}

	return reader, nil
}

func (s *ReaderService) List() []models.Reader {
	readers, _ := s.ListContext(context.Background())
	return readers
}

func (s *ReaderService) ListContext(ctx context.Context) ([]models.Reader, error) {
	if s.repo != nil {
		return s.repo.List(ctx)
	}

	s.db.Mu.RLock()
	defer s.db.Mu.RUnlock()

	readers := make([]models.Reader, 0, len(s.db.Readers))

	for _, reader := range s.db.Readers {
		readers = append(readers, reader)
	}

	return readers, nil
}

func (s *ReaderService) Update(id int, updated models.Reader) (models.Reader, error) {
	return s.UpdateContext(context.Background(), id, updated)
}

func (s *ReaderService) UpdateContext(ctx context.Context, id int, updated models.Reader) (models.Reader, error) {
	if err := validReader(updated); err != nil {
		return models.Reader{}, err
	}

	if s.repo != nil {
		reader, err := s.repo.Update(ctx, id, updated)

		if errors.Is(err, sql.ErrNoRows) {
			return models.Reader{}, ErrNotFound
		}
		if isUniqueViolation(err) {
			return models.Reader{}, ErrConflict
		}
		if err != nil {
			return models.Reader{}, err
		}

		return reader, nil
	}

	s.db.Mu.Lock()
	defer s.db.Mu.Unlock()

	if _, ok := s.db.Readers[id]; !ok {
		return models.Reader{}, ErrNotFound
	}

	for otherID, existing := range s.db.Readers {
		if otherID != id && strings.EqualFold(existing.Email, updated.Email) {
			return models.Reader{}, ErrConflict
		}
	}

	updated.ID = id
	s.db.Readers[id] = updated

	return updated, nil
}

func (s *ReaderService) Delete(id int) error {
	return s.DeleteContext(context.Background(), id)
}

func (s *ReaderService) DeleteContext(ctx context.Context, id int) error {
	if s.repo != nil {
		err := s.repo.Delete(ctx, id)

		if errors.Is(err, sql.ErrNoRows) {
			return ErrNotFound
		}

		if err != nil && strings.Contains(err.Error(), "loan history") {
			return ErrConflict
		}

		return err
	}

	s.db.Mu.Lock()
	defer s.db.Mu.Unlock()

	if _, ok := s.db.Readers[id]; !ok {
		return ErrNotFound
	}

	for _, loan := range s.db.Loans {
		if loan.ReaderID == id && !loan.IsReturned {
			return ErrConflict
		}
	}

	delete(s.db.Readers, id)

	return nil
}

func (s *ReaderService) Loans(id int) ([]models.Loan, error) {
	return s.LoansContext(context.Background(), id)
}

func (s *ReaderService) LoansContext(ctx context.Context, id int) ([]models.Loan, error) {
	if s.repo != nil {
		_, err := s.repo.Get(ctx, id)

		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		if err != nil {
			return nil, err
		}

		return s.repo.Loans(ctx, id)
	}

	s.db.Mu.RLock()
	defer s.db.Mu.RUnlock()

	if _, ok := s.db.Readers[id]; !ok {
		return nil, ErrNotFound
	}

	loans := make([]models.Loan, 0)

	for _, loan := range s.db.Loans {
		if loan.ReaderID == id {
			loans = append(loans, loan)
		}
	}

	return loans, nil
}
