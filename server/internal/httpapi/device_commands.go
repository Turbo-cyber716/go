package httpapi

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"time"
)

var allowedRemoteCommands = map[string]struct{}{
	"up": {}, "down": {}, "left": {}, "right": {}, "enter": {},
	"back": {}, "home": {}, "volume_up": {}, "volume_down": {}, "mute": {},
}

type remoteCommand struct {
	ID        string    `json:"command_id"`
	Type      string    `json:"type"`
	SessionID string    `json:"session_id"`
	Command   string    `json:"command"`
	CreatedAt time.Time `json:"created_at"`
}

func (s *Server) sendDeviceCommand(w http.ResponseWriter, r *http.Request) {
	if s.db == nil {
		writeError(w, http.StatusServiceUnavailable, "database_unavailable")
		return
	}
	claims, ok := s.authenticate(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	deviceID, err := strconv.ParseUint(r.PathValue("id"), 10, 64)
	if err != nil || deviceID == 0 {
		writeError(w, http.StatusBadRequest, "invalid_device_id")
		return
	}
	var owned bool
	if err := s.db.QueryRowContext(r.Context(), "SELECT EXISTS(SELECT 1 FROM user_tv_devices WHERE user_id = ? AND device_id = ?)", claims.UserID, deviceID).Scan(&owned); err != nil {
		writeError(w, http.StatusInternalServerError, "device_access_check_failed")
		return
	}
	if !owned {
		writeError(w, http.StatusNotFound, "device_not_found")
		return
	}

	// Bind every command to the exact approved session. The TV rejects commands
	// from an older session even if they arrive after a session transition.
	var sessionID string
	err = s.db.QueryRowContext(r.Context(), `SELECT id FROM control_sessions
		WHERE device_id = ? AND user_id = ? AND status = 'active'
		AND approved_at > DATE_SUB(UTC_TIMESTAMP(), INTERVAL 30 MINUTE)
		ORDER BY approved_at DESC LIMIT 1`, deviceID, claims.UserID).Scan(&sessionID)
	if err != nil {
		if err == sql.ErrNoRows {
			writeError(w, http.StatusForbidden, "control_session_required")
		} else {
			writeError(w, http.StatusInternalServerError, "session_check_failed")
		}
		return
	}

	var input struct {
		Command string `json:"command"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1024)).Decode(&input); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json")
		return
	}
	input.Command = strings.TrimSpace(input.Command)
	if _, ok := allowedRemoteCommands[input.Command]; !ok {
		writeError(w, http.StatusBadRequest, "command_not_allowed")
		return
	}

	s.connectionsMu.RLock()
	client := s.connections[deviceID]
	s.connectionsMu.RUnlock()
	if client == nil {
		writeError(w, http.StatusConflict, "device_offline")
		return
	}
	raw := make([]byte, 16)
	if _, err := rand.Read(raw); err != nil {
		writeError(w, http.StatusInternalServerError, "command_id_generation_failed")
		return
	}
	message := remoteCommand{
		ID: hex.EncodeToString(raw), Type: "remote.command",
		SessionID: sessionID, Command: input.Command, CreatedAt: time.Now().UTC(),
	}
	ack := make(chan string, 1)
	client.pendingMu.Lock()
	if client.pending == nil {
		client.pending = make(map[string]chan string)
	}
	client.pending[message.ID] = ack
	client.pendingMu.Unlock()
	defer func() {
		client.pendingMu.Lock()
		delete(client.pending, message.ID)
		client.pendingMu.Unlock()
	}()

	client.writeMu.Lock()
	_ = client.conn.SetWriteDeadline(time.Now().Add(5 * time.Second))
	err = client.conn.WriteJSON(message)
	client.writeMu.Unlock()
	if err != nil {
		writeError(w, http.StatusConflict, "device_connection_lost")
		return
	}

	select {
	case status := <-ack:
		writeJSON(w, http.StatusOK, map[string]any{"accepted": true, "command_id": message.ID, "status": status})
	case <-time.After(4 * time.Second):
		writeJSON(w, http.StatusAccepted, map[string]any{"accepted": true, "command_id": message.ID, "status": "pending"})
	case <-client.closed:
		writeError(w, http.StatusConflict, "device_connection_lost")
	case <-r.Context().Done():
		return
	}
}

func isAllowedRemoteCommand(command string) bool {
	_, ok := allowedRemoteCommands[command]
	return ok
}
