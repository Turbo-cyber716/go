package httpapi

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"time"
)

const maxWebRTCSignalBytes = 256 * 1024

type webRTCSignalInput struct {
	Type    string          `json:"type"`
	Payload json.RawMessage `json:"payload"`
}

type webRTCSignal struct {
	ID        uint64          `json:"id"`
	Type      string          `json:"type"`
	Payload   json.RawMessage `json:"payload"`
	CreatedAt time.Time       `json:"created_at"`
}

func validSignalPayload(raw json.RawMessage) bool {
	if len(raw) == 0 || len(raw) > maxWebRTCSignalBytes || !json.Valid(raw) {
		return false
	}
	trimmed := strings.TrimSpace(string(raw))
	return strings.HasPrefix(trimmed, "{")
}

func (s *Server) postWebRTCSignal(w http.ResponseWriter, r *http.Request) {
	if s.db == nil {
		writeError(w, http.StatusServiceUnavailable, "database_unavailable")
		return
	}
	claims, ok := s.authenticate(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	sessionID := r.PathValue("sessionID")
	var deviceID uint64
	err := s.db.QueryRowContext(r.Context(), `SELECT device_id FROM control_sessions
		WHERE id = ? AND user_id = ? AND status = 'active'
		AND approved_at > DATE_SUB(UTC_TIMESTAMP(), INTERVAL 30 MINUTE)`, sessionID, claims.UserID).Scan(&deviceID)
	if err != nil {
		if err == sql.ErrNoRows {
			writeError(w, http.StatusForbidden, "active_control_session_required")
		} else {
			writeError(w, http.StatusInternalServerError, "session_lookup_failed")
		}
		return
	}
	var input webRTCSignalInput
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxWebRTCSignalBytes+1024)).Decode(&input); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json")
		return
	}
	input.Type = strings.TrimSpace(input.Type)
	if input.Type != "offer" && input.Type != "ice-candidate" && input.Type != "end" {
		writeError(w, http.StatusBadRequest, "signal_type_not_allowed_for_web")
		return
	}
	if !validSignalPayload(input.Payload) {
		writeError(w, http.StatusBadRequest, "invalid_signal_payload")
		return
	}
	s.connectionsMu.RLock()
	client := s.connections[deviceID]
	s.connectionsMu.RUnlock()
	if client == nil {
		writeError(w, http.StatusConflict, "device_offline")
		return
	}
	_, _ = s.db.ExecContext(r.Context(), "DELETE FROM webrtc_signals WHERE created_at < DATE_SUB(UTC_TIMESTAMP(), INTERVAL 1 DAY)")
	if _, err := s.db.ExecContext(r.Context(), `INSERT INTO webrtc_signals (session_id, sender, signal_type, payload)
		VALUES (?, 'web', ?, ?)`, sessionID, input.Type, []byte(input.Payload)); err != nil {
		writeError(w, http.StatusInternalServerError, "signal_store_failed")
		return
	}
	client.writeMu.Lock()
	_ = client.conn.SetWriteDeadline(time.Now().Add(5 * time.Second))
	err = client.conn.WriteJSON(map[string]any{
		"type": "webrtc.signal", "session_id": sessionID,
		"signal_type": input.Type, "payload": input.Payload,
	})
	client.writeMu.Unlock()
	if err != nil {
		writeError(w, http.StatusConflict, "device_connection_lost")
		return
	}
	writeJSON(w, http.StatusAccepted, map[string]any{"accepted": true})
}

func (s *Server) getWebRTCSignals(w http.ResponseWriter, r *http.Request) {
	if s.db == nil {
		writeError(w, http.StatusServiceUnavailable, "database_unavailable")
		return
	}
	claims, ok := s.authenticate(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	sessionID := r.PathValue("sessionID")
	var active bool
	if err := s.db.QueryRowContext(r.Context(), `SELECT EXISTS(SELECT 1 FROM control_sessions
		WHERE id = ? AND user_id = ? AND status = 'active'
		AND approved_at > DATE_SUB(UTC_TIMESTAMP(), INTERVAL 30 MINUTE))`, sessionID, claims.UserID).Scan(&active); err != nil {
		writeError(w, http.StatusInternalServerError, "session_lookup_failed")
		return
	}
	if !active {
		writeError(w, http.StatusForbidden, "active_control_session_required")
		return
	}
	afterID, err := strconv.ParseUint(r.URL.Query().Get("after"), 10, 64)
	if err != nil && r.URL.Query().Get("after") != "" {
		writeError(w, http.StatusBadRequest, "invalid_cursor")
		return
	}
	rows, err := s.db.QueryContext(r.Context(), `SELECT id, signal_type, payload, created_at
		FROM webrtc_signals WHERE session_id = ? AND sender = 'tv' AND id > ?
		ORDER BY id ASC LIMIT 100`, sessionID, afterID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "signal_query_failed")
		return
	}
	defer rows.Close()
	signals := make([]webRTCSignal, 0)
	for rows.Next() {
		var item webRTCSignal
		var payload []byte
		if err := rows.Scan(&item.ID, &item.Type, &payload, &item.CreatedAt); err != nil {
			writeError(w, http.StatusInternalServerError, "signal_read_failed")
			return
		}
		item.Payload = append(json.RawMessage(nil), payload...)
		signals = append(signals, item)
	}
	if err := rows.Err(); err != nil {
		writeError(w, http.StatusInternalServerError, "signal_read_failed")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": signals})
}

func (s *Server) storeDeviceWebRTCSignal(deviceID uint64, sessionID, signalType string, payload json.RawMessage) bool {
	if s.db == nil || !validSignalPayload(payload) {
		return false
	}
	if signalType != "answer" && signalType != "ice-candidate" && signalType != "end" {
		return false
	}
	_, _ = s.db.Exec("DELETE FROM webrtc_signals WHERE created_at < DATE_SUB(UTC_TIMESTAMP(), INTERVAL 1 DAY)")
	result, err := s.db.Exec(`INSERT INTO webrtc_signals (session_id, sender, signal_type, payload)
		SELECT id, 'tv', ?, ? FROM control_sessions
		WHERE id = ? AND device_id = ? AND status = 'active'
		AND approved_at > DATE_SUB(UTC_TIMESTAMP(), INTERVAL 30 MINUTE)`,
		signalType, []byte(payload), sessionID, deviceID)
	if err != nil {
		s.logger.Printf("store WebRTC signal failed: %v", err)
		return false
	}
	affected, err := result.RowsAffected()
	return err == nil && affected == 1
}
