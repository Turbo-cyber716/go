package httpapi

import (
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math/big"
	"net/http"
	"strings"
	"time"
)

type tvRegistration struct {
	UUID string `json:"device_uuid"`
	Name string `json:"device_name"`
	Manufacturer string `json:"manufacturer"`
	Model string `json:"model"`
	AndroidVersion string `json:"android_version"`
	AppVersion string `json:"app_version"`
}

func (s *Server) registerTV(w http.ResponseWriter, r *http.Request) {
	if s.db == nil { writeError(w, http.StatusServiceUnavailable, "database_unavailable"); return }
	enrollmentCode := strings.TrimSpace(r.Header.Get("X-Device-Enrollment-Code"))
	if enrollmentCode == "" {
		writeError(w, http.StatusUnauthorized, "enrollment_code_required")
		return
	}
	tx, err := s.db.BeginTx(r.Context(), nil)
	if err != nil { writeError(w, http.StatusInternalServerError, "device_registration_failed"); return }
	defer tx.Rollback()
	var enrollmentID uint64
	err = tx.QueryRowContext(r.Context(), `SELECT id FROM device_enrollment_codes
		WHERE code_hash = ? AND consumed_at IS NULL AND expires_at > UTC_TIMESTAMP()
		FOR UPDATE`, tokenHash(enrollmentCode)).Scan(&enrollmentID)
	if err == sql.ErrNoRows { writeError(w, http.StatusUnauthorized, "enrollment_code_invalid_or_expired"); return }
	if err != nil { writeError(w, http.StatusInternalServerError, "device_registration_failed"); return }
	var input tvRegistration
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 8*1024)).Decode(&input); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json")
		return
	}
	input.UUID = strings.TrimSpace(input.UUID)
	input.Name = strings.TrimSpace(input.Name)
	if len(input.UUID) < 16 || len(input.UUID) > 64 || input.Name == "" || len(input.Name) > 120 {
		writeError(w, http.StatusBadRequest, "invalid_device_identity")
		return
	}
	rawToken := make([]byte, 32)
	if _, err := rand.Read(rawToken); err != nil {
		writeError(w, http.StatusInternalServerError, "credential_generation_failed")
		return
	}
	deviceToken := hex.EncodeToString(rawToken)
	hash := tokenHash(deviceToken)
	var deviceID uint64
	var existingStatus string
	err = tx.QueryRowContext(r.Context(), "SELECT id, status FROM tv_devices WHERE device_uuid = ? FOR UPDATE", input.UUID).Scan(&deviceID, &existingStatus)
	if err == sql.ErrNoRows {
		result, insertErr := tx.ExecContext(r.Context(), `INSERT INTO tv_devices
			(device_uuid, device_name, manufacturer, model, android_version, app_version, status)
			VALUES (?, ?, ?, ?, ?, ?, 'pending')`,
			input.UUID, input.Name, nullable(input.Manufacturer), nullable(input.Model), nullable(input.AndroidVersion), nullable(input.AppVersion))
		if insertErr != nil {
			writeError(w, http.StatusConflict, "device_already_registered")
			return
		}
		id, idErr := result.LastInsertId()
		if idErr != nil {
			writeError(w, http.StatusInternalServerError, "device_registration_failed")
			return
		}
		deviceID = uint64(id)
	} else if err != nil {
		writeError(w, http.StatusInternalServerError, "device_registration_failed")
		return
	} else if existingStatus == "disabled" {
		if _, err = tx.ExecContext(r.Context(), `UPDATE tv_devices SET device_name = ?, manufacturer = ?, model = ?,
			android_version = ?, app_version = ?, status = 'pending' WHERE id = ?`,
			input.Name, nullable(input.Manufacturer), nullable(input.Model), nullable(input.AndroidVersion), nullable(input.AppVersion), deviceID); err != nil {
			writeError(w, http.StatusInternalServerError, "device_registration_failed")
			return
		}
	} else {
		writeError(w, http.StatusConflict, "device_already_registered")
		return
	}
	if _, err = tx.ExecContext(r.Context(), "INSERT INTO device_credentials (device_id, token_hash) VALUES (?, ?)", deviceID, hash); err != nil {
		writeError(w, http.StatusInternalServerError, "device_credential_save_failed")
		return
	}
	if _, err = tx.ExecContext(r.Context(), "UPDATE device_enrollment_codes SET consumed_at = UTC_TIMESTAMP() WHERE id = ?", enrollmentID); err != nil {
		writeError(w, http.StatusInternalServerError, "device_registration_failed")
		return
	}
	if err = tx.Commit(); err != nil { writeError(w, http.StatusInternalServerError, "device_registration_failed"); return }
	writeJSON(w, http.StatusCreated, map[string]any{"device_id": deviceID, "device_token": deviceToken})
}

