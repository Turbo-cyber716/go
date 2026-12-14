USE tcl_remote_care;

CREATE TABLE IF NOT EXISTS device_pairing_codes (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  device_id BIGINT UNSIGNED NOT NULL,
  code_hash CHAR(64) NOT NULL,
  expires_at DATETIME NOT NULL,
  consumed_at DATETIME NULL,
  created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (id),
  UNIQUE KEY uk_pairing_code_hash (code_hash),
  KEY idx_pairing_device_expiry (device_id, expires_at),
  CONSTRAINT fk_pairing_device FOREIGN KEY (device_id) REFERENCES tv_devices(id) ON DELETE CASCADE
) ENGINE=InnoDB;

CREATE TABLE IF NOT EXISTS device_credentials (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  device_id BIGINT UNSIGNED NOT NULL,
  token_hash CHAR(64) NOT NULL,
  revoked_at DATETIME NULL,
  created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
  last_used_at DATETIME NULL,
  PRIMARY KEY (id),
  UNIQUE KEY uk_device_token_hash (token_hash),
  KEY idx_device_credentials_device (device_id),
  CONSTRAINT fk_device_credentials_device FOREIGN KEY (device_id) REFERENCES tv_devices(id) ON DELETE CASCADE
) ENGINE=InnoDB;
