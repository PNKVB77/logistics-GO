package middleware

import (
	"context"
	"net/http"
	"strings"

	"kultura-logistics/internal/auth"
)

type (
	userIDKey struct{}
	roleKey   struct{}
)

// Открытые маршруты. Всё остальное закрыто по умолчанию.
// Выбран GET /health (как уже сделано в проекте).
var publicRoutes = map[string]bool{
	"POST /auth/register": true,
	"POST /auth/login":    true,
	"GET /health":         true,
}

func isPublic(r *http.Request) bool {
	return publicRoutes[r.Method+" "+r.URL.Path]
}

func unauthorized(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("WWW-Authenticate", "Bearer")
	w.WriteHeader(http.StatusUnauthorized)
	_, _ = w.Write([]byte(`{"error":"unauthorized"}`))
}

func Auth(secret []byte) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if isPublic(r) {
				next.ServeHTTP(w, r)
				return
			}
			token, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
			if !ok || token == "" {
				unauthorized(w)
				return
			}
			userID, err := auth.ParseToken(secret, token)
			if err != nil {
				unauthorized(w)
				return
			}
			ctx := context.WithValue(r.Context(), userIDKey{}, userID)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// LoadRole подгружает роль пользователя из БД после Auth.
// Если пользователь удалён или роль не получена — отвечает 401.
func LoadRole(lookup func(ctx context.Context, userID int) (string, error)) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if isPublic(r) {
				next.ServeHTTP(w, r)
				return
			}
			userID, ok := UserIDFromContext(r.Context())
			if !ok {
				unauthorized(w)
				return
			}
			role, err := lookup(r.Context(), userID)
			if err != nil {
				unauthorized(w)
				return
			}
			ctx := context.WithValue(r.Context(), roleKey{}, role)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func UserIDFromContext(ctx context.Context) (int, bool) {
	id, ok := ctx.Value(userIDKey{}).(int)
	return id, ok
}

func RoleFromContext(ctx context.Context) (string, bool) {
	role, ok := ctx.Value(roleKey{}).(string)
	return role, ok
}

// ContextWithRole удобен в unit-тестах обработчиков.
func ContextWithRole(ctx context.Context, role string) context.Context {
	return context.WithValue(ctx, roleKey{}, role)
}
