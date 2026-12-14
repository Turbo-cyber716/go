package httpapi

import (
	"database/sql"
	"net/http"
	"strconv"
	"time"
)

func (s *Server) unpairDevice(w http.ResponseWriter, r *http.Request) {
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
	tx, err := s.db.BeginTx(r.Context(), &sql.TxOptions{Isolation: sql.LevelReadCommitted})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "device_unpair_failed")
		return
	}
	defer tx.Rollback()
	var owned bool
	if err = tx.QueryRowContext(r.Context(), "SELECT EXISTS(SELECT 1 FROM user_tv_devices WHERE user_id = ? AND device_id = ?)", claims.UserID, deviceID).Scan(&owned); err != nil {
		writeError(w, http.StatusInternalServerError, "device_access_check_failed")
		return
	}
	if !owned {
		writeError(w, http.StatusNotFound, "device_not_found")
		return
	}
	if _, err = tx.ExecContext(r.Context(), "DELETE FROM user_tv_devices WHERE user_id = ? AND device_id = ?", claims.UserID, deviceID); err != nil {
		writeError(w, http.StatusInternalServerError, "device_unpair_failed")
		return
	}
	var remaining int
	if err = tx.QueryRowContext(r.Context(), "SELECT COUNT(*) FROM user_tv_devices WHERE device_id = ?", deviceID).Scan(&remaining); err != nil {
		writeError(w, http.StatusInternalServerError, "device_unpair_failed")
		return
	}
	if remaining == 0 {
		if _, err = tx.ExecContext(r.Context(), "UPDATE control_sessions SET status = 'ended', ended_at = UTC_TIMESTAMP(), end_reason = 'device_unpaired' WHERE device_id = ? AND status IN ('requested','approved','active')", deviceID); err != nil {
			writeError(w, http.StatusInternalServerError, "session_end_failed")
			return
		}
		if _, err = tx.ExecContext(r.Context(), "UPDATE device_credentials SET revoked_at = UTC_TIMESTAMP() WHERE device_id = ? AND revoked_at IS NULL", deviceID); err != nil {
			writeError(w, http.StatusInternalServerError, "device_credential_revoke_failed")
			return
		}
		if _, err = tx.ExecContext(r.Context(), "UPDATE tv_devices SET status = 'disabled' WHERE id = ?", deviceID); err != nil {
			writeError(w, http.StatusInternalServerError, "device_disable_failed")
			return
		}
	}
	if err = tx.Commit(); err != nil {
		writeError(w, http.StatusInternalServerError, "device_unpair_failed")
		return
	}
	if remaining == 0 {
		s.connectionsMu.Lock()
		connection := s.connections[deviceID]
		delete(s.connections, deviceID)
		s.connectionsMu.Unlock()
		if connection != nil {
			connection.writeMu.Lock()
			_ = connection.conn.WriteControl(8, []byte("device credential revoked"), time.Now().Add(time.Second))
			_ = connection.conn.Close()
			connection.writeMu.Unlock()
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"unpaired": true, "credential_revoked": remaining == 0})
}
