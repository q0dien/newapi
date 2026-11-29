package handlers

import (
	"context"
	"library-management-api/internal/response"
	"net/http"
	"time"
)

func (h *Handler) HealthDB(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		method(w)
		return
	}
	if h.DB == nil {
		response.Fail(w, http.StatusServiceUnavailable, "DATABASE_UNAVAILABLE", "Database connection is not configured")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()
	if err := h.DB.PingContext(ctx); err != nil {
		response.Fail(w, http.StatusServiceUnavailable, "DATABASE_UNAVAILABLE", "Database is unavailable")
		return
	}
	response.OK(w, http.StatusOK, map[string]string{"database": "connected"})
}
