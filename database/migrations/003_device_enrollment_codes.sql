USE tcl_remote_care;

CREATE TABLE IF NOT EXISTS device_enrollment_codes (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  code_hash CHAR(64) NOT NULL,
  expires_at DATETIME NOT NULL,
  consumed_at DATETIME NULL,
  created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (id),
  UNIQUE KEY uk_device_enrollment_code_hash (code_hash),
  KEY idx_device_enrollment_expiry (expires_at, consumed_at)
) ENGINE=InnoDB;
