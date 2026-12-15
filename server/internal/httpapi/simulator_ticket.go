package httpapi

import (
	"crypto/rand"
	"encoding/base64"
	"net/http"
	"time"
)

func (s *Server) createSimulatorTicket(w http.ResponseWriter, r *http.Request) {
	if s.db == nil {
		writeError(w, http.StatusServiceUnavailable, "database_unavailable")
		return
	}
	deviceID, ok := s.authenticateDevice(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		writeError(w, http.StatusInternalServerError, "ticket_generation_failed")
		return
	}
	ticket := base64.RawURLEncoding.EncodeToString(raw)
	now := time.Now().UTC()
	s.simulatorTicketsMu.Lock()
	for key, value := range s.simulatorTickets {
		if !value.expiresAt.After(now) {
			delete(s.simulatorTickets, key)
		}
	}
	s.simulatorTickets[tokenHash(ticket)] = simulatorTicket{deviceID: deviceID, expiresAt: now.Add(time.Minute)}
	s.simulatorTicketsMu.Unlock()
	writeJSON(w, http.StatusCreated, map[string]any{"websocket_ticket": ticket, "expires_in": 60})
}

func (s *Server) consumeSimulatorTicket(r *http.Request) (uint64, bool) {
	ticket := r.URL.Query().Get("ticket")
	if ticket == "" {
		return 0, false
	}
	key := tokenHash(ticket)
	now := time.Now().UTC()
	s.simulatorTicketsMu.Lock()
	defer s.simulatorTicketsMu.Unlock()
	value, exists := s.simulatorTickets[key]
	if exists {
		delete(s.simulatorTickets, key)
	}
	if !exists || !value.expiresAt.After(now) {
		return 0, false
	}
	return value.deviceID, true
}
