
package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"library-management-api/internal/models"
)

const MaxActiveLoans = 5

type LoanRepository struct {
	db *sql.DB
}

func NewLoanRepository(db *sql.DB) *LoanRepository {
	return &LoanRepository{db: db}
}

func (r *LoanRepository) Create(
	ctx context.Context,
	bookID int,
	readerID int,
) (models.Loan, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return models.Loan{}, err
	}
	defer tx.Rollback()

	var availableCopies int

	err = tx.QueryRowContext(
		ctx,
		`SELECT available_copies
		 FROM books
		 WHERE id = $1
		 FOR UPDATE`,
		bookID,
	).Scan(&availableCopies)

	if errors.Is(err, sql.ErrNoRows) {
		return models.Loan{}, fmt.Errorf("book not found")
	}
	if err != nil {
		return models.Loan{}, err
	}

	var isActive bool

	err = tx.QueryRowContext(
		ctx,
		`SELECT is_active
		 FROM readers
		 WHERE id = $1
		 FOR UPDATE`,
		readerID,
	).Scan(&isActive)

	if errors.Is(err, sql.ErrNoRows) {
		return models.Loan{}, fmt.Errorf("reader not found")
	}
	if err != nil {
		return models.Loan{}, err
	}

	if !isActive {
		return models.Loan{}, fmt.Errorf("reader is inactive")
	}

	var activeLoans int

	err = tx.QueryRowContext(
		ctx,
		`SELECT COUNT(*)
		 FROM loans
		 WHERE reader_id = $1
		   AND is_returned = FALSE`,
		readerID,
	).Scan(&activeLoans)

	if err != nil {
		return models.Loan{}, err
	}

	if activeLoans >= MaxActiveLoans {
		return models.Loan{}, fmt.Errorf("maximum active loans reached")
	}

	if availableCopies <= 0 {
		return models.Loan{}, fmt.Errorf("no available copies")
	}

	_, err = tx.ExecContext(
		ctx,
		`UPDATE books
		 SET available_copies = available_copies - 1
		 WHERE id = $1`,
		bookID,
	)

	if err != nil {
		return models.Loan{}, err
	}

	var loan models.Loan

	err = tx.QueryRowContext(
		ctx,
		`INSERT INTO loans (
			book_id,
			reader_id,
			borrowed_at,
			due_date,
			is_returned
		)
		VALUES ($1, $2, NOW(), NOW() + INTERVAL '14 days', FALSE)
		RETURNING id, book_id, reader_id, borrowed_at,
		          due_date, returned_at, is_returned`,
		bookID,
		readerID,
	).Scan(
		&loan.ID,
		&loan.BookID,
		&loan.ReaderID,
		&loan.BorrowedAt,
		&loan.DueDate,
		&loan.ReturnedAt,
		&loan.IsReturned,
	)

	if err != nil {
		return models.Loan{}, err
	}

	if err := tx.Commit(); err != nil {
		return models.Loan{}, err
	}

	return loan, nil
}

func (r *LoanRepository) Get(
	ctx context.Context,
	id int,
) (models.Loan, error) {
	var loan models.Loan

	err := r.db.QueryRowContext(
		ctx,
		`SELECT id, book_id, reader_id, borrowed_at,
		        due_date, returned_at, is_returned
		 FROM loans
		 WHERE id = $1`,
		id,
	).Scan(
		&loan.ID,
		&loan.BookID,
		&loan.ReaderID,
		&loan.BorrowedAt,
		&loan.DueDate,
		&loan.ReturnedAt,
		&loan.IsReturned,
	)

	return loan, err
}

func (r *LoanRepository) List(
	ctx context.Context,
	activeOnly bool,
) ([]models.Loan, error) {
	query := `SELECT id, book_id, reader_id, borrowed_at,
	                 due_date, returned_at, is_returned
	          FROM loans`

	if activeOnly {
		query += ` WHERE is_returned = FALSE`
	}

	query += ` ORDER BY id`

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	loans := make([]models.Loan, 0)

	for rows.Next() {
		var loan models.Loan

		err := rows.Scan(
			&loan.ID,
			&loan.BookID,
			&loan.ReaderID,
			&loan.BorrowedAt,
			&loan.DueDate,
			&loan.ReturnedAt,
			&loan.IsReturned,
		)
		if err != nil {
			return nil, err
		}

		loans = append(loans, loan)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return loans, nil
}

func (r *LoanRepository) Return(
	ctx context.Context,
	id int,
) (models.Loan, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return models.Loan{}, err
	}
	defer tx.Rollback()

	var loan models.Loan

	err = tx.QueryRowContext(
		ctx,
		`SELECT id, book_id, reader_id, borrowed_at,
		        due_date, returned_at, is_returned
		 FROM loans
		 WHERE id = $1
		 FOR UPDATE`,
		id,
	).Scan(
		&loan.ID,
		&loan.BookID,
		&loan.ReaderID,
		&loan.BorrowedAt,
		&loan.DueDate,
		&loan.ReturnedAt,
		&loan.IsReturned,
	)

	if errors.Is(err, sql.ErrNoRows) {
		return models.Loan{}, fmt.Errorf("loan not found")
	}
	if err != nil {
		return models.Loan{}, err
	}

	if loan.IsReturned {
		return models.Loan{}, fmt.Errorf("loan already returned")
	}

	_, err = tx.ExecContext(
		ctx,
		`UPDATE loans
		 SET is_returned = TRUE,
		     returned_at = NOW()
		 WHERE id = $1`,
		id,
	)

	if err != nil {
		return models.Loan{}, err
	}

	_, err = tx.ExecContext(
		ctx,
		`UPDATE books
		 SET available_copies = available_copies + 1
		 WHERE id = $1`,
		loan.BookID,
	)

	if err != nil {
		return models.Loan{}, err
	}

	err = tx.QueryRowContext(
		ctx,
		`SELECT returned_at, is_returned
		 FROM loans
		 WHERE id = $1`,
		id,
	).Scan(&loan.ReturnedAt, &loan.IsReturned)

	if err != nil {
		return models.Loan{}, err
	}

	if err := tx.Commit(); err != nil {
		return models.Loan{}, err
	}

	return loan, nil
}

func (r *LoanRepository) Statistics(
	ctx context.Context,
) (map[string]int, error) {
	result := make(map[string]int)

	query := `
		SELECT
			COUNT(*) AS total,
			COUNT(*) FILTER (WHERE is_returned = FALSE) AS active,
			COUNT(*) FILTER (WHERE is_returned = TRUE) AS returned
		FROM loans
	`

	var total, active, returned int

	err := r.db.QueryRowContext(ctx, query).Scan(
		&total,
		&active,
		&returned,
	)
	if err != nil {
		return nil, err
	}

	result["totalLoans"] = total
	result["activeLoans"] = active
	result["returnedLoans"] = returned

	return result, nil
}

var _ = time.Time{}
