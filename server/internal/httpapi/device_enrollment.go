package httpapi

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"net/http"
	"time"
)

func (s *Server) createDeviceEnrollmentCode(w http.ResponseWriter, r *http.Request) {
	if s.db == nil {
		writeError(w, http.StatusServiceUnavailable, "database_unavailable")
		return
	}
	expected := "Bearer " + s.adminAPIKey
	provided := r.Header.Get("Authorization")
	if s.adminAPIKey == "" || len(provided) != len(expected) || subtle.ConstantTimeCompare([]byte(provided), []byte(expected)) != 1 {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	raw := make([]byte, 24)
	if _, err := rand.Read(raw); err != nil {
		writeError(w, http.StatusInternalServerError, "code_generation_failed")
		return
	}
	code := hex.EncodeToString(raw)
	expires := time.Now().UTC().Add(30 * time.Minute)
	if _, err := s.db.ExecContext(r.Context(), "INSERT INTO device_enrollment_codes (code_hash, expires_at) VALUES (?, ?)", tokenHash(code), expires); err != nil {
		writeError(w, http.StatusInternalServerError, "code_create_failed")
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"enrollment_code": code, "expires_in": 1800, "uses": 1})
}
