package httpapi

import (
	"net/http/httptest"
	"testing"
	"time"
)

func TestConsumeSimulatorTicketIsSingleUse(t *testing.T) {
	const ticket = "short-lived-browser-ticket"
	s := &Server{
		simulatorTickets: map[string]simulatorTicket{
			tokenHash(ticket): {deviceID: 42, expiresAt: time.Now().UTC().Add(time.Minute)},
		},
	}
	request := httptest.NewRequest("GET", "/api/v1/ws?ticket="+ticket, nil)
	deviceID, ok := s.consumeSimulatorTicket(request)
	if !ok || deviceID != 42 {
		t.Fatalf("first consume = (%d, %v), want (42, true)", deviceID, ok)
	}
	deviceID, ok = s.consumeSimulatorTicket(request)
	if ok || deviceID != 0 {
		t.Fatalf("second consume = (%d, %v), want (0, false)", deviceID, ok)
	}
}

func TestConsumeSimulatorTicketRejectsExpiredTicket(t *testing.T) {
	const ticket = "expired-browser-ticket"
	s := &Server{
		simulatorTickets: map[string]simulatorTicket{
			tokenHash(ticket): {deviceID: 7, expiresAt: time.Now().UTC().Add(-time.Second)},
		},
	}
	request := httptest.NewRequest("GET", "/api/v1/ws?ticket="+ticket, nil)
	if deviceID, ok := s.consumeSimulatorTicket(request); ok || deviceID != 0 {
		t.Fatalf("expired ticket accepted: (%d, %v)", deviceID, ok)
	}
}
