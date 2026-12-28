-- Apply once after 001-006. No default administrator or password is created.
CREATE TABLE IF NOT EXISTS jra_admin_users (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  username VARCHAR(80) NOT NULL,
  display_name VARCHAR(160) NOT NULL,
  password_hash VARCHAR(255) NOT NULL,
  created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  updated_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  deleted_at DATETIME(3) NULL DEFAULT NULL,
  PRIMARY KEY (id),
  UNIQUE KEY uq_jra_admin_users_username (username)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS jra_admin_sessions (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  admin_id BIGINT UNSIGNED NOT NULL,
  token_hash CHAR(64) NOT NULL,
  expires_at DATETIME(3) NOT NULL,
  created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  updated_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  deleted_at DATETIME(3) NULL DEFAULT NULL,
  PRIMARY KEY (id),
  UNIQUE KEY uq_jra_admin_sessions_token (token_hash),
  KEY idx_jra_admin_sessions_admin (admin_id, expires_at),
  CONSTRAINT fk_jra_admin_sessions_admin FOREIGN KEY (admin_id) REFERENCES jra_admin_users (id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS jra_deposit_requests (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  user_id BIGINT UNSIGNED NOT NULL,
  client_request_id VARCHAR(80) NOT NULL,
  amount_yen BIGINT UNSIGNED NOT NULL,
  channel VARCHAR(40) NOT NULL,
  payment_ref VARCHAR(128) NULL,
  status VARCHAR(16) NOT NULL DEFAULT 'pending',
  reviewed_by BIGINT UNSIGNED NULL,
  reviewed_at DATETIME(3) NULL,
  created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  updated_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  deleted_at DATETIME(3) NULL DEFAULT NULL,
  PRIMARY KEY (id),
  UNIQUE KEY uq_jra_deposit_request_client (user_id, client_request_id),
  UNIQUE KEY uq_jra_deposit_payment (channel, payment_ref),
  KEY idx_jra_deposit_requests_status (status, created_at),
  KEY idx_jra_deposit_requests_user (user_id, created_at),
  CONSTRAINT fk_jra_deposit_requests_user FOREIGN KEY (user_id) REFERENCES jra_users (id),
  CONSTRAINT fk_jra_deposit_requests_admin FOREIGN KEY (reviewed_by) REFERENCES jra_admin_users (id),
  CONSTRAINT chk_jra_deposit_requests_amount CHECK (amount_yen > 0)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS jra_race_results (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  race_id BIGINT UNSIGNED NOT NULL,
  status VARCHAR(16) NOT NULL DEFAULT 'draft',
  source_ref VARCHAR(512) NOT NULL,
  payout_rules JSON NOT NULL,
  entered_by BIGINT UNSIGNED NOT NULL,
  confirmed_by BIGINT UNSIGNED NULL,
  confirmed_at DATETIME(3) NULL,
  created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  updated_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  deleted_at DATETIME(3) NULL DEFAULT NULL,
  PRIMARY KEY (id),
  UNIQUE KEY uq_jra_race_results_race (race_id),
  CONSTRAINT fk_jra_race_results_race FOREIGN KEY (race_id) REFERENCES jra_races (id),
  CONSTRAINT fk_jra_race_results_entered FOREIGN KEY (entered_by) REFERENCES jra_admin_users (id),
  CONSTRAINT fk_jra_race_results_confirmed FOREIGN KEY (confirmed_by) REFERENCES jra_admin_users (id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS jra_admin_audit (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  admin_id BIGINT UNSIGNED NOT NULL,
  action VARCHAR(64) NOT NULL,
  target_type VARCHAR(40) NOT NULL,
  target_id BIGINT UNSIGNED NOT NULL,
  detail JSON NULL,
  created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  updated_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  deleted_at DATETIME(3) NULL DEFAULT NULL,
  PRIMARY KEY (id),
  KEY idx_jra_admin_audit_time (created_at),
  CONSTRAINT fk_jra_admin_audit_admin FOREIGN KEY (admin_id) REFERENCES jra_admin_users (id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
