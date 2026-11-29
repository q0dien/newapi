package router

import (
	"net/http"

	"library-management-api/internal/handlers"
	"library-management-api/internal/middleware"
	"library-management-api/internal/response"
)

func New(h *handlers.Handler, options ...any) http.Handler {
	var authHandler *handlers.AuthHandler
	var jwtSecret string

	for _, option := range options {
		switch value := option.(type) {
		case *handlers.AuthHandler:
			authHandler = value
		case string:
			jwtSecret = value
		}
	}
	mux := http.NewServeMux()

	legacyMode := authHandler == nil || jwtSecret == ""
	auth := middleware.Auth(jwtSecret)
	admin := middleware.RequireRole("ADMIN")

	if legacyMode {
		auth = func(next http.Handler) http.Handler { return next }
		admin = func(next http.Handler) http.Handler { return next }
	}

	protected := func(handler http.HandlerFunc) http.Handler {
		return auth(handler)
	}

	adminOnly := func(handler http.HandlerFunc) http.Handler {
		return auth(admin(handler))
	}

	adminMethods := func(handler http.HandlerFunc, methods ...string) http.Handler {
		if legacyMode {
			return handler
		}
		return auth(middleware.RequireRoleForMethods("ADMIN", methods...)(handler))
	}

	// Public health endpoints
	mux.HandleFunc("/health", h.Health)
	mux.HandleFunc("/api/health", h.Health)
	mux.HandleFunc("/api/health/db", h.HealthDB)

	// Public authentication endpoints
	mux.HandleFunc("/api/auth/register", authHandler.Register)
	mux.HandleFunc("/api/auth/login", authHandler.Login)

	// Authenticated user endpoint
	mux.Handle("/api/auth/me", protected(authHandler.Me))

	// Books: authenticated users can read and search.
	// Only ADMIN can create, update or delete.
	mux.Handle("/api/books/search", protected(h.BookSearch))
	mux.Handle(
		"/api/books",
		adminMethods(
			h.BooksCollection,
			http.MethodPost,
		),
	)
	mux.Handle(
		"/api/books/{id}",
		adminMethods(
			h.BookItem,
			http.MethodPut,
			http.MethodDelete,
		),
	)

	// Readers: ADMIN only
	mux.Handle("/api/readers/search", adminOnly(h.ReaderSearch))
	mux.Handle("/api/readers", adminOnly(h.ReadersCollection))
	mux.Handle("/api/readers/{id}/loans", adminOnly(h.ReaderLoans))
	mux.Handle("/api/readers/{id}", adminOnly(h.ReaderItem))

	// Loans: ADMIN only
	mux.Handle("/api/loans/active", adminOnly(h.ActiveLoans))
	mux.Handle("/api/loans", adminOnly(h.LoansCollection))
	mux.Handle("/api/loans/{id}/return", adminOnly(h.ReturnLoan))
	mux.Handle("/api/loans/{id}", adminOnly(h.LoanItem))

	// Statistics: ADMIN only
	mux.Handle("/api/statistics", adminOnly(h.Statistics))

	notFound := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, pattern := mux.Handler(r)

		if pattern == "" {
			response.Fail(
				w,
				http.StatusNotFound,
				"NOT_FOUND",
				"Route not found",
			)
			return
		}

		mux.ServeHTTP(w, r)
	})

	return middleware.Logging(notFound)
}
