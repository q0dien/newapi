package handlers

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"library-management-api/internal/models"
	"library-management-api/internal/response"
	"library-management-api/internal/services"
	"net/http"
	"strconv"
	"strings"
)

type Handler struct {
	Books   *services.BookService
	Readers *services.ReaderService
	Loans   *services.LoanService
	DB      *sql.DB
}

func New(b *services.BookService, r *services.ReaderService, l *services.LoanService, db ...*sql.DB) *Handler {
	h := &Handler{Books: b, Readers: r, Loans: l}
	if len(db) > 0 {
		h.DB = db[0]
	}
	return h
}
func id(r *http.Request) (int, error) { return strconv.Atoi(r.PathValue("id")) }
func decode(r *http.Request, v any) error {
	d := json.NewDecoder(io.LimitReader(r.Body, 1<<20))
	d.DisallowUnknownFields()
	if e := d.Decode(v); e != nil {
		return e
	}
	var extra any
	if e := d.Decode(&extra); e != io.EOF {
		if e == nil {
			return fmt.Errorf("multiple JSON values")
		}
		return e
	}
	return nil
}
func serviceError(w http.ResponseWriter, e error) {
	switch {
	case errors.Is(e, services.ErrNotFound):
		response.Fail(w, 404, "NOT_FOUND", e.Error())
	case errors.Is(e, services.ErrInvalid):
		response.Fail(w, 400, "VALIDATION_ERROR", e.Error())
	case errors.Is(e, services.ErrConflict):
		response.Fail(w, 409, "BUSINESS_RULE_CONFLICT", e.Error())
	default:
		response.Fail(w, 500, "INTERNAL_ERROR", "Р’РЅСѓС‚СЂРµРЅРЅСЏСЏ РѕС€РёР±РєР° СЃРµСЂРІРµСЂР°")
	}
}
func method(w http.ResponseWriter) {
	response.Fail(w, 405, "METHOD_NOT_ALLOWED", "РњРµС‚РѕРґ РЅРµ РїРѕРґРґРµСЂР¶РёРІР°РµС‚СЃСЏ")
}
func (h *Handler) BooksCollection(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case "GET":
		response.OK(w, 200, h.Books.List())
	case "POST":
		var b models.Book
		if e := decode(r, &b); e != nil {
			response.Fail(w, 400, "INVALID_JSON", e.Error())
			return
		}
		v, e := h.Books.Create(b)
		if e != nil {
			serviceError(w, e)
			return
		}
		response.OK(w, 201, v)
	default:
		method(w)
	}
}
func (h *Handler) BookItem(w http.ResponseWriter, r *http.Request) {
	n, e := id(r)
	if e != nil || n < 1 {
		response.Fail(w, 400, "INVALID_ID", "РќРµРєРѕСЂСЂРµРєС‚РЅС‹Р№ ID")
		return
	}
	switch r.Method {
	case "GET":
		v, e := h.Books.Get(n)
		if e != nil {
			serviceError(w, e)
			return
		}
		response.OK(w, 200, v)
	case "PUT":
		var b models.Book
		if e := decode(r, &b); e != nil {
			response.Fail(w, 400, "INVALID_JSON", e.Error())
			return
		}
		v, e := h.Books.Update(n, b)
		if e != nil {
			serviceError(w, e)
			return
		}
		response.OK(w, 200, v)
	case "DELETE":
		if e := h.Books.Delete(n); e != nil {
			serviceError(w, e)
			return
		}
		response.OK(w, 200, map[string]string{"message": "РљРЅРёРіР° СѓРґР°Р»РµРЅР°"})
	default:
		method(w)
	}
}
func (h *Handler) BookSearch(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		method(w)
		return
	}
	response.OK(w, 200, h.Books.Search(r.URL.Query().Get("title"), r.URL.Query().Get("author"), r.URL.Query().Get("genre"), r.URL.Query().Get("year")))
}
func (h *Handler) ReadersCollection(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case "GET":
		response.OK(w, 200, h.Readers.List())
	case "POST":
		var v models.Reader
		if e := decode(r, &v); e != nil {
			response.Fail(w, 400, "INVALID_JSON", e.Error())
			return
		}
		x, e := h.Readers.Create(v)
		if e != nil {
			serviceError(w, e)
			return
		}
		response.OK(w, 201, x)
	default:
		method(w)
	}
}
func (h *Handler) ReaderItem(w http.ResponseWriter, r *http.Request) {
	n, e := id(r)
	if e != nil || n < 1 {
		response.Fail(w, 400, "INVALID_ID", "РќРµРєРѕСЂСЂРµРєС‚РЅС‹Р№ ID")
		return
	}
	switch r.Method {
	case "GET":
		v, e := h.Readers.Get(n)
		if e != nil {
			serviceError(w, e)
			return
		}
		response.OK(w, 200, v)
	case "PUT":
		var v models.Reader
		if e := decode(r, &v); e != nil {
			response.Fail(w, 400, "INVALID_JSON", e.Error())
			return
		}
		x, e := h.Readers.Update(n, v)
		if e != nil {
			serviceError(w, e)
			return
		}
		response.OK(w, 200, x)
	case "DELETE":
		if e := h.Readers.Delete(n); e != nil {
			serviceError(w, e)
			return
		}
		response.OK(w, 200, map[string]string{"message": "Р§РёС‚Р°С‚РµР»СЊ СѓРґР°Р»С‘РЅ"})
	default:
		method(w)
	}
}
func (h *Handler) ReaderSearch(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		method(w)
		return
	}
	name := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("name")))
	result := make([]models.Reader, 0)
	for _, reader := range h.Readers.List() {
		fullName := strings.ToLower(reader.FirstName + " " + reader.LastName)
		if name == "" || strings.Contains(fullName, name) {
			result = append(result, reader)
		}
	}
	response.OK(w, 200, result)
}

