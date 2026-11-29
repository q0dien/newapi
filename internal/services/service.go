package services

import "library-management-api/internal/storage"

type BookService struct{ db *storage.Memory }
type ReaderService struct{ db *storage.Memory }
type LoanService struct{ db *storage.Memory }

func NewBookService(db *storage.Memory) *BookService     { return &BookService{db} }
func NewReaderService(db *storage.Memory) *ReaderService { return &ReaderService{db} }
func NewLoanService(db *storage.Memory) *LoanService     { return &LoanService{db} }
