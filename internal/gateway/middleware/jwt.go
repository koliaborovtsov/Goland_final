package middleware

import (
	"context"
	"net/http"
	"strings"

	"finapp/internal/shared/httpx"
	"finapp/internal/shared/jwtx"
)

type ctxKey string

const userIDKey ctxKey = "uid"

func JWT(secret string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			h := r.Header.Get("Authorization")
			if !strings.HasPrefix(h, "Bearer ") {
				httpx.WriteError(w, 401, "unauthorized", "missing bearer token")
				return
			}
			c, err := jwtx.Parse(secret, strings.TrimPrefix(h, "Bearer "))
			if err != nil {
				httpx.WriteError(w, 401, "unauthorized", "invalid token")
				return
			}
			ctx := context.WithValue(r.Context(), userIDKey, c.UserID)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func UserID(r *http.Request) string {
	v, _ := r.Context().Value(userIDKey).(string)
	return v
}
