package middleware

import (
	"context"
	"net/http"
	"strings"

	"user-api/internal/response"
	"user-api/pkg/jwtutil"
)

type authCtxKey string

const UserIDKey authCtxKey = "user_id"
const UserRoleKey authCtxKey = "user_role"

// Auth validates the Bearer token on protected routes and injects the
// authenticated user's ID and role into the request context. Any module
// (cart, order, wishlist) can pull the current user via GetUserID(ctx).
func Auth(jwtSecret string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			header := r.Header.Get("Authorization")
			if header == "" || !strings.HasPrefix(header, "Bearer ") {
				response.Error(w, http.StatusUnauthorized, "UNAUTHORIZED", "missing or malformed authorization header", nil)
				return
			}

			tokenStr := strings.TrimPrefix(header, "Bearer ")
			claims, err := jwtutil.ParseToken(jwtSecret, tokenStr)
			if err != nil {
				response.Error(w, http.StatusUnauthorized, "UNAUTHORIZED", "invalid or expired token", nil)
				return
			}

			ctx := context.WithValue(r.Context(), UserIDKey, claims.UserID)
			ctx = context.WithValue(ctx, UserRoleKey, claims.Role)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func GetUserID(ctx context.Context) string {
	if id, ok := ctx.Value(UserIDKey).(string); ok {
		return id
	}
	return ""
}

func GetUserRole(ctx context.Context) string {
	if role, ok := ctx.Value(UserRoleKey).(string); ok {
		return role
	}
	return ""
}
