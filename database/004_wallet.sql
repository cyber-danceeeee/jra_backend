-- Per-user local wallet and immutable balance movement log.
CREATE TABLE IF NOT EXISTS jra_wallets (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  user_id BIGINT UNSIGNED NOT NULL,
  balance_yen BIGINT UNSIGNED NOT NULL DEFAULT 0,
  created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  updated_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  deleted_at DATETIME(3) NULL DEFAULT NULL,
  PRIMARY KEY (id),
  UNIQUE KEY uq_jra_wallets_user (user_id),
  CONSTRAINT fk_jra_wallets_user FOREIGN KEY (user_id) REFERENCES jra_users (id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS jra_wallet_transactions (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  user_id BIGINT UNSIGNED NOT NULL,
  wallet_id BIGINT UNSIGNED NOT NULL,
  direction VARCHAR(8) NOT NULL,
  reason VARCHAR(32) NOT NULL,
  amount_yen BIGINT UNSIGNED NOT NULL,
  balance_after_yen BIGINT UNSIGNED NOT NULL,
  reference_key VARCHAR(100) NOT NULL,
  created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  updated_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  deleted_at DATETIME(3) NULL DEFAULT NULL,
  PRIMARY KEY (id),
  UNIQUE KEY uq_jra_wallet_transactions_ref (user_id, reference_key),
  KEY idx_jra_wallet_transactions_user_date (user_id, created_at),
  CONSTRAINT fk_jra_wallet_transactions_user FOREIGN KEY (user_id) REFERENCES jra_users (id),
  CONSTRAINT fk_jra_wallet_transactions_wallet FOREIGN KEY (wallet_id) REFERENCES jra_wallets (id),
  CONSTRAINT chk_jra_wallet_transactions_amount CHECK (amount_yen > 0),
  CONSTRAINT chk_jra_wallet_transactions_direction CHECK (direction IN ('credit','debit'))
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

INSERT IGNORE INTO jra_wallets (user_id, balance_yen)
  SELECT id, 0 FROM jra_users WHERE deleted_at IS NULL;