func (s *Server) createPairingCode(w http.ResponseWriter, r *http.Request) {
	if s.db == nil { writeError(w, http.StatusServiceUnavailable, "database_unavailable"); return }
	deviceID, ok := s.authenticateDevice(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	n, err := rand.Int(rand.Reader, big.NewInt(1000000))
	if err != nil {
		writeError(w, http.StatusInternalServerError, "pairing_code_generation_failed")
		return
	}
	code := fmt.Sprintf("%06d", n.Int64())
	_, err = s.db.ExecContext(r.Context(), `INSERT INTO device_pairing_codes
		(device_id, code_hash, expires_at) VALUES (?, ?, ?)`,
		deviceID, tokenHash(code), time.Now().UTC().Add(5*time.Minute))
	if err != nil {
		writeError(w, http.StatusConflict, "pairing_code_collision_retry")
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"pairing_code": code, "expires_in": 300})
}

func (s *Server) pairDevice(w http.ResponseWriter, r *http.Request) {
	if s.db == nil { writeError(w, http.StatusServiceUnavailable, "database_unavailable"); return }
	claims, ok := s.authenticate(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	var input struct { Code string `json:"code"` }
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1024)).Decode(&input); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json")
		return
	}
	input.Code = strings.TrimSpace(input.Code)
	if len(input.Code) != 6 {
		writeError(w, http.StatusBadRequest, "invalid_pairing_code")
		return
	}
	tx, err := s.db.BeginTx(r.Context(), &sql.TxOptions{Isolation: sql.LevelReadCommitted})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "pairing_failed")
		return
	}
	defer tx.Rollback()
	var codeID, deviceID uint64
	err = tx.QueryRowContext(r.Context(), `SELECT id, device_id FROM device_pairing_codes
		WHERE code_hash = ? AND consumed_at IS NULL AND expires_at > UTC_TIMESTAMP()
		FOR UPDATE`, tokenHash(input.Code)).Scan(&codeID, &deviceID)
	if err == sql.ErrNoRows {
		writeError(w, http.StatusNotFound, "pairing_code_invalid_or_expired")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "pairing_failed")
		return
	}
	if _, err = tx.ExecContext(r.Context(), "INSERT INTO user_tv_devices (user_id, device_id, role) VALUES (?, ?, 'owner')", claims.UserID, deviceID); err != nil {
		writeError(w, http.StatusConflict, "device_already_bound_or_pairing_failed")
		return
	}
	if _, err = tx.ExecContext(r.Context(), "UPDATE device_pairing_codes SET consumed_at = UTC_TIMESTAMP() WHERE id = ?", codeID); err != nil {
		writeError(w, http.StatusInternalServerError, "pairing_failed")
		return
	}
	if _, err = tx.ExecContext(r.Context(), "UPDATE tv_devices SET status = 'offline' WHERE id = ?", deviceID); err != nil {
		writeError(w, http.StatusInternalServerError, "pairing_failed")
		return
	}
	if err = tx.Commit(); err != nil {
		writeError(w, http.StatusInternalServerError, "pairing_failed")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"device_id": deviceID, "paired": true})
}

func (s *Server) listDevices(w http.ResponseWriter, r *http.Request) {
	if s.db == nil { writeError(w, http.StatusServiceUnavailable, "database_unavailable"); return }
	claims, ok := s.authenticate(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	rows, err := s.db.QueryContext(r.Context(), `SELECT d.id, d.device_uuid, d.device_name,
		d.manufacturer, d.model, d.android_version, d.app_version, d.status, d.last_seen_at
		FROM tv_devices d INNER JOIN user_tv_devices ud ON ud.device_id = d.id
		WHERE ud.user_id = ? ORDER BY d.created_at DESC`, claims.UserID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "device_list_failed")
		return
	}
	defer rows.Close()
	type device struct {
		ID uint64 `json:"id"`
		UUID string `json:"device_uuid"`
		Name string `json:"device_name"`
		Manufacturer *string `json:"manufacturer"`
		Model *string `json:"model"`
		AndroidVersion *string `json:"android_version"`
		AppVersion *string `json:"app_version"`
		Status string `json:"status"`
		LastSeenAt *time.Time `json:"last_seen_at"`
	}
	devices := make([]device, 0)
	for rows.Next() {
		var item device
		if err := rows.Scan(&item.ID, &item.UUID, &item.Name, &item.Manufacturer, &item.Model, &item.AndroidVersion, &item.AppVersion, &item.Status, &item.LastSeenAt); err != nil {
			writeError(w, http.StatusInternalServerError, "device_list_failed")
			return
		}
		devices = append(devices, item)
	}
	if err := rows.Err(); err != nil {
		writeError(w, http.StatusInternalServerError, "device_list_failed")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": devices})
}

func (s *Server) authenticateDevice(r *http.Request) (uint64, bool) {
	value := strings.TrimSpace(r.Header.Get("Authorization"))
	if !strings.HasPrefix(value, "Bearer ") || s.db == nil {
		return 0, false
	}
	var deviceID uint64
	err := s.db.QueryRowContext(r.Context(), `SELECT device_id FROM device_credentials
		WHERE token_hash = ? AND revoked_at IS NULL`, tokenHash(strings.TrimPrefix(value, "Bearer "))).Scan(&deviceID)
	return deviceID, err == nil
}

func tokenHash(value string) string {
	sum := sha256.Sum256([]byte(value))
	return hex.EncodeToString(sum[:])
}

func nullable(value string) any {
	value = strings.TrimSpace(value)
	if value == "" { return nil }
	return value
}
