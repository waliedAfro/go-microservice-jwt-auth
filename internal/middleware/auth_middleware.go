package middleware

import (
	"fmt"
	"go-jwt-auth/internal/security"
	"net/http"
	"strings"
)

// --- MIDDLEWARE ---

// Middleware struct holds dependencies required by middleware handlers
type Middleware struct {
	jwtManager *security.JWTManager
}

// NewMiddleware constructs a new Middleware instance
func NewMiddleware(jwtMgr *security.JWTManager) *Middleware {
	return &Middleware{
		jwtManager: jwtMgr,
	}
}

// AuthMiddleware inspects the Authorization header and validates the token
func (jwt *Middleware) AuthMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		authHeader := r.Header.Get("Authorization")
		if authHeader == "" {
			http.Error(w, "Authorization header missing", http.StatusUnauthorized)
			return
		}

		// Expect format: "Bearer <token>"
		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || strings.ToLower(parts[0]) != "bearer" {
			http.Error(w, "Invalid Authorization header format", http.StatusUnauthorized)
			return
		}

		claims, err := jwt.jwtManager.ValidateJWT(parts[1])
		if err != nil {
			http.Error(w, fmt.Sprintf("Unauthorized: %v", err), http.StatusUnauthorized)
			return
		}

		// Pass user claims down the request context chain
		ctx := security.SetUserClaims(r.Context(), claims)
		next.ServeHTTP(w, r.WithContext(ctx))

	}
}
