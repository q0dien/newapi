
package repository

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"library-management-api/internal/models"
)

type BookRepository struct {
	db *sql.DB
}

func NewBookRepository(db *sql.DB) *BookRepository {
	return &BookRepository{db: db}
}

func (r *BookRepository) Create(ctx context.Context, book models.Book) (models.Book, error) {
	query := `
		INSERT INTO books (
			title, author, year, genre, total_copies, available_copies
		)
		VALUES ($1, $2, $3, $4, $5, $5)
		RETURNING id, title, author, year, genre, total_copies, available_copies
	`

	err := r.db.QueryRowContext(
		ctx,
		query,
		book.Title,
		book.Author,
		book.Year,
		book.Genre,
		book.TotalCopies,
	).Scan(
		&book.ID,
		&book.Title,
		&book.Author,
		&book.Year,
		&book.Genre,
		&book.TotalCopies,
		&book.AvailableCopies,
	)

	if err != nil {
		return models.Book{}, fmt.Errorf("create book: %w", err)
	}

	return book, nil
}

func (r *BookRepository) Get(ctx context.Context, id int) (*models.Book, error) {
	query := `
		SELECT id, title, author, year, genre, total_copies, available_copies
		FROM books
		WHERE id = $1
	`

	var book models.Book

	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&book.ID,
		&book.Title,
		&book.Author,
		&book.Year,
		&book.Genre,
		&book.TotalCopies,
		&book.AvailableCopies,
	)

	if err != nil {
		return nil, err
	}

	return &book, nil
}

func (r *BookRepository) List(ctx context.Context) ([]models.Book, error) {
	query := `
		SELECT id, title, author, year, genre, total_copies, available_copies
		FROM books
		ORDER BY id
	`

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("list books: %w", err)
	}
	defer rows.Close()

	books := make([]models.Book, 0)

	for rows.Next() {
		var book models.Book

		err := rows.Scan(
			&book.ID,
			&book.Title,
			&book.Author,
			&book.Year,
			&book.Genre,
			&book.TotalCopies,
			&book.AvailableCopies,
		)
		if err != nil {
			return nil, fmt.Errorf("scan book: %w", err)
		}

		books = append(books, book)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate books: %w", err)
	}

	return books, nil
}

func (r *BookRepository) Update(ctx context.Context, id int, book models.Book) (models.Book, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return models.Book{}, fmt.Errorf("begin update book transaction: %w", err)
	}
	defer tx.Rollback()

	var oldTotal int
	var oldAvailable int

	err = tx.QueryRowContext(
		ctx,
		`SELECT total_copies, available_copies FROM books WHERE id = $1 FOR UPDATE`,
		id,
	).Scan(&oldTotal, &oldAvailable)

	if err != nil {
		return models.Book{}, err
	}

	borrowed := oldTotal - oldAvailable
	if book.TotalCopies < borrowed {
		return models.Book{}, fmt.Errorf("total copies cannot be less than borrowed copies")
	}

	book.ID = id
	book.AvailableCopies = book.TotalCopies - borrowed

	query := `
		UPDATE books
		SET title = $1,
		    author = $2,
		    year = $3,
		    genre = $4,
		    total_copies = $5,
		    available_copies = $6
		WHERE id = $7
		RETURNING id, title, author, year, genre, total_copies, available_copies
	`

	err = tx.QueryRowContext(
		ctx,
		query,
		book.Title,
		book.Author,
		book.Year,
		book.Genre,
		book.TotalCopies,
		book.AvailableCopies,
		id,
	).Scan(
		&book.ID,
		&book.Title,
		&book.Author,
		&book.Year,
		&book.Genre,
		&book.TotalCopies,
		&book.AvailableCopies,
	)

	if err != nil {
		return models.Book{}, fmt.Errorf("update book: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return models.Book{}, fmt.Errorf("commit update book: %w", err)
	}

	return book, nil
}

func (r *BookRepository) Delete(ctx context.Context, id int) error {
	result, err := r.db.ExecContext(ctx, `DELETE FROM books WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("delete book: %w", err)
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

func (r *BookRepository) Search(
	ctx context.Context,
	title string,
	author string,
	genre string,
	year string,
) ([]models.Book, error) {
	query := `
		SELECT id, title, author, year, genre, total_copies, available_copies
		FROM books
		WHERE
			($1 = '' OR title ILIKE $2)
			AND ($3 = '' OR author ILIKE $4)
			AND ($5 = '' OR genre ILIKE $6)
			AND ($7 = '' OR year::TEXT = $7)
		ORDER BY id
	`

	rows, err := r.db.QueryContext(
		ctx,
		query,
		title, "%"+strings.TrimSpace(title)+"%",
		author, "%"+strings.TrimSpace(author)+"%",
		genre, "%"+strings.TrimSpace(genre)+"%",
		year,
	)
	if err != nil {
		return nil, fmt.Errorf("search books: %w", err)
	}
	defer rows.Close()

	books := make([]models.Book, 0)

	for rows.Next() {
		var book models.Book

		if err := rows.Scan(
			&book.ID,
			&book.Title,
			&book.Author,
			&book.Year,
			&book.Genre,
			&book.TotalCopies,
			&book.AvailableCopies,
		); err != nil {
			return nil, fmt.Errorf("scan search result: %w", err)
		}

		books = append(books, book)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate search results: %w", err)
	}

	return books, nil
}
