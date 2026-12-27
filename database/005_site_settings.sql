-- Site-wide maintenance switch. A future admin control can update this row.
CREATE TABLE IF NOT EXISTS jra_site_settings (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  maintenance_enabled TINYINT(1) NOT NULL DEFAULT 0,
  created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  updated_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  deleted_at DATETIME(3) NULL DEFAULT NULL,
  PRIMARY KEY (id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

INSERT IGNORE INTO jra_site_settings (id, maintenance_enabled) VALUES (1, 0);
