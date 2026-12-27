-- Local application login only. This does not authenticate against JRA.
CREATE TABLE IF NOT EXISTS jra_login_credentials (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  user_id BIGINT UNSIGNED NOT NULL,
  member_number CHAR(8) NOT NULL,
  pin_hash VARCHAR(255) NOT NULL,
  pars_hash VARCHAR(255) NOT NULL,
  created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  updated_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  deleted_at DATETIME(3) NULL DEFAULT NULL,
  active_marker TINYINT GENERATED ALWAYS AS (IF(deleted_at IS NULL, 1, NULL)) STORED,
  PRIMARY KEY (id),
  UNIQUE KEY uq_jra_login_credentials_member (member_number, active_marker),
  UNIQUE KEY uq_jra_login_credentials_user (user_id, active_marker),
  CONSTRAINT fk_jra_login_credentials_user FOREIGN KEY (user_id) REFERENCES jra_users (id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS jra_sessions (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  user_id BIGINT UNSIGNED NOT NULL,
  token_hash CHAR(64) NOT NULL,
  expires_at DATETIME(3) NOT NULL,
  created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  updated_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  deleted_at DATETIME(3) NULL DEFAULT NULL,
  PRIMARY KEY (id),
  UNIQUE KEY uq_jra_sessions_token (token_hash),
  KEY idx_jra_sessions_user_expiry (user_id, expires_at),
  CONSTRAINT fk_jra_sessions_user FOREIGN KEY (user_id) REFERENCES jra_users (id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
