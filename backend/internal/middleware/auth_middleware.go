package middleware

import (
	"context"
	"net/http"
	"strings"

	"github.com/Son-VA/ASonBet/backend/internal/service"
)

type contextKey string

const userIDContextKey contextKey = "user_id"

// AuthMiddleware : Verify JWT bearer token and attach user ID to request context
func AuthMiddleware(authService *service.AuthService) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			authHeader := r.Header.Get("Authorization")
			if authHeader == "" {
				http.Error(w, `"error":"missing authorization header"`, http.StatusUnauthorized)
				return
			}

			// Expect header format: "Bearer <token>"
			parts := strings.SplitN(authHeader, " ", 2)
			if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
				http.Error(w, `"error":"invalid authorization header format"`, http.StatusUnauthorized)
				return
			}

			claims, err := authService.ValidateToken(parts[1])
			if err != nil {
				http.Error(w, `"error":"invalid or expired token"`, http.StatusUnauthorized)
				return
			}

			// Store authenticated user_id inside request context for downstream handlers
			ctx := context.WithValue(r.Context(), userIDContextKey, claims.UserID)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// GetUserIDFromContext : Extract the authenticated user ID stored by AuthMiddleware
func GetUserIDFromContext(ctx context.Context) (string, bool) {
	userID, ok := ctx.Value(userIDContextKey).(string)
	return userID, ok
}
