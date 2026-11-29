package router

import (
	"library-management-api/internal/handlers"
	"library-management-api/internal/middleware"
	"library-management-api/internal/response"
	"net/http"
)

func New(h *handlers.Handler) http.Handler {
	mux := http.NewServeMux()
	// Маршруты регистрируются без ограничения метода, чтобы обработчики
	// возвращали единый JSON-ответ с HTTP 405 для неподдерживаемых методов.
	mux.HandleFunc("/health", h.Health)
	mux.HandleFunc("/api/books/search", h.BookSearch)
	mux.HandleFunc("/api/books", h.BooksCollection)
	mux.HandleFunc("/api/books/{id}", h.BookItem)
	mux.HandleFunc("/api/readers/search", h.ReaderSearch)
	mux.HandleFunc("/api/readers", h.ReadersCollection)
	mux.HandleFunc("/api/readers/{id}/loans", h.ReaderLoans)
	mux.HandleFunc("/api/readers/{id}", h.ReaderItem)
	mux.HandleFunc("/api/loans/active", h.ActiveLoans)
	mux.HandleFunc("/api/loans", h.LoansCollection)
	mux.HandleFunc("/api/loans/{id}/return", h.ReturnLoan)
	mux.HandleFunc("/api/loans/{id}", h.LoanItem)
	mux.HandleFunc("/api/statistics", h.Statistics)

	notFound := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, pattern := mux.Handler(r)
		if pattern == "" {
			response.Fail(w, http.StatusNotFound, "ROUTE_NOT_FOUND", "Маршрут не найден")
			return
		}
		mux.ServeHTTP(w, r)
	})
	return middleware.Logging(notFound)
}
