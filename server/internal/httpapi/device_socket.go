package httpapi

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/gorilla/websocket"
)

func (s *Server) deviceSocket(w http.ResponseWriter, r *http.Request) {
	if s.db == nil { writeError(w, http.StatusServiceUnavailable, "database_unavailable"); return }
	deviceID, ok := s.authenticateDevice(r)
	if !ok { deviceID, ok = s.consumeSimulatorTicket(r) }
	if !ok { http.Error(w, "unauthorized", http.StatusUnauthorized); return }
	conn, err := s.upgrader.Upgrade(w, r, nil)
	if err != nil { s.logger.Printf("websocket upgrade: %v", err); return }
	client := &deviceConnection{conn: conn, closed: make(chan struct{})}
	// A new socket must never inherit a previous remote-control authorization.
	_, _ = s.db.ExecContext(r.Context(), "UPDATE control_sessions SET status = 'ended', ended_at = UTC_TIMESTAMP(), end_reason = 'device_reconnected' WHERE device_id = ? AND status IN ('requested','approved','active')", deviceID)
	s.connectionsMu.Lock()
	previous := s.connections[deviceID]
	s.connections[deviceID] = client
	s.connectionsMu.Unlock()
	if previous != nil {
		previous.closeOnce.Do(func() { close(previous.closed) })
		_ = previous.conn.Close()
	}
	defer func() {
		s.connectionsMu.Lock()
		if s.connections[deviceID] == client { delete(s.connections, deviceID) }
		isCurrent := s.connections[deviceID] == nil
		s.connectionsMu.Unlock()
		client.closeOnce.Do(func() { close(client.closed) })
		_ = conn.Close()
		if isCurrent {
			_, _ = s.db.Exec("UPDATE tv_devices SET status = 'offline' WHERE id = ?", deviceID)
			_, _ = s.db.Exec("UPDATE control_sessions SET status = 'ended', ended_at = UTC_TIMESTAMP(), end_reason = 'device_disconnected' WHERE device_id = ? AND status IN ('requested','approved','active')", deviceID)
		}
	}()
	_, _ = s.db.ExecContext(r.Context(), "UPDATE tv_devices SET status = 'online', last_seen_at = UTC_TIMESTAMP() WHERE id = ?", deviceID)

	conn.SetReadLimit(maxWebRTCSignalBytes + 8*1024)
	_ = conn.SetReadDeadline(time.Now().Add(70 * time.Second))
	conn.SetPongHandler(func(string) error {
		_, _ = s.db.Exec("UPDATE tv_devices SET last_seen_at = UTC_TIMESTAMP() WHERE id = ?", deviceID)
		return conn.SetReadDeadline(time.Now().Add(70 * time.Second))
	})
	readErr := make(chan error, 1)
	go func() {
		for {
			_, payload, err := conn.ReadMessage()
			if err != nil { readErr <- err; return }
			var event struct { Type string `json:"type"`; CommandID string `json:"command_id"`; Status string `json:"status"`; SessionID string `json:"session_id"`; Approved bool `json:"approved"`; SignalType string `json:"signal_type"`; Payload json.RawMessage `json:"payload"` }
			if json.Unmarshal(payload, &event) == nil && event.Type == "session.response" {
				if !s.handleDeviceSessionResponse(deviceID, event.SessionID, event.Approved) {
					client.writeMu.Lock()
					_ = conn.SetWriteDeadline(time.Now().Add(3 * time.Second))
					_ = conn.WriteJSON(map[string]any{"type":"session.ended","session_id":event.SessionID})
					client.writeMu.Unlock()
				}
				continue
			}
			if json.Unmarshal(payload, &event) == nil && event.Type == "webrtc.signal" {
				if !s.storeDeviceWebRTCSignal(deviceID, event.SessionID, event.SignalType, event.Payload) {
					s.logger.Printf("rejected WebRTC signal from device %d for session %s", deviceID, event.SessionID)
				}
				continue
			}
			if json.Unmarshal(payload, &event) == nil && event.Type == "command.ack" {
				s.logger.Printf("device %d acknowledged command %s: %s", deviceID, event.CommandID, event.Status)
				client.pendingMu.Lock()
				ack := client.pending[event.CommandID]
				client.pendingMu.Unlock()
				if ack != nil {
					select { case ack <- event.Status: default: }
				}
			}
		}
	}()
	ticker := time.NewTicker(25 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-r.Context().Done(): return
		case err := <-readErr:
			if !websocket.IsCloseError(err, websocket.CloseNormalClosure, websocket.CloseGoingAway) { s.logger.Printf("websocket read: %v", err) }
			return
		case <-ticker.C:
			client.writeMu.Lock()
			_ = conn.SetWriteDeadline(time.Now().Add(5 * time.Second))
			err := conn.WriteMessage(websocket.PingMessage, nil)
			client.writeMu.Unlock()
			if err != nil { return }
		}
	}
}
