package httpapi

import (
	"net/http"
	"time"

	"github.com/gorilla/websocket"
)

func (s *Server) deviceSocket(w http.ResponseWriter, r *http.Request) {
	deviceID, ok := s.authenticateDevice(r)
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	conn, err := s.upgrader.Upgrade(w, r, nil)
	if err != nil {
		s.logger.Printf("websocket upgrade: %v", err)
		return
	}
	defer conn.Close()
	_, _ = s.db.ExecContext(r.Context(), "UPDATE tv_devices SET status = 'online', last_seen_at = UTC_TIMESTAMP() WHERE id = ?", deviceID)
	defer func() {
		_, _ = s.db.Exec("UPDATE tv_devices SET status = 'offline' WHERE id = ?", deviceID)
	}()

	conn.SetReadLimit(8 * 1024)
	_ = conn.SetReadDeadline(time.Now().Add(70 * time.Second))
	conn.SetPongHandler(func(string) error {
		_, _ = s.db.Exec("UPDATE tv_devices SET last_seen_at = UTC_TIMESTAMP() WHERE id = ?", deviceID)
		return conn.SetReadDeadline(time.Now().Add(70 * time.Second))
	})

	readErr := make(chan error, 1)
	go func() {
		for {
			if _, _, err := conn.ReadMessage(); err != nil {
				readErr <- err
				return
			}
		}
	}()

	ticker := time.NewTicker(25 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-r.Context().Done():
			return
		case err := <-readErr:
			if !websocket.IsCloseError(err, websocket.CloseNormalClosure, websocket.CloseGoingAway) {
				s.logger.Printf("websocket read: %v", err)
			}
			return
		case <-ticker.C:
			_ = conn.SetWriteDeadline(time.Now().Add(5 * time.Second))
			if err := conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}
