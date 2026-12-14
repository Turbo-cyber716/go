package httpapi

import (
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/Turbo-cyber716/go/server/internal/auth"
	"golang.org/x/crypto/bcrypt"
)

type credentials struct {
	Email string `json:"email"`
	Password string `json:"password"`
}

func (s *Server) register(w http.ResponseWriter, r *http.Request) {
	if s.db == nil { writeError(w, http.StatusServiceUnavailable, "database_unavailable"); return }
	var input credentials
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 8*1024)).Decode(&input); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json"); return
	}
	input.Email = strings.ToLower(strings.TrimSpace(input.Email))
	if !validEmail(input.Email) || len(input.Password) < 10 || len(input.Password) > 72 {
		writeError(w, http.StatusBadRequest, "email_invalid_or_password_length_invalid"); return
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
	if err != nil { writeError(w, http.StatusInternalServerError, "password_hash_failed"); return }
	result, err := s.db.ExecContext(r.Context(), "INSERT INTO users (email, password_hash) VALUES (?, ?)", input.Email, string(hash))
	if err != nil {
		writeError(w, http.StatusConflict, "email_already_registered"); return
	}
	userID, err := result.LastInsertId()
	if err != nil { writeError(w, http.StatusInternalServerError, "user_create_failed"); return }
	s.issueAuth(w, uint64(userID))
}

func (s *Server) login(w http.ResponseWriter, r *http.Request) {
	if s.db == nil { writeError(w, http.StatusServiceUnavailable, "database_unavailable"); return }
	var input credentials
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 8*1024)).Decode(&input); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json"); return
	}
	input.Email = strings.ToLower(strings.TrimSpace(input.Email))
	var id uint64
	var hash, status string
	err := s.db.QueryRowContext(r.Context(), "SELECT id, password_hash, status FROM users WHERE email = ?", input.Email).Scan(&id, &hash, &status)
	if errors.Is(err, sql.ErrNoRows) || (err == nil && (status != "active" || bcrypt.CompareHashAndPassword([]byte(hash), []byte(input.Password)) != nil)) {
		writeError(w, http.StatusUnauthorized, "invalid_credentials"); return
	}
	if err != nil { writeError(w, http.StatusInternalServerError, "login_failed"); return }
	s.issueAuth(w, id)
}

func (s *Server) me(w http.ResponseWriter, r *http.Request) {
	claims, ok := s.authenticate(r)
	if !ok { writeError(w, http.StatusUnauthorized, "unauthorized"); return }
	var email string
	if err := s.db.QueryRowContext(r.Context(), "SELECT email FROM users WHERE id = ? AND status = 'active'", claims.UserID).Scan(&email); err != nil {
		writeError(w, http.StatusUnauthorized, "unauthorized"); return
	}
	writeJSON(w, http.StatusOK, map[string]any{"id": claims.UserID, "email": email})
}

func (s *Server) issueAuth(w http.ResponseWriter, userID uint64) {
	token, err := auth.Issue(userID, s.jwtSecret, 24*time.Hour)
	if err != nil { writeError(w, http.StatusInternalServerError, "token_configuration_error"); return }
	writeJSON(w, http.StatusOK, map[string]any{"access_token": token, "token_type": "Bearer", "expires_in": 86400})
}

func (s *Server) authenticate(r *http.Request) (auth.Claims, bool) {
	value := strings.TrimSpace(r.Header.Get("Authorization"))
	if !strings.HasPrefix(value, "Bearer ") { return auth.Claims{}, false }
	claims, err := auth.Verify(strings.TrimPrefix(value, "Bearer "), s.jwtSecret)
	return claims, err == nil
}

func validEmail(value string) bool {
	at := strings.LastIndexByte(value, '@')
	return at > 0 && at < len(value)-3 && strings.Contains(value[at+1:], ".") && len(value) <= 190
}

func writeError(w http.ResponseWriter, status int, code string) {
	writeJSON(w, status, map[string]string{"error": code})
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}
