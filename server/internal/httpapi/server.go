package httpapi

import (
	"database/sql"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/gorilla/websocket"
)

type Server struct {
	db *sql.DB
	deviceToken string
	allowedOrigins map[string]struct{}
	logger *log.Logger
	upgrader websocket.Upgrader
}

func New(db *sql.DB, token string, origins []string, logger *log.Logger) http.Handler {
	allowed := make(map[string]struct{}, len(origins))
	for _, origin := range origins {
		if value := strings.TrimSpace(origin); value != "" { allowed[value] = struct{}{} }
	}
	s := &Server{db: db, deviceToken: token, allowedOrigins: allowed, logger: logger}
	s.upgrader = websocket.Upgrader{
		ReadBufferSize: 1024,
		WriteBufferSize: 1024,
		CheckOrigin: func(r *http.Request) bool {
			origin := r.Header.Get("Origin")
			if origin == "" { return true }
			_, ok := s.allowedOrigins[origin]
			return ok
		},
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v1/health", s.health)
	mux.HandleFunc("GET /api/v1/ws", s.deviceSocket)
	return s.logRequests(mux)
}

func (s *Server) logRequests(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)
		s.logger.Printf("%s %s %s", r.Method, r.URL.Path, time.Since(start))
	})
}
