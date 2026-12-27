-- Source-shaped CGI request drafts. These rows are not accepted bets.
CREATE TABLE IF NOT EXISTS jra_bet_stage_requests (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  user_id BIGINT UNSIGNED NOT NULL,
  stage VARCHAR(12) NOT NULL,
  business_fields JSON NOT NULL,
  created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  updated_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  deleted_at DATETIME(3) NULL DEFAULT NULL,
  PRIMARY KEY (id),
  KEY idx_jra_bet_stage_requests_user_date (user_id, created_at),
  CONSTRAINT fk_jra_bet_stage_requests_user FOREIGN KEY (user_id) REFERENCES jra_users (id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
