package services

import (
	"library-management-api/internal/models"
	"time"
)

const MaxActiveLoans = 5

func (s *LoanService) Create(bookID, readerID int) (models.Loan, error) {
	s.db.Mu.Lock()
	defer s.db.Mu.Unlock()
	b, bok := s.db.Books[bookID]
	if !bok {
		return models.Loan{}, ErrNotFound
	}
	r, rok := s.db.Readers[readerID]
	if !rok {
		return models.Loan{}, ErrNotFound
	}
	if !r.IsActive {
		return models.Loan{}, ErrConflict
	}
	if b.AvailableCopies == 0 {
		return models.Loan{}, ErrConflict
	}
	count := 0
	for _, l := range s.db.Loans {
		if l.ReaderID == readerID && !l.IsReturned {
			count++
		}
	}
	if count >= MaxActiveLoans {
		return models.Loan{}, ErrConflict
	}
	now := time.Now()
	l := models.Loan{ID: s.db.NextLoanID, BookID: bookID, ReaderID: readerID, BorrowedAt: now, DueDate: now.AddDate(0, 0, 14)}
	s.db.NextLoanID++
	b.AvailableCopies--
	s.db.Books[bookID] = b
	s.db.Loans[l.ID] = l
	return l, nil
}
func (s *LoanService) Get(id int) (*models.Loan, error) {
	s.db.Mu.RLock()
	defer s.db.Mu.RUnlock()
	l, ok := s.db.Loans[id]
	if !ok {
		return nil, ErrNotFound
	}
	return &l, nil
}
func (s *LoanService) List(activeOnly bool) []models.Loan {
	s.db.Mu.RLock()
	defer s.db.Mu.RUnlock()
	out := []models.Loan{}
	for _, l := range s.db.Loans {
		if !activeOnly || !l.IsReturned {
			out = append(out, l)
		}
	}
	return out
}
func (s *LoanService) Return(id int) (models.Loan, error) {
	s.db.Mu.Lock()
	defer s.db.Mu.Unlock()
	l, ok := s.db.Loans[id]
	if !ok {
		return models.Loan{}, ErrNotFound
	}
	if l.IsReturned {
		return models.Loan{}, ErrConflict
	}
	now := time.Now()
	l.ReturnedAt = &now
	l.IsReturned = true
	s.db.Loans[id] = l
	b := s.db.Books[l.BookID]
	b.AvailableCopies++
	s.db.Books[l.BookID] = b
	return l, nil
}

type TopBook struct {
	BookID int    `json:"bookId"`
	Title  string `json:"title"`
	Loans  int    `json:"loans"`
}
type Statistics struct {
	TotalBooks          int       `json:"totalBooks"`
	TotalCopies         int       `json:"totalCopies"`
	AvailableCopies     int       `json:"availableCopies"`
	Readers             int       `json:"readers"`
	ActiveLoans         int       `json:"activeLoans"`
	OverdueLoans        int       `json:"overdueLoans"`
	TopBooks            []TopBook `json:"topBooks"`
	LoansByMonth        [12]int   `json:"loansByMonth"`
	AvailabilityPercent float64   `json:"availabilityPercent"`
}

func (s *LoanService) Statistics() Statistics {
	s.db.Mu.RLock()
	defer s.db.Mu.RUnlock()
	st := Statistics{TotalBooks: len(s.db.Books), Readers: len(s.db.Readers), TopBooks: []TopBook{}}
	counts := map[int]int{}
	now := time.Now()
	for _, b := range s.db.Books {
		st.TotalCopies += b.TotalCopies
		st.AvailableCopies += b.AvailableCopies
	}
	for _, l := range s.db.Loans {
		counts[l.BookID]++
		st.LoansByMonth[int(l.BorrowedAt.Month())-1]++
		if !l.IsReturned {
			st.ActiveLoans++
			if now.After(l.DueDate) {
				st.OverdueLoans++
			}
		}
	}
	if st.TotalCopies > 0 {
		st.AvailabilityPercent = float64(st.AvailableCopies) / float64(st.TotalCopies) * 100
	}
	for id, n := range counts {
		b, ok := s.db.Books[id]
		if ok {
			st.TopBooks = append(st.TopBooks, TopBook{id, b.Title, n})
		}
	}
	for i := 0; i < len(st.TopBooks); i++ {
		for j := i + 1; j < len(st.TopBooks); j++ {
			if st.TopBooks[j].Loans > st.TopBooks[i].Loans {
				st.TopBooks[i], st.TopBooks[j] = st.TopBooks[j], st.TopBooks[i]
			}
		}
	}
	if len(st.TopBooks) > 3 {
		st.TopBooks = st.TopBooks[:3]
	}
	return st
}
