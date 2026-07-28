package router

import (
	"net/http"

	"go-jwt-auth/internal/config"
	"go-jwt-auth/internal/handlers"
	"go-jwt-auth/internal/middleware"
	"go-jwt-auth/internal/repository"
	"go-jwt-auth/internal/security"
)

func New() *http.ServeMux {

	cfg := config.Load()

	// Initialize dependencies
	jwtMgr := security.NewJWTManager(cfg.WTSecert, cfg.TokenExpiration)
	repo := repository.NewMockRepository()

	// Initialize handlers & middleware
	svc := handlers.NewService(repo, jwtMgr)
	mw := middleware.NewMiddleware(jwtMgr)

	mux := http.NewServeMux()

	// Public Routes
	mux.HandleFunc("/login", svc.LoginHandler)

	// Protected Routes (wrapped with AuthMiddleware using mux.Handle)
	mux.Handle("/protected", mw.AuthMiddleware(http.HandlerFunc(svc.ProtectedHandler)))

	return mux
}
