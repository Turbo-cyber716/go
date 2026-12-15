package httpapi

import (
	"crypto/hmac"
	"crypto/sha1"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
	"unicode"
)

type iceServer struct {
	URLs           []string `json:"urls"`
	Username       string   `json:"username,omitempty"`
	Credential     string   `json:"credential,omitempty"`
	CredentialType string   `json:"credentialType,omitempty"`
}

func buildICEServers(turnURLs []string, secret string, userID uint64, now time.Time, ttl time.Duration) ([]iceServer, error) {
	servers := []iceServer{{URLs: []string{"stun:stun.l.google.com:19302"}}}
	if len(turnURLs) == 0 {
		return servers, nil
	}
	if len(secret) < 32 {
		return nil, errors.New("turn_not_configured")
	}
	urls := make([]string, 0, len(turnURLs))
	for _, raw := range turnURLs {
		value := strings.TrimSpace(raw)
		if !validTURNURL(value) {
			return nil, errors.New("turn_urls_invalid")
		}
		urls = append(urls, value)
	}
	if len(urls) == 0 {
		return nil, errors.New("turn_urls_invalid")
	}
	username, credential := turnRESTCredentials(secret, userID, now, ttl)
	servers = append(servers, iceServer{URLs: urls, Username: username, Credential: credential, CredentialType: "password"})
	return servers, nil
}

func validTURNURL(raw string) bool {
	parsed, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || (parsed.Scheme != "turn" && parsed.Scheme != "turns") || parsed.Opaque == "" || parsed.User != nil || parsed.Fragment != "" {
		return false
	}
	address := parsed.Opaque
	if index := strings.IndexByte(address, '?'); index >= 0 {
		address = address[:index]
	}
	host, portText, err := net.SplitHostPort(address)
	if err != nil || strings.TrimSpace(host) == "" || strings.ContainsAny(host, "/@?#") {
		return false
	}
	for _, character := range host {
		if unicode.IsSpace(character) || unicode.IsControl(character) {
			return false
		}
	}
	port, err := strconv.Atoi(portText)
	if err != nil || port < 1 || port > 65535 {
		return false
	}
	query := parsed.Query()
	for key, values := range query {
		if key != "transport" || len(values) != 1 || values[0] == "" {
			return false
		}
	}
	transport := query.Get("transport")
	if transport != "" && transport != "udp" && transport != "tcp" {
		return false
	}
	return parsed.Scheme != "turns" || transport == "" || transport == "tcp"
}

func turnRESTCredentials(secret string, userID uint64, now time.Time, ttl time.Duration) (string, string) {
	expiresAt := now.Add(ttl).Unix()
	username := strconv.FormatInt(expiresAt, 10) + ":" + strconv.FormatUint(userID, 10)
	mac := hmac.New(sha1.New, []byte(secret))
	_, _ = mac.Write([]byte(username))
	password := base64.StdEncoding.EncodeToString(mac.Sum(nil))
	return username, password
}

func (s *Server) getICEServers(w http.ResponseWriter, r *http.Request) {
	if s.db == nil {
		writeError(w, http.StatusServiceUnavailable, "database_unavailable")
		return
	}
	var active bool
	var credentialUserID uint64
	if claims, ok := s.authenticate(r); ok {
		credentialUserID = claims.UserID
		err := s.db.QueryRowContext(r.Context(), `SELECT EXISTS(SELECT 1 FROM control_sessions
			WHERE id = ? AND user_id = ? AND status = 'active'
			AND approved_at > DATE_SUB(UTC_TIMESTAMP(), INTERVAL 30 MINUTE))`, r.PathValue("sessionID"), claims.UserID).Scan(&active)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "session_lookup_failed")
			return
		}
	} else if deviceID, ok := s.authenticateDevice(r); ok {
		credentialUserID = deviceID
		err := s.db.QueryRowContext(r.Context(), `SELECT EXISTS(SELECT 1 FROM control_sessions
			WHERE id = ? AND device_id = ? AND status = 'active'
			AND approved_at > DATE_SUB(UTC_TIMESTAMP(), INTERVAL 30 MINUTE))`, r.PathValue("sessionID"), deviceID).Scan(&active)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "session_lookup_failed")
			return
		}
	} else {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	if !active {
		writeError(w, http.StatusForbidden, "active_control_session_required")
		return
	}

	servers, err := buildICEServers(s.turnURLs, s.turnSharedSecret, credentialUserID, time.Now(), s.turnCredentialTTL)
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, err.Error())
		return
	}
	w.Header().Set("Cache-Control", "no-store, private")
	w.Header().Set("Pragma", "no-cache")
	writeJSON(w, http.StatusOK, map[string]any{"ice_servers": servers, "expires_in": int(s.turnCredentialTTL.Seconds())})
}

func verifyTURNRESTCredentials(secret, username, credential string) bool {
	mac := hmac.New(sha1.New, []byte(secret))
	_, _ = mac.Write([]byte(username))
	expected := base64.StdEncoding.EncodeToString(mac.Sum(nil))
	return subtle.ConstantTimeCompare([]byte(expected), []byte(credential)) == 1
}
