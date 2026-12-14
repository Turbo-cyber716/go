CREATE DATABASE IF NOT EXISTS tcl_remote_care CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci;
USE tcl_remote_care;

CREATE TABLE IF NOT EXISTS users (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  email VARCHAR(190) NOT NULL,
  password_hash VARCHAR(255) NOT NULL,
  status ENUM('active','disabled') NOT NULL DEFAULT 'active',
  created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (id),
  UNIQUE KEY uk_users_email (email)
) ENGINE=InnoDB;

CREATE TABLE IF NOT EXISTS tv_devices (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  device_uuid CHAR(36) NOT NULL,
  device_name VARCHAR(120) NOT NULL,
  manufacturer VARCHAR(120) NULL,
  model VARCHAR(120) NULL,
  android_version VARCHAR(40) NULL,
  app_version VARCHAR(40) NULL,
  status ENUM('pending','online','offline','disabled') NOT NULL DEFAULT 'pending',
  last_seen_at DATETIME NULL,
  created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (id),
  UNIQUE KEY uk_tv_devices_uuid (device_uuid),
  KEY idx_tv_devices_status_seen (status,last_seen_at)
) ENGINE=InnoDB;

CREATE TABLE IF NOT EXISTS user_tv_devices (
  user_id BIGINT UNSIGNED NOT NULL,
  device_id BIGINT UNSIGNED NOT NULL,
  role ENUM('owner','operator') NOT NULL DEFAULT 'owner',
  created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (user_id,device_id),
  CONSTRAINT fk_user_tv_devices_user FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE,
  CONSTRAINT fk_user_tv_devices_device FOREIGN KEY (device_id) REFERENCES tv_devices(id) ON DELETE CASCADE
) ENGINE=InnoDB;

CREATE TABLE IF NOT EXISTS control_sessions (
  id CHAR(36) NOT NULL,
  user_id BIGINT UNSIGNED NOT NULL,
  device_id BIGINT UNSIGNED NOT NULL,
  status ENUM('requested','approved','active','ended','rejected','expired') NOT NULL DEFAULT 'requested',
  requested_at DATETIME NOT NULL,
  approved_at DATETIME NULL,
  ended_at DATETIME NULL,
  end_reason VARCHAR(120) NULL,
  PRIMARY KEY (id),
  KEY idx_sessions_device_status (device_id,status),
  CONSTRAINT fk_sessions_user FOREIGN KEY (user_id) REFERENCES users(id),
  CONSTRAINT fk_sessions_device FOREIGN KEY (device_id) REFERENCES tv_devices(id)
) ENGINE=InnoDB;
