package httpapi

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"net/http"
	"strconv"
	"time"

)

func newSessionID() (string, error) {
	raw := make([]byte, 16)
	if _, err := rand.Read(raw); err != nil { return "", err }
	raw[6] = (raw[6] & 0x0f) | 0x40
	raw[8] = (raw[8] & 0x3f) | 0x80
	value := hex.EncodeToString(raw)
	return value[:8] + "-" + value[8:12] + "-" + value[12:16] + "-" + value[16:20] + "-" + value[20:], nil
}

func (s *Server) requestControlSession(w http.ResponseWriter, r *http.Request) {
	if s.db == nil { writeError(w, http.StatusServiceUnavailable, "database_unavailable"); return }
	claims, ok := s.authenticate(r)
	if !ok { writeError(w, http.StatusUnauthorized, "unauthorized"); return }
	deviceID, err := strconv.ParseUint(r.PathValue("id"), 10, 64)
	if err != nil || deviceID == 0 { writeError(w, http.StatusBadRequest, "invalid_device_id"); return }
	var owned bool
	if err := s.db.QueryRowContext(r.Context(), "SELECT EXISTS(SELECT 1 FROM user_tv_devices WHERE user_id = ? AND device_id = ?)", claims.UserID, deviceID).Scan(&owned); err != nil {
		writeError(w, http.StatusInternalServerError, "device_access_check_failed"); return
	}
	if !owned { writeError(w, http.StatusNotFound, "device_not_found"); return }
	s.connectionsMu.RLock()
	client := s.connections[deviceID]
	s.connectionsMu.RUnlock()
	if client == nil { writeError(w, http.StatusConflict, "device_offline"); return }
	tx, err := s.db.BeginTx(r.Context(), nil)
	if err != nil { writeError(w, http.StatusInternalServerError, "session_create_failed"); return }
	defer tx.Rollback()
	var lockedID uint64
	if err = tx.QueryRowContext(r.Context(), "SELECT id FROM tv_devices WHERE id = ? FOR UPDATE", deviceID).Scan(&lockedID); err != nil {
		writeError(w, http.StatusNotFound, "device_not_found"); return
	}
	_, _ = tx.ExecContext(r.Context(), "UPDATE control_sessions SET status = 'expired', ended_at = UTC_TIMESTAMP(), end_reason = 'approval_timeout' WHERE device_id = ? AND status = 'requested' AND requested_at <= DATE_SUB(UTC_TIMESTAMP(), INTERVAL 2 MINUTE)", deviceID)
	var existing string
	err = tx.QueryRowContext(r.Context(), "SELECT id FROM control_sessions WHERE device_id = ? AND status IN ('requested','approved','active') ORDER BY requested_at DESC LIMIT 1", deviceID).Scan(&existing)
	if err == nil { writeError(w, http.StatusConflict, "control_session_already_exists"); return }
	if err != sql.ErrNoRows { writeError(w, http.StatusInternalServerError, "session_lookup_failed"); return }
	sessionID, err := newSessionID()
	if err != nil { writeError(w, http.StatusInternalServerError, "session_id_generation_failed"); return }
	if _, err = tx.ExecContext(r.Context(), "INSERT INTO control_sessions (id, user_id, device_id, status, requested_at) VALUES (?, ?, ?, 'requested', UTC_TIMESTAMP())", sessionID, claims.UserID, deviceID); err != nil {
		writeError(w, http.StatusInternalServerError, "session_create_failed"); return
	}
	if err = tx.Commit(); err != nil { writeError(w, http.StatusInternalServerError, "session_create_failed"); return }
	client.writeMu.Lock()
	_ = client.conn.SetWriteDeadline(time.Now().Add(5 * time.Second))
	err = client.conn.WriteJSON(map[string]any{"type":"session.requested","session_id":sessionID,"requested_at":time.Now().UTC()})
	client.writeMu.Unlock()
	if err != nil {
		_, _ = s.db.ExecContext(r.Context(), "UPDATE control_sessions SET status = 'expired', ended_at = UTC_TIMESTAMP(), end_reason = 'device_connection_lost' WHERE id = ? AND status = 'requested'", sessionID)
		writeError(w, http.StatusConflict, "device_connection_lost"); return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"session_id":sessionID,"status":"requested"})
}
func (s *Server) getControlSession(w http.ResponseWriter, r *http.Request) {
	if s.db == nil { writeError(w, http.StatusServiceUnavailable, "database_unavailable"); return }
	claims, ok := s.authenticate(r)
	if !ok { writeError(w, http.StatusUnauthorized, "unauthorized"); return }
	deviceID, err := strconv.ParseUint(r.PathValue("id"), 10, 64)
	if err != nil || deviceID == 0 { writeError(w, http.StatusBadRequest, "invalid_device_id"); return }
	_, _ = s.db.ExecContext(r.Context(), "UPDATE control_sessions SET status = 'expired', ended_at = UTC_TIMESTAMP(), end_reason = 'approval_timeout' WHERE device_id = ? AND user_id = ? AND status = 'requested' AND requested_at <= DATE_SUB(UTC_TIMESTAMP(), INTERVAL 2 MINUTE)", deviceID, claims.UserID)
	_, _ = s.db.ExecContext(r.Context(), "UPDATE control_sessions SET status = 'expired', ended_at = UTC_TIMESTAMP(), end_reason = 'maximum_duration' WHERE device_id = ? AND user_id = ? AND status = 'active' AND approved_at <= DATE_SUB(UTC_TIMESTAMP(), INTERVAL 30 MINUTE)", deviceID, claims.UserID)
	_, _ = s.db.ExecContext(r.Context(), "UPDATE control_sessions SET status = 'expired', ended_at = UTC_TIMESTAMP(), end_reason = 'maximum_duration' WHERE device_id = ? AND user_id = ? AND status = 'active' AND approved_at <= DATE_SUB(UTC_TIMESTAMP(), INTERVAL 30 MINUTE)", deviceID, claims.UserID)
	var sessionID, status string
	err = s.db.QueryRowContext(r.Context(), "SELECT id, status FROM control_sessions WHERE device_id = ? AND user_id = ? ORDER BY requested_at DESC LIMIT 1", deviceID, claims.UserID).Scan(&sessionID, &status)
	if err != nil {
		if err == sql.ErrNoRows { writeJSON(w, http.StatusOK, map[string]any{"session":nil}); return }
		writeError(w, http.StatusInternalServerError, "session_lookup_failed"); return
	}
	writeJSON(w, http.StatusOK, map[string]any{"session":map[string]string{"id":sessionID,"status":status}})
}