func (h *Handler) ReaderLoans(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		method(w)
		return
	}
	n, e := id(r)
	if e != nil || n < 1 {
		response.Fail(w, 400, "INVALID_ID", "РќРµРєРѕСЂСЂРµРєС‚РЅС‹Р№ ID")
		return
	}
	v, e := h.Readers.Loans(n)
	if e != nil {
		serviceError(w, e)
		return
	}
	response.OK(w, 200, v)
}
func (h *Handler) LoansCollection(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case "GET":
		response.OK(w, 200, h.Loans.List(false))
	case "POST":
		var v struct {
			BookID   int `json:"bookId"`
			ReaderID int `json:"readerId"`
		}
		if e := decode(r, &v); e != nil {
			response.Fail(w, 400, "INVALID_JSON", e.Error())
			return
		}
		if v.BookID < 1 || v.ReaderID < 1 {
			response.Fail(w, 400, "VALIDATION_ERROR", "bookId Рё readerId РѕР±СЏР·Р°С‚РµР»СЊРЅС‹")
			return
		}
		x, e := h.Loans.Create(v.BookID, v.ReaderID)
		if e != nil {
			serviceError(w, e)
			return
		}
		response.OK(w, 201, x)
	default:
		method(w)
	}
}
func (h *Handler) LoanItem(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		method(w)
		return
	}
	n, e := id(r)
	if e != nil || n < 1 {
		response.Fail(w, 400, "INVALID_ID", "РќРµРєРѕСЂСЂРµРєС‚РЅС‹Р№ ID")
		return
	}
	v, e := h.Loans.Get(n)
	if e != nil {
		serviceError(w, e)
		return
	}
	response.OK(w, 200, v)
}
func (h *Handler) ReturnLoan(w http.ResponseWriter, r *http.Request) {
	if r.Method != "PUT" {
		method(w)
		return
	}
	n, e := id(r)
	if e != nil || n < 1 {
		response.Fail(w, 400, "INVALID_ID", "РќРµРєРѕСЂСЂРµРєС‚РЅС‹Р№ ID")
		return
	}
	v, e := h.Loans.Return(n)
	if e != nil {
		serviceError(w, e)
		return
	}
	response.OK(w, 200, v)
}
func (h *Handler) ActiveLoans(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		method(w)
		return
	}
	response.OK(w, 200, h.Loans.List(true))
}
func (h *Handler) Statistics(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		method(w)
		return
	}
	response.OK(w, 200, h.Loans.Statistics())
}
func (h *Handler) Health(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		method(w)
		return
	}
	response.OK(w, 200, map[string]string{"message": "Library Management API is running"})
}
