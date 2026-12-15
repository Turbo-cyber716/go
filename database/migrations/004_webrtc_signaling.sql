USE tcl_remote_care;

CREATE TABLE IF NOT EXISTS webrtc_signals (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  session_id CHAR(36) NOT NULL,
  sender ENUM('web','tv') NOT NULL,
  signal_type ENUM('offer','answer','ice-candidate','end') NOT NULL,
  payload JSON NOT NULL,
  created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (id),
  KEY idx_webrtc_signals_session_sender_id (session_id, sender, id),
  KEY idx_webrtc_signals_created_at (created_at),
  CONSTRAINT fk_webrtc_signals_session FOREIGN KEY (session_id) REFERENCES control_sessions(id) ON DELETE CASCADE
) ENGINE=InnoDB;
