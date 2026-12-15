package httpapi

import (
	"database/sql"
	"log"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

type deviceConnection struct {
	conn *websocket.Conn
	writeMu sync.Mutex
	pendingMu sync.Mutex
	pending map[string]chan string
	closed chan struct{}
	closeOnce sync.Once
}

type simulatorTicket struct { deviceID uint64; expiresAt time.Time }

type Options struct {
	TURNURLs []string
	TURNSharedSecret string
	TURNCredentialTTL time.Duration
}

type Server struct {
	db *sql.DB
	adminAPIKey string
	jwtSecret []byte
	allowedOrigins map[string]struct{}
	logger *log.Logger
	upgrader websocket.Upgrader
	connectionsMu sync.RWMutex
	connections map[uint64]*deviceConnection
	simulatorTicketsMu sync.Mutex
	simulatorTickets map[string]simulatorTicket
	turnURLs []string
	turnSharedSecret string
	turnCredentialTTL time.Duration
}

func New(db *sql.DB, adminAPIKey, jwtSecret string, origins []string, logger *log.Logger, options ...Options) http.Handler {
	allowed := make(map[string]struct{}, len(origins))
	for _, origin := range origins {
		if value := strings.TrimSpace(origin); value != "" { allowed[value] = struct{}{} }
	}
	s := &Server{db: db, adminAPIKey: adminAPIKey, jwtSecret: []byte(jwtSecret), allowedOrigins: allowed, logger: logger, connections: make(map[uint64]*deviceConnection), simulatorTickets: make(map[string]simulatorTicket), turnCredentialTTL: 10 * time.Minute}
	if len(options) > 0 {
		for _, url := range options[0].TURNURLs { if value := strings.TrimSpace(url); value != "" { s.turnURLs = append(s.turnURLs, value) } }
		s.turnSharedSecret = options[0].TURNSharedSecret
		if options[0].TURNCredentialTTL >= time.Minute && options[0].TURNCredentialTTL <= time.Hour { s.turnCredentialTTL = options[0].TURNCredentialTTL }
	}
	s.upgrader = websocket.Upgrader{
		ReadBufferSize: 1024, WriteBufferSize: 1024,
		CheckOrigin: func(r *http.Request) bool {
			origin := r.Header.Get("Origin")
			if origin == "" { return true }
			_, ok := s.allowedOrigins[origin]
			return ok
		},
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v1/health", s.health)
	mux.HandleFunc("POST /api/v1/auth/register", s.register)
	mux.HandleFunc("POST /api/v1/auth/login", s.login)
	mux.HandleFunc("GET /api/v1/auth/me", s.me)
	mux.HandleFunc("POST /api/v1/admin/device-enrollment-codes", s.createDeviceEnrollmentCode)
	mux.HandleFunc("POST /api/v1/tv/register", s.registerTV)
	mux.HandleFunc("POST /api/v1/tv/pairing-code", s.createPairingCode)
	mux.HandleFunc("POST /api/v1/tv/simulator-ticket", s.createSimulatorTicket)
	mux.HandleFunc("POST /api/v1/devices/pair", s.pairDevice)
	mux.HandleFunc("GET /api/v1/devices", s.listDevices)
	mux.HandleFunc("DELETE /api/v1/devices/{id}", s.unpairDevice)
	mux.HandleFunc("POST /api/v1/devices/{id}/sessions", s.requestControlSession)
	mux.HandleFunc("GET /api/v1/devices/{id}/session", s.getControlSession)
	mux.HandleFunc("POST /api/v1/sessions/{sessionID}/end", s.endControlSession)
	mux.HandleFunc("POST /api/v1/sessions/{sessionID}/signals", s.postWebRTCSignal)
	mux.HandleFunc("GET /api/v1/sessions/{sessionID}/signals", s.getWebRTCSignals)
	mux.HandleFunc("GET /api/v1/sessions/{sessionID}/ice-servers", s.getICEServers)
	mux.HandleFunc("POST /api/v1/devices/{id}/commands", s.sendDeviceCommand)
	mux.HandleFunc("GET /api/v1/ws", s.deviceSocket)
	return s.withCORS(s.logRequests(mux))
}

func (s *Server) withCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		if origin != "" {
			if _, ok := s.allowedOrigins[origin]; !ok { http.Error(w, "origin not allowed", http.StatusForbidden); return }
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Set("Vary", "Origin")
			w.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type")
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, DELETE, OPTIONS")
		}
		if r.Method == http.MethodOptions { w.WriteHeader(http.StatusNoContent); return }
		next.ServeHTTP(w, r)
	})
}

func (s *Server) logRequests(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)
		s.logger.Printf("%s %s %s", r.Method, r.URL.Path, time.Since(start))
	})
}
