package middleware

import (
	"context"
	"net/http"
	"strings"

	"github.com/golang-jwt/jwt/v5"

	"library-management-api/internal/response"
)

type contextKey string

const (
	userIDKey   contextKey = "userID"
	userRoleKey contextKey = "userRole"
)

type TokenClaims struct {
	UserID int    `json:"userId"`
	Role   string `json:"role"`
	jwt.RegisteredClaims
}

func Auth(secret string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(
			w http.ResponseWriter,
			r *http.Request,
		) {
			header := r.Header.Get("Authorization")
			parts := strings.SplitN(header, " ", 2)

			if len(parts) != 2 ||
				!strings.EqualFold(parts[0], "Bearer") ||
				strings.TrimSpace(parts[1]) == "" {
				response.Fail(
					w,
					http.StatusUnauthorized,
					"UNAUTHORIZED",
					"Authentication token is required",
				)
				return
			}

			token, err := jwt.ParseWithClaims(
				parts[1],
				&TokenClaims{},
				func(token *jwt.Token) (any, error) {
					if token.Method.Alg() != jwt.SigningMethodHS256.Alg() {
						return nil, jwt.ErrSignatureInvalid
					}
					return []byte(secret), nil
				},
			)

			if err != nil || !token.Valid {
				response.Fail(
					w,
					http.StatusUnauthorized,
					"INVALID_TOKEN",
					"Invalid or expired authentication token",
				)
				return
			}

			claims, ok := token.Claims.(*TokenClaims)
			if !ok ||
				claims.UserID < 1 ||
				(claims.Role != "ADMIN" && claims.Role != "USER") {
				response.Fail(
					w,
					http.StatusUnauthorized,
					"INVALID_TOKEN",
					"Invalid authentication token",
				)
				return
			}

			ctx := context.WithValue(
				r.Context(),
				userIDKey,
				claims.UserID,
			)
			ctx = context.WithValue(
				ctx,
				userRoleKey,
				claims.Role,
			)

			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func RequireRole(role string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(
			w http.ResponseWriter,
			r *http.Request,
		) {
			userRole, ok := r.Context().Value(userRoleKey).(string)
			if !ok || userRole != role {
				response.Fail(
					w,
					http.StatusForbidden,
					"FORBIDDEN",
					"Insufficient permissions",
				)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

func RequireRoleForMethods(
	role string,
	methods ...string,
) func(http.Handler) http.Handler {
	protected := make(map[string]bool, len(methods))

	for _, method := range methods {
		protected[method] = true
	}

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(
			w http.ResponseWriter,
			r *http.Request,
		) {
			if !protected[r.Method] {
				next.ServeHTTP(w, r)
				return
			}

			RequireRole(role)(next).ServeHTTP(w, r)
		})
	}
}

func UserIDFromContext(ctx context.Context) (int, bool) {
	id, ok := ctx.Value(userIDKey).(int)
	return id, ok
}

func UserRoleFromContext(ctx context.Context) (string, bool) {
	role, ok := ctx.Value(userRoleKey).(string)
	return role, ok
}
