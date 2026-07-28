package handlers

import (
	"encoding/json"
	"go-jwt-auth/internal/models"
	"go-jwt-auth/internal/repository"
	"go-jwt-auth/internal/security"
	"net/http"
)

type Service struct {
	MockRepository *repository.MockRepository
	JWTManager     *security.JWTManager
}

func NewService(repo *repository.MockRepository, jwtMgr *security.JWTManager) *Service {

	return &Service{
		MockRepository: repo,
		JWTManager:     jwtMgr,
	}
}

func (s *Service) LoginHandler(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var creds models.LoginCredentials

	if err := json.NewDecoder(r.Body).Decode(&creds); err != nil {
		http.Error(w, "Invalid JSON body", http.StatusBadRequest)
		return
	}

	// Simple password check against mock DB
	exists := s.MockRepository.Validate(creds.Username, creds.Password)
	if !exists {
		http.Error(w, "Invalid username or password", http.StatusUnauthorized)
		return
	}

	// Issue token
	token, err := s.JWTManager.GenerateJWT(creds.Username, "admin")
	if err != nil {
		http.Error(w, "Could not generate token", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"token": token})
}
