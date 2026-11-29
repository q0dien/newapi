
package services

import (
	"library-management-api/internal/repository"
	"library-management-api/internal/storage"
)

type BookService struct {
	db   *storage.Memory
	repo *repository.BookRepository
}

type ReaderService struct {
	db   *storage.Memory
	repo *repository.ReaderRepository
}

type LoanService struct {
	db   *storage.Memory
	repo *repository.LoanRepository
}

func NewBookService(db *storage.Memory) *BookService {
	return &BookService{db: db}
}

func NewPostgresBookService(repo *repository.BookRepository) *BookService {
	return &BookService{repo: repo}
}

func NewReaderService(db *storage.Memory) *ReaderService {
	return &ReaderService{db: db}
}

func NewPostgresReaderService(repo *repository.ReaderRepository) *ReaderService {
	return &ReaderService{repo: repo}
}

func NewLoanService(db *storage.Memory) *LoanService {
	return &LoanService{db: db}
}

func NewPostgresLoanService(repo *repository.LoanRepository) *LoanService {
	return &LoanService{repo: repo}
}
