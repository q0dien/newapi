package handlers_test

import (
	"library-management-api/internal/handlers"
	"library-management-api/internal/router"
	"library-management-api/internal/services"
	"library-management-api/internal/storage"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func testServer() http.Handler {
	d := storage.NewMemory()
	return router.New(handlers.New(services.NewBookService(d), services.NewReaderService(d), services.NewLoanService(d)))
}
func TestBooksListHTTP(t *testing.T) {
	req := httptest.NewRequest("GET", "/api/books", nil)
	w := httptest.NewRecorder()
	testServer().ServeHTTP(w, req)
	if w.Code != 200 {
		t.Fatalf("got %d", w.Code)
	}
}
func TestInvalidBookJSONHTTP(t *testing.T) {
	req := httptest.NewRequest("POST", "/api/books", strings.NewReader("{bad json"))
	w := httptest.NewRecorder()
	testServer().ServeHTTP(w, req)
	if w.Code != 400 {
		t.Fatalf("got %d", w.Code)
	}
}
func TestHealthHTTP(t *testing.T) {
	req := httptest.NewRequest("GET", "/health", nil)
	w := httptest.NewRecorder()
	testServer().ServeHTTP(w, req)
	if w.Code != 200 {
		t.Fatalf("got %d", w.Code)
	}
}
