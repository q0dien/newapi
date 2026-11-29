
package services

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"library-management-api/internal/models"
)

const MaxActiveLoans = 5

func (s *LoanService) Create(bookID, readerID int) (models.Loan, error) {
	return s.CreateContext(context.Background(), bookID, readerID)
}

func (s *LoanService) CreateContext(
	ctx context.Context,
	bookID int,
	readerID int,
) (models.Loan, error) {
	if s.repo != nil {
		loan, err := s.repo.Create(ctx, bookID, readerID)
		if err != nil {
			message := strings.ToLower(err.Error())

			switch {
			case strings.Contains(message, "book not found"):
				return models.Loan{}, ErrNotFound
			case strings.Contains(message, "reader not found"):
				return models.Loan{}, ErrNotFound
			case strings.Contains(message, "inactive"):
				return models.Loan{}, ErrConflict
			case strings.Contains(message, "maximum active loans"):
				return models.Loan{}, ErrConflict
			case strings.Contains(message, "no available copies"):
				return models.Loan{}, ErrConflict
			default:
				return models.Loan{}, err
			}
		}

		return loan, nil
	}

	s.db.Mu.Lock()
	defer s.db.Mu.Unlock()

	book, ok := s.db.Books[bookID]
	if !ok {
		return models.Loan{}, ErrNotFound
	}

	reader, ok := s.db.Readers[readerID]
	if !ok {
		return models.Loan{}, ErrNotFound
	}

	if !reader.IsActive {
		return models.Loan{}, ErrConflict
	}

	if book.AvailableCopies <= 0 {
		return models.Loan{}, ErrConflict
	}

	activeLoans := 0
	for _, loan := range s.db.Loans {
		if loan.ReaderID == readerID && !loan.IsReturned {
			activeLoans++
		}
	}

	if activeLoans >= MaxActiveLoans {
		return models.Loan{}, ErrConflict
	}

	now := time.Now()

	loan := models.Loan{
		ID:         s.db.NextLoanID,
		BookID:     bookID,
		ReaderID:   readerID,
		BorrowedAt: now,
		DueDate:    now.AddDate(0, 0, 14),
		IsReturned: false,
	}

	s.db.NextLoanID++
	book.AvailableCopies--
	s.db.Books[bookID] = book
	s.db.Loans[loan.ID] = loan

	return loan, nil
}

func (s *LoanService) Get(id int) (models.Loan, error) {
	return s.GetContext(context.Background(), id)
}

func (s *LoanService) GetContext(ctx context.Context, id int) (models.Loan, error) {
	if s.repo != nil {
		loan, err := s.repo.Get(ctx, id)
		if errors.Is(err, sql.ErrNoRows) {
			return models.Loan{}, ErrNotFound
		}
		return loan, err
	}

	s.db.Mu.RLock()
	defer s.db.Mu.RUnlock()

	loan, ok := s.db.Loans[id]
	if !ok {
		return models.Loan{}, ErrNotFound
	}

	return loan, nil
}

func (s *LoanService) List(activeOnly bool) []models.Loan {
	loans, _ := s.ListContext(context.Background(), activeOnly)
	return loans
}

func (s *LoanService) ListContext(
	ctx context.Context,
	activeOnly bool,
) ([]models.Loan, error) {
	if s.repo != nil {
		return s.repo.List(ctx, activeOnly)
	}

	s.db.Mu.RLock()
	defer s.db.Mu.RUnlock()

	loans := make([]models.Loan, 0)

	for _, loan := range s.db.Loans {
		if activeOnly && loan.IsReturned {
			continue
		}
		loans = append(loans, loan)
	}

	return loans, nil
}

func (s *LoanService) Return(id int) (models.Loan, error) {
	return s.ReturnContext(context.Background(), id)
}

func (s *LoanService) ReturnContext(ctx context.Context, id int) (models.Loan, error) {
	if s.repo != nil {
		loan, err := s.repo.Return(ctx, id)
		if err != nil {
			message := strings.ToLower(err.Error())

			switch {
			case strings.Contains(message, "loan not found"):
				return models.Loan{}, ErrNotFound
			case strings.Contains(message, "already returned"):
				return models.Loan{}, ErrConflict
			default:
				return models.Loan{}, err
			}
		}

		return loan, nil
	}

	s.db.Mu.Lock()
	defer s.db.Mu.Unlock()

	loan, ok := s.db.Loans[id]
	if !ok {
		return models.Loan{}, ErrNotFound
	}

	if loan.IsReturned {
		return models.Loan{}, ErrConflict
	}

	now := time.Now()
	loan.IsReturned = true
	loan.ReturnedAt = &now

	book, ok := s.db.Books[loan.BookID]
	if !ok {
		return models.Loan{}, fmt.Errorf("book not found")
	}

	book.AvailableCopies++
	s.db.Books[book.ID] = book
	s.db.Loans[id] = loan

	return loan, nil
}

type LoanStatistics struct {
	TotalLoans    int `json:"totalLoans"`
	ActiveLoans   int `json:"activeLoans"`
	ReturnedLoans int `json:"returnedLoans"`
}

func (s *LoanService) Statistics() LoanStatistics {
	if s.repo != nil {
		result, err := s.repo.Statistics(context.Background())
		if err != nil {
			return LoanStatistics{}
		}

		return LoanStatistics{
			TotalLoans:    result["totalLoans"],
			ActiveLoans:   result["activeLoans"],
			ReturnedLoans: result["returnedLoans"],
		}
	}

	s.db.Mu.RLock()
	defer s.db.Mu.RUnlock()

	var stats LoanStatistics

	for _, loan := range s.db.Loans {
		stats.TotalLoans++

		if loan.IsReturned {
			stats.ReturnedLoans++
		} else {
			stats.ActiveLoans++
		}
	}

	return stats
}
