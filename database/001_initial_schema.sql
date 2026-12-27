-- MySQL 8.4 / InnoDB. Select the target database before running this migration.
-- Application connections must use UTC; the UI renders times in Asia/Tokyo.
-- This is the initial schema for the five in-scope menus. It creates no real
-- betting, payment, or account-change integration.

SET NAMES utf8mb4;
SET time_zone = '+00:00';

CREATE TABLE jra_users (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  external_ref VARCHAR(128) NULL,
  display_name VARCHAR(160) NOT NULL,
  created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  updated_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  deleted_at DATETIME(3) NULL DEFAULT NULL,
  active_marker TINYINT GENERATED ALWAYS AS (IF(deleted_at IS NULL, 1, NULL)) STORED,
  PRIMARY KEY (id),
  UNIQUE KEY uq_jra_users_external_active (external_ref, active_marker),
  KEY idx_jra_users_deleted (deleted_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE jra_race_days (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  race_date DATE NOT NULL,
  status VARCHAR(24) NOT NULL,
  created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  updated_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  deleted_at DATETIME(3) NULL DEFAULT NULL,
  active_marker TINYINT GENERATED ALWAYS AS (IF(deleted_at IS NULL, 1, NULL)) STORED,
  PRIMARY KEY (id),
  UNIQUE KEY uq_jra_race_days_date_active (race_date, active_marker)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE jra_venues (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  code VARCHAR(16) NOT NULL,
  name VARCHAR(80) NOT NULL,
  region VARCHAR(40) NULL,
  created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  updated_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  deleted_at DATETIME(3) NULL DEFAULT NULL,
  active_marker TINYINT GENERATED ALWAYS AS (IF(deleted_at IS NULL, 1, NULL)) STORED,
  PRIMARY KEY (id),
  UNIQUE KEY uq_jra_venues_code_active (code, active_marker)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE jra_meetings (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  race_day_id BIGINT UNSIGNED NOT NULL,
  venue_id BIGINT UNSIGNED NOT NULL,
  meeting_number SMALLINT UNSIGNED NOT NULL,
  day_number SMALLINT UNSIGNED NOT NULL,
  created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  updated_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  deleted_at DATETIME(3) NULL DEFAULT NULL,
  active_marker TINYINT GENERATED ALWAYS AS (IF(deleted_at IS NULL, 1, NULL)) STORED,
  PRIMARY KEY (id),
  UNIQUE KEY uq_jra_meetings_business_active
    (race_day_id, venue_id, meeting_number, day_number, active_marker),
  KEY idx_jra_meetings_venue (venue_id),
  CONSTRAINT fk_jra_meetings_day FOREIGN KEY (race_day_id) REFERENCES jra_race_days (id),
  CONSTRAINT fk_jra_meetings_venue FOREIGN KEY (venue_id) REFERENCES jra_venues (id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE jra_races (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  meeting_id BIGINT UNSIGNED NOT NULL,
  race_number TINYINT UNSIGNED NOT NULL,
  name VARCHAR(160) NOT NULL,
  grade VARCHAR(24) NULL,
  sales_close_at DATETIME(3) NULL,
  post_time DATETIME(3) NULL,
  status VARCHAR(24) NOT NULL,
  version INT UNSIGNED NOT NULL DEFAULT 1,
  created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  updated_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  deleted_at DATETIME(3) NULL DEFAULT NULL,
  active_marker TINYINT GENERATED ALWAYS AS (IF(deleted_at IS NULL, 1, NULL)) STORED,
  PRIMARY KEY (id),
  UNIQUE KEY uq_jra_races_number_active (meeting_id, race_number, active_marker),
  KEY idx_jra_races_close (sales_close_at),
  CONSTRAINT fk_jra_races_meeting FOREIGN KEY (meeting_id) REFERENCES jra_meetings (id),
  CONSTRAINT chk_jra_races_number CHECK (race_number BETWEEN 1 AND 12)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE jra_race_bet_types (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  race_id BIGINT UNSIGNED NOT NULL,
  bet_type_code CHAR(1) NOT NULL,
  sale_status VARCHAR(24) NOT NULL,
  min_unit_yen INT UNSIGNED NOT NULL DEFAULT 100,
  close_at DATETIME(3) NULL,
  created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  updated_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  deleted_at DATETIME(3) NULL DEFAULT NULL,
  active_marker TINYINT GENERATED ALWAYS AS (IF(deleted_at IS NULL, 1, NULL)) STORED,
  PRIMARY KEY (id),
  UNIQUE KEY uq_jra_race_bet_types_active (race_id, bet_type_code, active_marker),
  CONSTRAINT fk_jra_race_bet_types_race FOREIGN KEY (race_id) REFERENCES jra_races (id),
  CONSTRAINT chk_jra_race_bet_types_unit CHECK (min_unit_yen > 0)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE jra_runners (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  race_id BIGINT UNSIGNED NOT NULL,
  horse_number TINYINT UNSIGNED NOT NULL,
  frame_number TINYINT UNSIGNED NOT NULL,
  horse_name VARCHAR(160) NOT NULL,
  status VARCHAR(24) NOT NULL,
  created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  updated_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  deleted_at DATETIME(3) NULL DEFAULT NULL,
  active_marker TINYINT GENERATED ALWAYS AS (IF(deleted_at IS NULL, 1, NULL)) STORED,
  PRIMARY KEY (id),
  UNIQUE KEY uq_jra_runners_number_active (race_id, horse_number, active_marker),
  KEY idx_jra_runners_frame (race_id, frame_number),
  CONSTRAINT fk_jra_runners_race FOREIGN KEY (race_id) REFERENCES jra_races (id),
  CONSTRAINT chk_jra_runners_horse CHECK (horse_number BETWEEN 1 AND 18),
  CONSTRAINT chk_jra_runners_frame CHECK (frame_number BETWEEN 1 AND 8)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE jra_odds_snapshots (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  race_id BIGINT UNSIGNED NOT NULL,
  observed_at DATETIME(3) NOT NULL,
  source_kind VARCHAR(24) NOT NULL,
  source_ref VARCHAR(128) NOT NULL,
  status VARCHAR(24) NOT NULL,
  created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  updated_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  deleted_at DATETIME(3) NULL DEFAULT NULL,
  PRIMARY KEY (id),
  UNIQUE KEY uq_jra_odds_snapshots_source (race_id, source_kind, source_ref),
  KEY idx_jra_odds_snapshots_latest (race_id, status, observed_at DESC),
  CONSTRAINT fk_jra_odds_snapshots_race FOREIGN KEY (race_id) REFERENCES jra_races (id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE jra_odds_quotes (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  snapshot_id BIGINT UNSIGNED NOT NULL,
  bet_type_code CHAR(1) NOT NULL,
  combination_key VARCHAR(128) NOT NULL,
  selection JSON NOT NULL,
  `rank` SMALLINT UNSIGNED NULL,
  odds_low DECIMAL(12,3) NULL,
  odds_high DECIMAL(12,3) NULL,
  status VARCHAR(24) NOT NULL,
  created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  updated_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  deleted_at DATETIME(3) NULL DEFAULT NULL,
  PRIMARY KEY (id),
  UNIQUE KEY uq_jra_odds_quotes_combination
    (snapshot_id, bet_type_code, combination_key),
  KEY idx_jra_odds_quotes_popular (snapshot_id, bet_type_code, `rank`),
  CONSTRAINT fk_jra_odds_quotes_snapshot
    FOREIGN KEY (snapshot_id) REFERENCES jra_odds_snapshots (id),
  CONSTRAINT chk_jra_odds_quotes_low CHECK (odds_low IS NULL OR odds_low >= 0),
  CONSTRAINT chk_jra_odds_quotes_high CHECK (odds_high IS NULL OR odds_high >= 0)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE jra_win5_rounds (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  round_code VARCHAR(32) NOT NULL,
  sales_date DATE NOT NULL,
  close_at DATETIME(3) NOT NULL,
  status VARCHAR(24) NOT NULL,
  version INT UNSIGNED NOT NULL DEFAULT 1,
  created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  updated_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  deleted_at DATETIME(3) NULL DEFAULT NULL,
  PRIMARY KEY (id),
  UNIQUE KEY uq_jra_win5_rounds_code (round_code),
  KEY idx_jra_win5_rounds_date (sales_date, status)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE jra_win5_legs (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  round_id BIGINT UNSIGNED NOT NULL,
  leg_number TINYINT UNSIGNED NOT NULL,
  race_id BIGINT UNSIGNED NOT NULL,
  created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  updated_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  deleted_at DATETIME(3) NULL DEFAULT NULL,
  active_marker TINYINT GENERATED ALWAYS AS (IF(deleted_at IS NULL, 1, NULL)) STORED,
  PRIMARY KEY (id),
  UNIQUE KEY uq_jra_win5_legs_order_active (round_id, leg_number, active_marker),
  UNIQUE KEY uq_jra_win5_legs_race_active (round_id, race_id, active_marker),
  KEY idx_jra_win5_legs_race (race_id),
  CONSTRAINT fk_jra_win5_legs_round FOREIGN KEY (round_id) REFERENCES jra_win5_rounds (id),
  CONSTRAINT fk_jra_win5_legs_race FOREIGN KEY (race_id) REFERENCES jra_races (id),
  CONSTRAINT chk_jra_win5_legs_number CHECK (leg_number BETWEEN 1 AND 5)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE jra_bet_orders (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  user_id BIGINT UNSIGNED NOT NULL,
  client_request_id VARCHAR(80) NOT NULL,
  kind VARCHAR(24) NOT NULL,
  status VARCHAR(24) NOT NULL,
  source_system VARCHAR(24) NOT NULL DEFAULT 'local',
  quoted_at DATETIME(3) NULL,
  submitted_at DATETIME(3) NULL,
  receipt_number VARCHAR(64) NULL,
  total_yen BIGINT UNSIGNED NOT NULL DEFAULT 0,
  created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  updated_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  deleted_at DATETIME(3) NULL DEFAULT NULL,
  PRIMARY KEY (id),
  UNIQUE KEY uq_jra_bet_orders_request (user_id, client_request_id),
  KEY idx_jra_bet_orders_receipt (source_system, receipt_number, submitted_at),
  KEY idx_jra_bet_orders_inquiry (user_id, submitted_at DESC),
  CONSTRAINT fk_jra_bet_orders_user FOREIGN KEY (user_id) REFERENCES jra_users (id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE jra_bet_order_lines (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  order_id BIGINT UNSIGNED NOT NULL,
  line_number SMALLINT UNSIGNED NOT NULL,
  race_id BIGINT UNSIGNED NULL,
  win5_round_id BIGINT UNSIGNED NULL,
  bet_type_code CHAR(1) NULL,
  method_code VARCHAR(16) NULL,
  selection JSON NOT NULL,
  combination_key VARCHAR(128) NOT NULL,
  stake_yen BIGINT UNSIGNED NOT NULL,
  status VARCHAR(24) NOT NULL,
  created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  updated_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  deleted_at DATETIME(3) NULL DEFAULT NULL,
  PRIMARY KEY (id),
  UNIQUE KEY uq_jra_bet_order_lines_number (order_id, line_number),
  KEY idx_jra_bet_order_lines_race (race_id),
  KEY idx_jra_bet_order_lines_win5 (win5_round_id),
  CONSTRAINT fk_jra_bet_order_lines_order FOREIGN KEY (order_id) REFERENCES jra_bet_orders (id),
  CONSTRAINT fk_jra_bet_order_lines_race FOREIGN KEY (race_id) REFERENCES jra_races (id),
  CONSTRAINT fk_jra_bet_order_lines_win5
    FOREIGN KEY (win5_round_id) REFERENCES jra_win5_rounds (id),
  CONSTRAINT chk_jra_bet_order_lines_target
    CHECK ((race_id IS NULL AND win5_round_id IS NOT NULL)
        OR (race_id IS NOT NULL AND win5_round_id IS NULL)),
  CONSTRAINT chk_jra_bet_order_lines_stake CHECK (stake_yen > 0)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE jra_bet_settlements (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  order_line_id BIGINT UNSIGNED NOT NULL,
  result_status VARCHAR(24) NOT NULL,
  payout_yen BIGINT UNSIGNED NOT NULL DEFAULT 0,
  settled_at DATETIME(3) NULL,
  source_ref VARCHAR(128) NULL,
  created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  updated_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  deleted_at DATETIME(3) NULL DEFAULT NULL,
  PRIMARY KEY (id),
  UNIQUE KEY uq_jra_bet_settlements_line (order_line_id),
  CONSTRAINT fk_jra_bet_settlements_line
    FOREIGN KEY (order_line_id) REFERENCES jra_bet_order_lines (id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE jra_information_links (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  section_key VARCHAR(80) NOT NULL,
  link_key VARCHAR(80) NOT NULL,
  label VARCHAR(160) NOT NULL,
  target_url VARCHAR(2048) NOT NULL,
  opens_new_tab BOOLEAN NOT NULL DEFAULT FALSE,
  sort_order INT UNSIGNED NOT NULL DEFAULT 0,
  active_from DATETIME(3) NULL,
  active_to DATETIME(3) NULL,
  created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  updated_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  deleted_at DATETIME(3) NULL DEFAULT NULL,
  active_marker TINYINT GENERATED ALWAYS AS (IF(deleted_at IS NULL, 1, NULL)) STORED,
  PRIMARY KEY (id),
  UNIQUE KEY uq_jra_information_links_active (section_key, link_key, active_marker),
  KEY idx_jra_information_links_display (section_key, sort_order),
  CONSTRAINT chk_jra_information_links_dates
    CHECK (active_from IS NULL OR active_to IS NULL OR active_from <= active_to)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
