
package repository

import (
	"context"
	"database/sql"
	"fmt"

	"library-management-api/internal/models"
)

type ReaderRepository struct {
	db *sql.DB
}

func NewReaderRepository(db *sql.DB) *ReaderRepository {
	return &ReaderRepository{db: db}
}

func (r *ReaderRepository) Create(ctx context.Context, reader models.Reader) (models.Reader, error) {
	query := `
		INSERT INTO readers (first_name, last_name, email, age, is_active)
		VALUES ($1, $2, $3, $4, TRUE)
		RETURNING id, first_name, last_name, email, age, is_active
	`

	err := r.db.QueryRowContext(
		ctx,
		query,
		reader.FirstName,
		reader.LastName,
		reader.Email,
		reader.Age,
	).Scan(
		&reader.ID,
		&reader.FirstName,
		&reader.LastName,
		&reader.Email,
		&reader.Age,
		&reader.IsActive,
	)

	if err != nil {
		return models.Reader{}, fmt.Errorf("create reader: %w", err)
	}

	return reader, nil
}

func (r *ReaderRepository) Get(ctx context.Context, id int) (*models.Reader, error) {
	query := `
		SELECT id, first_name, last_name, email, age, is_active
		FROM readers
		WHERE id = $1
	`

	var reader models.Reader

	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&reader.ID,
		&reader.FirstName,
		&reader.LastName,
		&reader.Email,
		&reader.Age,
		&reader.IsActive,
	)

	if err != nil {
		return nil, err
	}

	return &reader, nil
}

func (r *ReaderRepository) List(ctx context.Context) ([]models.Reader, error) {
	query := `
		SELECT id, first_name, last_name, email, age, is_active
		FROM readers
		ORDER BY id
	`

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("list readers: %w", err)
	}
	defer rows.Close()

	readers := make([]models.Reader, 0)

	for rows.Next() {
		var reader models.Reader

		err := rows.Scan(
			&reader.ID,
			&reader.FirstName,
			&reader.LastName,
			&reader.Email,
			&reader.Age,
			&reader.IsActive,
		)
		if err != nil {
			return nil, fmt.Errorf("scan reader: %w", err)
		}

		readers = append(readers, reader)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate readers: %w", err)
	}

	return readers, nil
}

func (r *ReaderRepository) Update(ctx context.Context, id int, reader models.Reader) (models.Reader, error) {
	query := `
		UPDATE readers
		SET first_name = $1,
		    last_name = $2,
		    email = $3,
		    age = $4,
		    is_active = $5
		WHERE id = $6
		RETURNING id, first_name, last_name, email, age, is_active
	`

	err := r.db.QueryRowContext(
		ctx,
		query,
		reader.FirstName,
		reader.LastName,
		reader.Email,
		reader.Age,
		reader.IsActive,
		id,
	).Scan(
		&reader.ID,
		&reader.FirstName,
		&reader.LastName,
		&reader.Email,
		&reader.Age,
		&reader.IsActive,
	)

	if err != nil {
		return models.Reader{}, fmt.Errorf("update reader: %w", err)
	}

	return reader, nil
}

func (r *ReaderRepository) Delete(ctx context.Context, id int) error {
	// Не удаляем читателя, если у него есть история выдач:
	// внешний ключ loans.reader_id защищает связанные записи.
	var hasLoans bool

	err := r.db.QueryRowContext(
		ctx,
		`SELECT EXISTS(SELECT 1 FROM loans WHERE reader_id = $1)`,
		id,
	).Scan(&hasLoans)

	if err != nil {
		return fmt.Errorf("check reader loans: %w", err)
	}

	if hasLoans {
		return fmt.Errorf("reader has loan history")
	}

	result, err := r.db.ExecContext(
		ctx,
		`DELETE FROM readers WHERE id = $1`,
		id,
	)
	if err != nil {
		return fmt.Errorf("delete reader: %w", err)
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if affected == 0 {
		return sql.ErrNoRows
	}

	return nil
}

func (r *ReaderRepository) Loans(ctx context.Context, readerID int) ([]models.Loan, error) {
	query := `
		SELECT id, book_id, reader_id, borrowed_at, due_date, returned_at, is_returned
		FROM loans
		WHERE reader_id = $1
		ORDER BY borrowed_at DESC
	`

	rows, err := r.db.QueryContext(ctx, query, readerID)
	if err != nil {
		return nil, fmt.Errorf("get reader loans: %w", err)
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
			return nil, fmt.Errorf("scan reader loan: %w", err)
		}

		loans = append(loans, loan)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate reader loans: %w", err)
	}

	return loans, nil
}
