package handlers

import (
	"errors"
	"net/http"

	"library-management-api/internal/middleware"
	"library-management-api/internal/response"
	"library-management-api/internal/services"
)

type AuthHandler struct {
	Auth *services.AuthService
}

func NewAuthHandler(auth *services.AuthService) *AuthHandler {
	return &AuthHandler{Auth: auth}
}

func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		method(w)
		return
	}

	var request struct {
		Username string `json:"username"`
		Email    string `json:"email"`
		Password string `json:"password"`
	}

	if err := decode(r, &request); err != nil {
		invalidJSON(w, err)
		return
	}

	user, err := h.Auth.Register(
		r.Context(),
		request.Username,
		request.Email,
		request.Password,
	)
	if err != nil {
		switch {
		case errors.Is(err, services.ErrEmailExists),
			errors.Is(err, services.ErrUsernameExists):
			response.Fail(w, 409, "USER_ALREADY_EXISTS", err.Error())

		case errors.Is(err, services.ErrInvalid):
			response.Fail(w, 400, "VALIDATION_ERROR", err.Error())

		default:
			serviceError(w, err)
		}
		return
	}

	response.OK(w, http.StatusCreated, user)
}

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		method(w)
		return
	}

	var request struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}

	if err := decode(r, &request); err != nil {
		invalidJSON(w, err)
		return
	}

	result, err := h.Auth.Login(
		r.Context(),
		request.Email,
		request.Password,
	)
	if err != nil {
		if errors.Is(err, services.ErrInvalidCredentials) {
			response.Fail(
				w,
				http.StatusUnauthorized,
				"INVALID_CREDENTIALS",
				"Invalid email or password",
			)
			return
		}

		serviceError(w, err)
		return
	}

	response.OK(w, http.StatusOK, result)
}

func (h *AuthHandler) Me(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		method(w)
		return
	}

	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		response.Fail(
			w,
			http.StatusUnauthorized,
			"UNAUTHORIZED",
			"Authentication required",
		)
		return
	}

	user, err := h.Auth.GetByID(r.Context(), userID)
	if err != nil {
		if errors.Is(err, services.ErrUserNotFound) {
			response.Fail(w, 404, "USER_NOT_FOUND", "User not found")
			return
		}

		serviceError(w, err)
		return
	}

	response.OK(w, http.StatusOK, user)
}

func invalidJSON(w http.ResponseWriter, err error) {
	response.Fail(w, http.StatusBadRequest, "INVALID_JSON", err.Error())
}
