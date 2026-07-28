package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// Secret key used to sign JWTs (Keep this safe! Load from env vars in production)
var jwtSecretKey = []byte("super-secret-32-byte-long-key!!")

// Context key for user claims
type contextKey string

const userClaimsKey contextKey = "userClaims"

// Claims struct representing the payload stored inside the JWT
type CustomClaims struct {
	Username string `json:"username"`
	Role     string `json:"role"`
	jwt.RegisteredClaims
}

// User credentials payload for /login
type LoginCredentials struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

// In-memory mock database
var mockDB = map[string]string{
	"alice": "password123",
	"bob":   "secret456",
}

// --- JWT HELPER FUNCTIONS ---

// GenerateJWT creates a signed JWT string with custom claims
func GenerateJWT(username, role string) (string, error) {
	claims := CustomClaims{
		Username: username,
		Role:     role,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(15 * time.Minute)), // Token expires in 15 mins
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			Issuer:    "go-jwt-auth-app",
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(jwtSecretKey)
}

// ValidateJWT parses and verifies the validity of a JWT string
func ValidateJWT(tokenStr string) (*CustomClaims, error) {
	token, err := jwt.ParseWithClaims(tokenStr, &CustomClaims{}, func(token *jwt.Token) (interface{}, error) {
		// Ensure signing method is HMAC (HS256)
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return jwtSecretKey, nil
	})

	if err != nil {
		return nil, err
	}

	claims, ok := token.Claims.(*CustomClaims)
	if !ok || !token.Valid {
		return nil, fmt.Errorf("invalid token claims")
	}

	return claims, nil
}

// --- HTTP HANDLERS ---

// LoginHandler validates user credentials and issues a JWT
func LoginHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var creds LoginCredentials
	if err := json.NewDecoder(r.Body).Decode(&creds); err != nil {
		http.Error(w, "Invalid JSON body", http.StatusBadRequest)
		return
	}

	// Simple password check against mock DB
	expectedPassword, exists := mockDB[creds.Username]
	if !exists || expectedPassword != creds.Password {
		http.Error(w, "Invalid username or password", http.StatusUnauthorized)
		return
	}

	// Issue token
	token, err := GenerateJWT(creds.Username, "admin")
	if err != nil {
		http.Error(w, "Could not generate token", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"token": token})
}

// ProtectedHandler handles requests to restricted endpoints
func ProtectedHandler(w http.ResponseWriter, r *http.Request) {
	claims, ok := r.Context().Value(userClaimsKey).(*CustomClaims)
	if !ok {
		http.Error(w, "Unable to retrieve claims", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"message": fmt.Sprintf("Welcome, %s!", claims.Username),
		"role":    claims.Role,
		"expires": claims.ExpiresAt.Time,
	})
}

// --- MIDDLEWARE ---

// AuthMiddleware inspects the Authorization header and validates the token
func AuthMiddleware(next http.HandlerFunc) http.HandlerFunc {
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

		claims, err := ValidateJWT(parts[1])
		if err != nil {
			http.Error(w, fmt.Sprintf("Unauthorized: %v", err), http.StatusUnauthorized)
			return
		}

		// Pass user claims down the request context chain
		ctx := context.WithValue(r.Context(), userClaimsKey, claims)
		next.ServeHTTP(w, r.WithContext(ctx))
	}
}

// --- MAIN SERVER ---

func main() {
	mux := http.NewServeMux()

	// Public Route
	mux.HandleFunc("/login", LoginHandler)

	// Protected Route wrapped in AuthMiddleware
	mux.HandleFunc("/protected", AuthMiddleware(ProtectedHandler))

	fmt.Println("Server running on http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", mux))
}
