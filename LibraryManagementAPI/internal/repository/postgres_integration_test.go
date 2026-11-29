
package repository

import (
	"context"
	"database/sql"
	"fmt"
	"net"
	"net/url"
	"os"
	"testing"
	"time"

	"library-management-api/internal/models"

	"github.com/joho/godotenv"
	_ "github.com/jackc/pgx/v5/stdlib"
)

func openTestDB(t *testing.T) *sql.DB {
	t.Helper()

	if os.Getenv("RUN_DB_INTEGRATION_TESTS") != "1" {
		t.Skip("set RUN_DB_INTEGRATION_TESTS=1 to run PostgreSQL integration tests")
	}

	_ = godotenv.Load("../../.env")

	host := os.Getenv("DB_HOST")
	port := os.Getenv("DB_PORT")
	user := os.Getenv("DB_USER")
	password := os.Getenv("DB_PASSWORD")
	dbName := os.Getenv("DB_NAME")
	sslMode := os.Getenv("DB_SSLMODE")

	if host == "" {
		host = "localhost"
	}
	if port == "" {
		port = "5432"
	}
	if dbName == "" {
		dbName = "library_management"
	}
	if sslMode == "" {
		sslMode = "disable"
	}

	if user == "" || password == "" {
		t.Fatal("DB_USER and DB_PASSWORD must be configured in .env")
	}

	u := url.URL{
		Scheme: "postgres",
		User:   url.UserPassword(user, password),
		Host:   net.JoinHostPort(host, port),
		Path:   dbName,
	}

	query := u.Query()
	query.Set("sslmode", sslMode)
	u.RawQuery = query.Encode()

	db, err := sql.Open("pgx", u.String())
	if err != nil {
		t.Fatalf("open PostgreSQL: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := db.PingContext(ctx); err != nil {
		db.Close()
		t.Fatalf("connect to PostgreSQL: %v", err)
	}

	t.Cleanup(func() {
		db.Close()
	})

	return db
}

func TestPostgresBookCreateAndGet(t *testing.T) {
	db := openTestDB(t)
	ctx := context.Background()

	repo := NewBookRepository(db)

	book := models.Book{
		Title:       fmt.Sprintf("Integration Test Book %d", time.Now().UnixNano()),
		Author:      "Integration Test Author",
		Year:        2026,
		Genre:       "Testing",
		TotalCopies: 3,
	}

	created, err := repo.Create(ctx, book)
	if err != nil {
		t.Fatalf("create book: %v", err)
	}

	t.Cleanup(func() {
		_, _ = db.ExecContext(
			context.Background(),
			`DELETE FROM books WHERE id = $1`,
			created.ID,
		)
	})

	if created.ID <= 0 {
		t.Fatal("expected generated book ID")
	}

	if created.AvailableCopies != 3 {
		t.Fatalf("expected 3 available copies, got %d", created.AvailableCopies)
	}

	found, err := repo.Get(ctx, created.ID)
	if err != nil {
		t.Fatalf("get created book: %v", err)
	}

	if found.Title != book.Title {
		t.Fatalf("expected title %q, got %q", book.Title, found.Title)
	}
}

func TestPostgresLoanTransactionCreateAndReturn(t *testing.T) {
	db := openTestDB(t)
	ctx := context.Background()

	bookRepo := NewBookRepository(db)
	readerRepo := NewReaderRepository(db)
	loanRepo := NewLoanRepository(db)

	book, err := bookRepo.Create(ctx, models.Book{
		Title:       fmt.Sprintf("Transaction Test Book %d", time.Now().UnixNano()),
		Author:      "Transaction Test Author",
		Year:        2026,
		Genre:       "Testing",
		TotalCopies: 2,
	})
	if err != nil {
		t.Fatalf("create test book: %v", err)
	}

	reader, err := readerRepo.Create(ctx, models.Reader{
		FirstName: "Integration",
		LastName:  "Tester",
		Email:     fmt.Sprintf("integration_%d@example.com", time.Now().UnixNano()),
		Age:       25,
	})
	if err != nil {
		_, _ = db.ExecContext(ctx, `DELETE FROM books WHERE id = $1`, book.ID)
		t.Fatalf("create test reader: %v", err)
	}

	t.Cleanup(func() {
		cleanupCtx := context.Background()

		_, _ = db.ExecContext(
			cleanupCtx,
			`DELETE FROM loans WHERE book_id = $1 OR reader_id = $2`,
			book.ID,
			reader.ID,
		)

		_, _ = db.ExecContext(
			cleanupCtx,
			`DELETE FROM readers WHERE id = $1`,
			reader.ID,
		)

		_, _ = db.ExecContext(
			cleanupCtx,
			`DELETE FROM books WHERE id = $1`,
			book.ID,
		)
	})

	loan, err := loanRepo.Create(ctx, book.ID, reader.ID)
	if err != nil {
		t.Fatalf("create loan: %v", err)
	}

	if loan.ID <= 0 {
		t.Fatal("expected generated loan ID")
	}

	afterBorrow, err := bookRepo.Get(ctx, book.ID)
	if err != nil {
		t.Fatalf("get book after borrowing: %v", err)
	}

	if afterBorrow.AvailableCopies != 1 {
		t.Fatalf("expected 1 available copy after borrowing, got %d",
			afterBorrow.AvailableCopies)
	}

	returnedLoan, err := loanRepo.Return(ctx, loan.ID)
	if err != nil {
		t.Fatalf("return loan: %v", err)
	}

	if !returnedLoan.IsReturned {
		t.Fatal("expected loan to be marked as returned")
	}

	afterReturn, err := bookRepo.Get(ctx, book.ID)
	if err != nil {
		t.Fatalf("get book after return: %v", err)
	}

	if afterReturn.AvailableCopies != 2 {
		t.Fatalf("expected 2 available copies after return, got %d",
			afterReturn.AvailableCopies)
	}

	_, err = loanRepo.Return(ctx, loan.ID)
	if err == nil {
		t.Fatal("expected error when returning an already returned loan")
	}
}
