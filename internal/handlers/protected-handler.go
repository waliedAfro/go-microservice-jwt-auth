package handlers

import (
	"encoding/json"
	"fmt"
	"go-jwt-auth/internal/security"

	"net/http"
)

// ProtectedHandler handles requests to restricted endpoints
func (s *Service) ProtectedHandler(w http.ResponseWriter, r *http.Request) {

	claims, ok := security.GetUserClaims(r.Context())

	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"message": fmt.Sprintf("Welcome, %s!", claims.Username),
		"role":    claims.Role,
		"expires": claims.ExpiresAt.Time,
	})
}
