package handler

import (
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/sinergiairmandiri/water-treatment/backend/internal/auth"
	"github.com/sinergiairmandiri/water-treatment/backend/internal/store"
	"golang.org/x/crypto/bcrypt"
)

type AdminAuthConfig struct {
	JWTSecret string
	Issuer    string
	TokenTTL  time.Duration
}

type adminLoginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type adminLoginResponse struct {
	Status    string `json:"status"`
	Token     string `json:"token,omitempty"`
	ExpiresAt string `json:"expires_at,omitempty"`
	Message   string `json:"message,omitempty"`
}

func AdminLogin(authStore store.AuthStore, config AdminAuthConfig) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		if r.Method != http.MethodPost {
			w.WriteHeader(http.StatusMethodNotAllowed)
			_ = json.NewEncoder(w).Encode(adminLoginResponse{Status: "error", Message: "method not allowed"})
			return
		}

		defer r.Body.Close()

		var payload adminLoginRequest
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			_ = json.NewEncoder(w).Encode(adminLoginResponse{Status: "error", Message: "invalid request body"})
			return
		}

		username := strings.TrimSpace(payload.Username)
		password := payload.Password
		if username == "" || strings.TrimSpace(password) == "" {
			w.WriteHeader(http.StatusBadRequest)
			_ = json.NewEncoder(w).Encode(adminLoginResponse{Status: "error", Message: "username and password are required"})
			return
		}

		user, found, err := authStore.GetAdminUserByUsername(r.Context(), username)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			_ = json.NewEncoder(w).Encode(adminLoginResponse{Status: "error", Message: "failed to authenticate"})
			return
		}
		if !found {
			w.WriteHeader(http.StatusUnauthorized)
			_ = json.NewEncoder(w).Encode(adminLoginResponse{Status: "error", Message: "invalid username or password"})
			return
		}

		if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)); err != nil {
			w.WriteHeader(http.StatusUnauthorized)
			_ = json.NewEncoder(w).Encode(adminLoginResponse{Status: "error", Message: "invalid username or password"})
			return
		}

		token, expiresAt, err := auth.IssueAdminToken(config.JWTSecret, config.Issuer, user.Username, config.TokenTTL)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			_ = json.NewEncoder(w).Encode(adminLoginResponse{Status: "error", Message: "failed to issue token"})
			return
		}

		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(adminLoginResponse{
			Status:    "ok",
			Token:     token,
			ExpiresAt: expiresAt.Format(time.RFC3339),
		})
	})
}

func authorizeAdminRequest(r *http.Request, config AdminAuthConfig) bool {
	authorization := strings.TrimSpace(r.Header.Get("Authorization"))
	if !strings.HasPrefix(strings.ToLower(authorization), "bearer ") {
		return false
	}

	tokenText := strings.TrimSpace(authorization[len("Bearer "):])
	if tokenText == "" {
		return false
	}

	_, err := auth.ParseAdminToken(config.JWTSecret, tokenText)
	return err == nil
}