func (s *Server) endControlSession(w http.ResponseWriter, r *http.Request) {
	if s.db == nil { writeError(w, http.StatusServiceUnavailable, "database_unavailable"); return }
	claims, ok := s.authenticate(r)
	if !ok { writeError(w, http.StatusUnauthorized, "unauthorized"); return }
	sessionID := r.PathValue("sessionID")
	result, err := s.db.ExecContext(r.Context(), "UPDATE control_sessions SET status = 'ended', ended_at = UTC_TIMESTAMP(), end_reason = 'user_ended' WHERE id = ? AND user_id = ? AND status IN ('requested','approved','active')", sessionID, claims.UserID)
	if err != nil { writeError(w, http.StatusInternalServerError, "session_end_failed"); return }
	affected, _ := result.RowsAffected()
	if affected == 0 { writeError(w, http.StatusNotFound, "session_not_active"); return }
	var deviceID uint64
	if err := s.db.QueryRowContext(r.Context(), "SELECT device_id FROM control_sessions WHERE id = ?", sessionID).Scan(&deviceID); err == nil {
		s.connectionsMu.RLock()
		client := s.connections[deviceID]
		s.connectionsMu.RUnlock()
		if client != nil {
			client.writeMu.Lock()
			_ = client.conn.SetWriteDeadline(time.Now().Add(3*time.Second))
			_ = client.conn.WriteJSON(map[string]any{"type":"session.ended","session_id":sessionID})
			client.writeMu.Unlock()
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"ended":true})
}

func (s *Server) handleDeviceSessionResponse(deviceID uint64, sessionID string, approved bool) bool {
	status := "rejected"
	if approved { status = "active" }
	result, err := s.db.Exec("UPDATE control_sessions SET status = ?, approved_at = CASE WHEN ? = 'active' THEN UTC_TIMESTAMP() ELSE approved_at END, ended_at = CASE WHEN ? = 'rejected' THEN UTC_TIMESTAMP() ELSE ended_at END, end_reason = CASE WHEN ? = 'rejected' THEN 'tv_rejected' ELSE end_reason END WHERE id = ? AND device_id = ? AND status = 'requested' AND requested_at > DATE_SUB(UTC_TIMESTAMP(), INTERVAL 2 MINUTE)", status, status, status, status, sessionID, deviceID)
	if err != nil { s.logger.Printf("session response update failed: %v", err); return false }
	affected, err := result.RowsAffected()
	return err == nil && affected == 1
}
