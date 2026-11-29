package services

import (
	"library-management-api/internal/models"
	"library-management-api/internal/storage"
	"testing"
)

func setup() (*BookService, *ReaderService, *LoanService) {
	d := storage.NewMemory()
	return NewBookService(d), NewReaderService(d), NewLoanService(d)
}
func TestCreateBook(t *testing.T) {
	b, _, _ := setup()
	v, e := b.Create(models.Book{Title: "Go", Author: "Alan", Year: 2024, Genre: "IT", TotalCopies: 2})
	if e != nil || v.ID != 1 || v.AvailableCopies != 2 {
		t.Fatalf("unexpected result: %+v %v", v, e)
	}
}
func TestRejectInvalidBook(t *testing.T) {
	b, _, _ := setup()
	_, e := b.Create(models.Book{})
	if e == nil {
		t.Fatal("expected validation error")
	}
}
func TestUniqueReaderEmail(t *testing.T) {
	_, r, _ := setup()
	v := models.Reader{FirstName: "A", LastName: "B", Email: "a@example.com", Age: 20}
	if _, e := r.Create(v); e != nil {
		t.Fatal(e)
	}
	if _, e := r.Create(v); e != ErrConflict {
		t.Fatalf("expected conflict, got %v", e)
	}
}
func TestLoanAndReturn(t *testing.T) {
	b, r, l := setup()
	book, _ := b.Create(models.Book{Title: "Go", Author: "Alan", Year: 2024, Genre: "IT", TotalCopies: 1})
	reader, _ := r.Create(models.Reader{FirstName: "A", LastName: "B", Email: "a@example.com", Age: 20})
	loan, e := l.Create(book.ID, reader.ID)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = l.Create(book.ID, reader.ID); e != ErrConflict {
		t.Fatalf("expected unavailable conflict, got %v", e)
	}
	if _, e = l.Return(loan.ID); e != nil {
		t.Fatal(e)
	}
	if _, e = l.Return(loan.ID); e != ErrConflict {
		t.Fatalf("expected double-return conflict, got %v", e)
	}
}
func TestMaximumActiveLoans(t *testing.T) {
	b, r, l := setup()
	reader, _ := r.Create(models.Reader{FirstName: "A", LastName: "B", Email: "a@example.com", Age: 20})
	for i := 0; i < 6; i++ {
		book, _ := b.Create(models.Book{Title: "Book", Author: "Author", Year: 2024, Genre: "IT", TotalCopies: 1})
		_, e := l.Create(book.ID, reader.ID)
		if i < 5 && e != nil {
			t.Fatal(e)
		}
		if i == 5 && e != ErrConflict {
			t.Fatalf("expected max loans conflict, got %v", e)
		}
	}
}
