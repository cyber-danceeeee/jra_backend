-- Independent availability for central (green) and local (brown) racing.
CREATE TABLE IF NOT EXISTS jra_racing_channels (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  central_enabled TINYINT(1) NOT NULL DEFAULT 1,
  local_enabled TINYINT(1) NOT NULL DEFAULT 0,
  created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  updated_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  deleted_at DATETIME(3) NULL DEFAULT NULL,
  PRIMARY KEY (id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

INSERT IGNORE INTO jra_racing_channels (id, central_enabled, local_enabled) VALUES (1, 1, 0);
