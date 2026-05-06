package auth

import (
	"context"
	"net/http"
	"strings"

	"github.com/marianop/snailey-walker-rewards/backend/internal/httperr"
)

type contextKey string

const ClaimsContextKey contextKey = "claims"

func AuthMiddleware(tokenSvc *TokenService) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			authHeader := r.Header.Get("Authorization")
			if authHeader == "" || !strings.HasPrefix(authHeader, "Bearer ") {
				httperr.RespondError(w, httperr.ErrUnauthorized, "UNAUTHORIZED", "Missing or invalid token", http.StatusUnauthorized)
				return
			}

			tokenString := strings.TrimPrefix(authHeader, "Bearer ")
			claims, err := tokenSvc.VerifyToken(tokenString)
			if err != nil {
				httperr.RespondError(w, err, "INVALID_TOKEN", "Token is invalid or expired", http.StatusUnauthorized)
				return
			}

			ctx := context.WithValue(r.Context(), ClaimsContextKey, claims)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func RequireCustomer(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		claims, ok := r.Context().Value(ClaimsContextKey).(*CustomClaims)
		if !ok || claims.CustomerID == nil {
			httperr.RespondError(w, httperr.ErrUnauthorized, "UNAUTHORIZED", "Customer token required", http.StatusUnauthorized)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func RequireAdmin(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		claims, ok := r.Context().Value(ClaimsContextKey).(*CustomClaims)
		if !ok || claims.AdminID == nil {
			httperr.RespondError(w, httperr.ErrUnauthorized, "UNAUTHORIZED", "Admin token required", http.StatusUnauthorized)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func RequireSuperAdmin(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		claims, ok := r.Context().Value(ClaimsContextKey).(*CustomClaims)
		if !ok || claims.AdminID == nil {
			httperr.RespondError(w, httperr.ErrUnauthorized, "UNAUTHORIZED", "Admin token required", http.StatusUnauthorized)
			return
		}
		if claims.Role != "superadmin" {
			httperr.RespondError(w, httperr.ErrUnauthorized, "FORBIDDEN", "Superadmin role required", http.StatusForbidden)
			return
		}
		next.ServeHTTP(w, r)
	})
}
