package main

import (
	"library-management-api/internal/handlers"
	"library-management-api/internal/router"
	"library-management-api/internal/services"
	"library-management-api/internal/storage"
	"log"
	"net/http"
	"time"
)

func main() {
	db := storage.NewMemory()
	h := handlers.New(services.NewBookService(db), services.NewReaderService(db), services.NewLoanService(db))
	srv := &http.Server{Addr: ":8080", Handler: router.New(h), ReadHeaderTimeout: 5 * time.Second}
	log.Println("Library Management API запущен: http://localhost:8080")
	log.Fatal(srv.ListenAndServe())
}
