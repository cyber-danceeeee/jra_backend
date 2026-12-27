/*
 Navicat Premium Data Transfer

 Source Server         : localhost
 Source Server Type    : MySQL
 Source Server Version : 80024
 Source Host           : localhost:3306
 Source Schema         : jra

 Target Server Type    : MySQL
 Target Server Version : 80024
 File Encoding         : 65001

 Date: 27/12/2026 23:48:00
*/

SET NAMES utf8mb4;
SET FOREIGN_KEY_CHECKS = 0;

-- ----------------------------
-- Table structure for jra_bet_order_lines
-- ----------------------------
DROP TABLE IF EXISTS `jra_bet_order_lines`;
CREATE TABLE `jra_bet_order_lines` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `order_id` bigint unsigned NOT NULL,
  `line_number` smallint unsigned NOT NULL,
  `race_id` bigint unsigned DEFAULT NULL,
  `win5_round_id` bigint unsigned DEFAULT NULL,
  `bet_type_code` char(1) DEFAULT NULL,
  `method_code` varchar(16) DEFAULT NULL,
  `selection` json NOT NULL,
  `combination_key` varchar(128) NOT NULL,
  `stake_yen` bigint unsigned NOT NULL,
  `status` varchar(24) NOT NULL,
  `created_at` datetime(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  `updated_at` datetime(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  `deleted_at` datetime(3) DEFAULT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uq_jra_bet_order_lines_number` (`order_id`,`line_number`),
  KEY `idx_jra_bet_order_lines_race` (`race_id`),
  KEY `idx_jra_bet_order_lines_win5` (`win5_round_id`),
  CONSTRAINT `fk_jra_bet_order_lines_order` FOREIGN KEY (`order_id`) REFERENCES `jra_bet_orders` (`id`),
  CONSTRAINT `fk_jra_bet_order_lines_race` FOREIGN KEY (`race_id`) REFERENCES `jra_races` (`id`),
  CONSTRAINT `fk_jra_bet_order_lines_win5` FOREIGN KEY (`win5_round_id`) REFERENCES `jra_win5_rounds` (`id`),
  CONSTRAINT `chk_jra_bet_order_lines_stake` CHECK ((`stake_yen` > 0)),
  CONSTRAINT `chk_jra_bet_order_lines_target` CHECK ((((`race_id` is null) and (`win5_round_id` is not null)) or ((`race_id` is not null) and (`win5_round_id` is null))))
) ENGINE=InnoDB AUTO_INCREMENT=2 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

-- ----------------------------
-- Records of jra_bet_order_lines
-- ----------------------------
BEGIN;
COMMIT;

-- ----------------------------
-- Table structure for jra_bet_orders
-- ----------------------------
DROP TABLE IF EXISTS `jra_bet_orders`;
CREATE TABLE `jra_bet_orders` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `user_id` bigint unsigned NOT NULL,
  `client_request_id` varchar(80) NOT NULL,
  `kind` varchar(24) NOT NULL,
  `status` varchar(24) NOT NULL,
  `source_system` varchar(24) NOT NULL DEFAULT 'local',
  `quoted_at` datetime(3) DEFAULT NULL,
  `submitted_at` datetime(3) DEFAULT NULL,
  `receipt_number` varchar(64) DEFAULT NULL,
  `total_yen` bigint unsigned NOT NULL DEFAULT '0',
  `created_at` datetime(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  `updated_at` datetime(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  `deleted_at` datetime(3) DEFAULT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uq_jra_bet_orders_request` (`user_id`,`client_request_id`),
  KEY `idx_jra_bet_orders_receipt` (`source_system`,`receipt_number`,`submitted_at`),
  KEY `idx_jra_bet_orders_inquiry` (`user_id`,`submitted_at` DESC),
  CONSTRAINT `fk_jra_bet_orders_user` FOREIGN KEY (`user_id`) REFERENCES `jra_users` (`id`)
) ENGINE=InnoDB AUTO_INCREMENT=2 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

-- ----------------------------
-- Records of jra_bet_orders
-- ----------------------------
BEGIN;
COMMIT;

-- ----------------------------
-- Table structure for jra_bet_settlements
-- ----------------------------
DROP TABLE IF EXISTS `jra_bet_settlements`;
CREATE TABLE `jra_bet_settlements` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `order_line_id` bigint unsigned NOT NULL,
  `result_status` varchar(24) NOT NULL,
  `payout_yen` bigint unsigned NOT NULL DEFAULT '0',
  `settled_at` datetime(3) DEFAULT NULL,
  `source_ref` varchar(128) DEFAULT NULL,
  `created_at` datetime(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  `updated_at` datetime(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  `deleted_at` datetime(3) DEFAULT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uq_jra_bet_settlements_line` (`order_line_id`),
  CONSTRAINT `fk_jra_bet_settlements_line` FOREIGN KEY (`order_line_id`) REFERENCES `jra_bet_order_lines` (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

-- ----------------------------
-- Records of jra_bet_settlements
-- ----------------------------
BEGIN;
COMMIT;

-- ----------------------------
-- Table structure for jra_bet_stage_requests
-- ----------------------------
DROP TABLE IF EXISTS `jra_bet_stage_requests`;
CREATE TABLE `jra_bet_stage_requests` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `user_id` bigint unsigned NOT NULL,
  `stage` varchar(12) NOT NULL,
  `business_fields` json NOT NULL,
  `created_at` datetime(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  `updated_at` datetime(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  `deleted_at` datetime(3) DEFAULT NULL,
  PRIMARY KEY (`id`),
  KEY `idx_jra_bet_stage_requests_user_date` (`user_id`,`created_at`),
  CONSTRAINT `fk_jra_bet_stage_requests_user` FOREIGN KEY (`user_id`) REFERENCES `jra_users` (`id`)
) ENGINE=InnoDB AUTO_INCREMENT=2 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

-- ----------------------------
-- Records of jra_bet_stage_requests
-- ----------------------------
BEGIN;
INSERT INTO `jra_bet_stage_requests` (`id`, `user_id`, `stage`, `business_fields`, `created_at`, `updated_at`, `deleted_at`) VALUES (1, 3, '741', '{\"001\": \"10006B102800000000000000001\"}', '2026-12-27 23:35:51.962', '2026-12-27 23:35:51.962', NULL);
COMMIT;

-- ----------------------------
-- Table structure for jra_information_links
-- ----------------------------
DROP TABLE IF EXISTS `jra_information_links`;
CREATE TABLE `jra_information_links` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `section_key` varchar(80) NOT NULL,
  `link_key` varchar(80) NOT NULL,
  `label` varchar(160) NOT NULL,
  `target_url` varchar(2048) NOT NULL,
  `opens_new_tab` tinyint(1) NOT NULL DEFAULT '0',
  `sort_order` int unsigned NOT NULL DEFAULT '0',
  `active_from` datetime(3) DEFAULT NULL,
  `active_to` datetime(3) DEFAULT NULL,
  `created_at` datetime(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  `updated_at` datetime(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  `deleted_at` datetime(3) DEFAULT NULL,
  `active_marker` tinyint GENERATED ALWAYS AS (if((`deleted_at` is null),1,NULL)) STORED,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uq_jra_information_links_active` (`section_key`,`link_key`,`active_marker`),
  KEY `idx_jra_information_links_display` (`section_key`,`sort_order`),
  CONSTRAINT `chk_jra_information_links_dates` CHECK (((`active_from` is null) or (`active_to` is null) or (`active_from` <= `active_to`)))
) ENGINE=InnoDB AUTO_INCREMENT=5 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

-- ----------------------------
-- Records of jra_information_links
-- ----------------------------
BEGIN;
INSERT INTO `jra_information_links` (`id`, `section_key`, `link_key`, `label`, `target_url`, `opens_new_tab`, `sort_order`, `active_from`, `active_to`, `created_at`, `updated_at`, `deleted_at`) VALUES (1, 'global_nav', 'news', 'ニュース', 'https://www.jra.go.jp/news/', 0, 1, NULL, NULL, '2026-12-27 19:22:23.462', '2026-12-27 19:22:23.462', NULL);
INSERT INTO `jra_information_links` (`id`, `section_key`, `link_key`, `label`, `target_url`, `opens_new_tab`, `sort_order`, `active_from`, `active_to`, `created_at`, `updated_at`, `deleted_at`) VALUES (2, 'global_nav', 'company', '企業情報', 'https://www.jra.go.jp/company/', 0, 2, NULL, NULL, '2026-12-27 19:22:23.464', '2026-12-27 19:22:23.464', NULL);
INSERT INTO `jra_information_links` (`id`, `section_key`, `link_key`, `label`, `target_url`, `opens_new_tab`, `sort_order`, `active_from`, `active_to`, `created_at`, `updated_at`, `deleted_at`) VALUES (3, 'global_nav', 'social', '社会貢献活動', 'https://www.jra.go.jp/company/social/', 0, 3, NULL, NULL, '2026-12-27 19:22:23.464', '2026-12-27 19:22:23.464', NULL);
INSERT INTO `jra_information_links` (`id`, `section_key`, `link_key`, `label`, `target_url`, `opens_new_tab`, `sort_order`, `active_from`, `active_to`, `created_at`, `updated_at`, `deleted_at`) VALUES (4, 'global_nav', 'races', 'レース情報', 'https://sp.jra.jp/', 0, 4, NULL, NULL, '2026-12-27 19:22:23.464', '2026-12-27 19:22:23.464', NULL);
COMMIT;

-- ----------------------------
-- Table structure for jra_login_credentials
-- ----------------------------
DROP TABLE IF EXISTS `jra_login_credentials`;
CREATE TABLE `jra_login_credentials` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `user_id` bigint unsigned NOT NULL,
  `member_number` char(8) NOT NULL,
  `pin_hash` varchar(255) NOT NULL,
  `pars_hash` varchar(255) NOT NULL,
  `created_at` datetime(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  `updated_at` datetime(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  `deleted_at` datetime(3) DEFAULT NULL,
  `active_marker` tinyint GENERATED ALWAYS AS (if((`deleted_at` is null),1,NULL)) STORED,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uq_jra_login_credentials_member` (`member_number`,`active_marker`),
  UNIQUE KEY `uq_jra_login_credentials_user` (`user_id`,`active_marker`),
  CONSTRAINT `fk_jra_login_credentials_user` FOREIGN KEY (`user_id`) REFERENCES `jra_users` (`id`)
) ENGINE=InnoDB AUTO_INCREMENT=2 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

-- ----------------------------
-- Records of jra_login_credentials
-- ----------------------------
BEGIN;
INSERT INTO `jra_login_credentials` (`id`, `user_id`, `member_number`, `pin_hash`, `pars_hash`, `created_at`, `updated_at`, `deleted_at`) VALUES (1, 3, '04922412', '$2a$10$DrROUeovll8DG7uzOrgaS.AmGXIo9da1DklvUoJpfFChbiWzwfLdq', '$2a$10$QU1akHwwlnoi/.IPgeBbreNNk049W/cC36KtIX7dZuOVSCRDL8jkG', '2026-12-27 19:33:22.225', '2026-12-27 19:33:22.225', NULL);
COMMIT;

-- ----------------------------
-- Table structure for jra_meetings
-- ----------------------------
DROP TABLE IF EXISTS `jra_meetings`;
CREATE TABLE `jra_meetings` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `race_day_id` bigint unsigned NOT NULL,
  `venue_id` bigint unsigned NOT NULL,
  `meeting_number` smallint unsigned NOT NULL,
  `day_number` smallint unsigned NOT NULL,
  `created_at` datetime(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  `updated_at` datetime(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  `deleted_at` datetime(3) DEFAULT NULL,
  `active_marker` tinyint GENERATED ALWAYS AS (if((`deleted_at` is null),1,NULL)) STORED,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uq_jra_meetings_business_active` (`race_day_id`,`venue_id`,`meeting_number`,`day_number`,`active_marker`),
  KEY `idx_jra_meetings_venue` (`venue_id`),
  CONSTRAINT `fk_jra_meetings_day` FOREIGN KEY (`race_day_id`) REFERENCES `jra_race_days` (`id`),
  CONSTRAINT `fk_jra_meetings_venue` FOREIGN KEY (`venue_id`) REFERENCES `jra_venues` (`id`)
) ENGINE=InnoDB AUTO_INCREMENT=3 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

-- ----------------------------
-- Records of jra_meetings
-- ----------------------------
BEGIN;
INSERT INTO `jra_meetings` (`id`, `race_day_id`, `venue_id`, `meeting_number`, `day_number`, `created_at`, `updated_at`, `deleted_at`) VALUES (1, 1, 1, 1, 1, '2026-12-27 19:17:29.392', '2026-12-27 19:17:29.392', NULL);
COMMIT;

-- ----------------------------
-- Table structure for jra_odds_quotes
-- ----------------------------
DROP TABLE IF EXISTS `jra_odds_quotes`;
CREATE TABLE `jra_odds_quotes` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `snapshot_id` bigint unsigned NOT NULL,
  `bet_type_code` char(1) NOT NULL,
  `combination_key` varchar(128) NOT NULL,
  `selection` json NOT NULL,
  `rank` smallint unsigned DEFAULT NULL,
  `odds_low` decimal(12,3) DEFAULT NULL,
  `odds_high` decimal(12,3) DEFAULT NULL,
  `status` varchar(24) NOT NULL,
  `created_at` datetime(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  `updated_at` datetime(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  `deleted_at` datetime(3) DEFAULT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uq_jra_odds_quotes_combination` (`snapshot_id`,`bet_type_code`,`combination_key`),
  KEY `idx_jra_odds_quotes_popular` (`snapshot_id`,`bet_type_code`,`rank`),
  CONSTRAINT `fk_jra_odds_quotes_snapshot` FOREIGN KEY (`snapshot_id`) REFERENCES `jra_odds_snapshots` (`id`),
  CONSTRAINT `chk_jra_odds_quotes_high` CHECK (((`odds_high` is null) or (`odds_high` >= 0))),
  CONSTRAINT `chk_jra_odds_quotes_low` CHECK (((`odds_low` is null) or (`odds_low` >= 0)))
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

-- ----------------------------
-- Records of jra_odds_quotes
-- ----------------------------
BEGIN;
COMMIT;

-- ----------------------------
-- Table structure for jra_odds_snapshots
-- ----------------------------
DROP TABLE IF EXISTS `jra_odds_snapshots`;
CREATE TABLE `jra_odds_snapshots` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `race_id` bigint unsigned NOT NULL,
  `observed_at` datetime(3) NOT NULL,
  `source_kind` varchar(24) NOT NULL,
  `source_ref` varchar(128) NOT NULL,
  `status` varchar(24) NOT NULL,
  `created_at` datetime(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  `updated_at` datetime(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  `deleted_at` datetime(3) DEFAULT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uq_jra_odds_snapshots_source` (`race_id`,`source_kind`,`source_ref`),
  KEY `idx_jra_odds_snapshots_latest` (`race_id`,`status`,`observed_at` DESC),
  CONSTRAINT `fk_jra_odds_snapshots_race` FOREIGN KEY (`race_id`) REFERENCES `jra_races` (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

-- ----------------------------
-- Records of jra_odds_snapshots
-- ----------------------------
BEGIN;
COMMIT;

-- ----------------------------
-- Table structure for jra_race_bet_types
-- ----------------------------
DROP TABLE IF EXISTS `jra_race_bet_types`;
CREATE TABLE `jra_race_bet_types` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `race_id` bigint unsigned NOT NULL,
  `bet_type_code` char(1) NOT NULL,
  `sale_status` varchar(24) NOT NULL,
  `min_unit_yen` int unsigned NOT NULL DEFAULT '100',
  `close_at` datetime(3) DEFAULT NULL,
  `created_at` datetime(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  `updated_at` datetime(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  `deleted_at` datetime(3) DEFAULT NULL,
  `active_marker` tinyint GENERATED ALWAYS AS (if((`deleted_at` is null),1,NULL)) STORED,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uq_jra_race_bet_types_active` (`race_id`,`bet_type_code`,`active_marker`),
  CONSTRAINT `fk_jra_race_bet_types_race` FOREIGN KEY (`race_id`) REFERENCES `jra_races` (`id`),
  CONSTRAINT `chk_jra_race_bet_types_unit` CHECK ((`min_unit_yen` > 0))
) ENGINE=InnoDB AUTO_INCREMENT=17 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

-- ----------------------------
-- Records of jra_race_bet_types
-- ----------------------------
BEGIN;
INSERT INTO `jra_race_bet_types` (`id`, `race_id`, `bet_type_code`, `sale_status`, `min_unit_yen`, `close_at`, `created_at`, `updated_at`, `deleted_at`) VALUES (1, 1, '1', 'demo', 100, NULL, '2026-12-27 19:17:29.400', '2026-12-27 19:17:29.400', NULL);
INSERT INTO `jra_race_bet_types` (`id`, `race_id`, `bet_type_code`, `sale_status`, `min_unit_yen`, `close_at`, `created_at`, `updated_at`, `deleted_at`) VALUES (2, 1, '2', 'demo', 100, NULL, '2026-12-27 19:17:29.400', '2026-12-27 19:17:29.400', NULL);
INSERT INTO `jra_race_bet_types` (`id`, `race_id`, `bet_type_code`, `sale_status`, `min_unit_yen`, `close_at`, `created_at`, `updated_at`, `deleted_at`) VALUES (3, 1, '3', 'demo', 100, NULL, '2026-12-27 19:17:29.401', '2026-12-27 19:17:29.401', NULL);
INSERT INTO `jra_race_bet_types` (`id`, `race_id`, `bet_type_code`, `sale_status`, `min_unit_yen`, `close_at`, `created_at`, `updated_at`, `deleted_at`) VALUES (4, 1, '4', 'demo', 100, NULL, '2026-12-27 19:17:29.401', '2026-12-27 19:17:29.401', NULL);
INSERT INTO `jra_race_bet_types` (`id`, `race_id`, `bet_type_code`, `sale_status`, `min_unit_yen`, `close_at`, `created_at`, `updated_at`, `deleted_at`) VALUES (5, 1, '5', 'demo', 100, NULL, '2026-12-27 19:17:29.401', '2026-12-27 19:17:29.401', NULL);
INSERT INTO `jra_race_bet_types` (`id`, `race_id`, `bet_type_code`, `sale_status`, `min_unit_yen`, `close_at`, `created_at`, `updated_at`, `deleted_at`) VALUES (6, 1, '6', 'demo', 100, NULL, '2026-12-27 19:17:29.401', '2026-12-27 19:17:29.401', NULL);
INSERT INTO `jra_race_bet_types` (`id`, `race_id`, `bet_type_code`, `sale_status`, `min_unit_yen`, `close_at`, `created_at`, `updated_at`, `deleted_at`) VALUES (7, 1, '7', 'demo', 100, NULL, '2026-12-27 19:17:29.401', '2026-12-27 19:17:29.401', NULL);
INSERT INTO `jra_race_bet_types` (`id`, `race_id`, `bet_type_code`, `sale_status`, `min_unit_yen`, `close_at`, `created_at`, `updated_at`, `deleted_at`) VALUES (8, 1, '8', 'demo', 100, NULL, '2026-12-27 19:17:29.402', '2026-12-27 19:17:29.402', NULL);
COMMIT;

-- ----------------------------
-- Table structure for jra_race_days
-- ----------------------------
DROP TABLE IF EXISTS `jra_race_days`;
CREATE TABLE `jra_race_days` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `race_date` date NOT NULL,
  `status` varchar(24) NOT NULL,
  `created_at` datetime(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  `updated_at` datetime(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  `deleted_at` datetime(3) DEFAULT NULL,
  `active_marker` tinyint GENERATED ALWAYS AS (if((`deleted_at` is null),1,NULL)) STORED,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uq_jra_race_days_date_active` (`race_date`,`active_marker`)
) ENGINE=InnoDB AUTO_INCREMENT=3 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

-- ----------------------------
-- Records of jra_race_days
-- ----------------------------
BEGIN;
INSERT INTO `jra_race_days` (`id`, `race_date`, `status`, `created_at`, `updated_at`, `deleted_at`) VALUES (1, '2025-12-28', 'demo', '2026-12-27 19:17:29.377', '2026-12-27 19:17:29.377', NULL);
COMMIT;

-- ----------------------------
-- Table structure for jra_races
-- ----------------------------
DROP TABLE IF EXISTS `jra_races`;
CREATE TABLE `jra_races` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `meeting_id` bigint unsigned NOT NULL,
  `race_number` tinyint unsigned NOT NULL,
  `name` varchar(160) NOT NULL,
  `grade` varchar(24) DEFAULT NULL,
  `sales_close_at` datetime(3) DEFAULT NULL,
  `post_time` datetime(3) DEFAULT NULL,
  `status` varchar(24) NOT NULL,
  `version` int unsigned NOT NULL DEFAULT '1',
  `created_at` datetime(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  `updated_at` datetime(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  `deleted_at` datetime(3) DEFAULT NULL,
  `active_marker` tinyint GENERATED ALWAYS AS (if((`deleted_at` is null),1,NULL)) STORED,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uq_jra_races_number_active` (`meeting_id`,`race_number`,`active_marker`),
  KEY `idx_jra_races_close` (`sales_close_at`),
  CONSTRAINT `fk_jra_races_meeting` FOREIGN KEY (`meeting_id`) REFERENCES `jra_meetings` (`id`),
  CONSTRAINT `chk_jra_races_number` CHECK ((`race_number` between 1 and 12))
) ENGINE=InnoDB AUTO_INCREMENT=3 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

-- ----------------------------
-- Records of jra_races
-- ----------------------------
BEGIN;
INSERT INTO `jra_races` (`id`, `meeting_id`, `race_number`, `name`, `grade`, `sales_close_at`, `post_time`, `status`, `version`, `created_at`, `updated_at`, `deleted_at`) VALUES (1, 1, 11, '有馬記念(GI)', 'GI', NULL, NULL, 'demo', 1, '2026-12-27 19:17:29.393', '2026-12-27 19:17:29.393', NULL);
COMMIT;

-- ----------------------------
-- Table structure for jra_runners
-- ----------------------------
DROP TABLE IF EXISTS `jra_runners`;
CREATE TABLE `jra_runners` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `race_id` bigint unsigned NOT NULL,
  `horse_number` tinyint unsigned NOT NULL,
  `frame_number` tinyint unsigned NOT NULL,
  `horse_name` varchar(160) NOT NULL,
  `status` varchar(24) NOT NULL,
  `created_at` datetime(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  `updated_at` datetime(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  `deleted_at` datetime(3) DEFAULT NULL,
  `active_marker` tinyint GENERATED ALWAYS AS (if((`deleted_at` is null),1,NULL)) STORED,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uq_jra_runners_number_active` (`race_id`,`horse_number`,`active_marker`),
  KEY `idx_jra_runners_frame` (`race_id`,`frame_number`),
  CONSTRAINT `fk_jra_runners_race` FOREIGN KEY (`race_id`) REFERENCES `jra_races` (`id`),
  CONSTRAINT `chk_jra_runners_frame` CHECK ((`frame_number` between 1 and 8)),
  CONSTRAINT `chk_jra_runners_horse` CHECK ((`horse_number` between 1 and 18))
) ENGINE=InnoDB AUTO_INCREMENT=33 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

-- ----------------------------
-- Records of jra_runners
-- ----------------------------
BEGIN;
INSERT INTO `jra_runners` (`id`, `race_id`, `horse_number`, `frame_number`, `horse_name`, `status`, `created_at`, `updated_at`, `deleted_at`) VALUES (1, 1, 1, 1, 'クロワデュノール', 'demo', '2026-12-27 19:17:29.394', '2026-12-27 19:17:29.394', NULL);
INSERT INTO `jra_runners` (`id`, `race_id`, `horse_number`, `frame_number`, `horse_name`, `status`, `created_at`, `updated_at`, `deleted_at`) VALUES (2, 1, 2, 1, 'ダノンデサイル', 'demo', '2026-12-27 19:17:29.395', '2026-12-27 19:17:29.395', NULL);
INSERT INTO `jra_runners` (`id`, `race_id`, `horse_number`, `frame_number`, `horse_name`, `status`, `created_at`, `updated_at`, `deleted_at`) VALUES (3, 1, 3, 2, 'エコロディノス', 'demo', '2026-12-27 19:17:29.395', '2026-12-27 19:17:29.395', NULL);
INSERT INTO `jra_runners` (`id`, `race_id`, `horse_number`, `frame_number`, `horse_name`, `status`, `created_at`, `updated_at`, `deleted_at`) VALUES (4, 1, 4, 2, 'アドマイヤテラ', 'demo', '2026-12-27 19:17:29.396', '2026-12-27 19:17:29.396', NULL);
INSERT INTO `jra_runners` (`id`, `race_id`, `horse_number`, `frame_number`, `horse_name`, `status`, `created_at`, `updated_at`, `deleted_at`) VALUES (5, 1, 5, 3, 'ファミリータイム', 'demo', '2026-12-27 19:17:29.396', '2026-12-27 19:17:29.396', NULL);
INSERT INTO `jra_runners` (`id`, `race_id`, `horse_number`, `frame_number`, `horse_name`, `status`, `created_at`, `updated_at`, `deleted_at`) VALUES (6, 1, 6, 3, 'ヴェルテンベルク', 'demo', '2026-12-27 19:17:29.397', '2026-12-27 19:17:29.397', NULL);
INSERT INTO `jra_runners` (`id`, `race_id`, `horse_number`, `frame_number`, `horse_name`, `status`, `created_at`, `updated_at`, `deleted_at`) VALUES (7, 1, 7, 4, 'コスモキュランダ', 'demo', '2026-12-27 19:17:29.397', '2026-12-27 19:17:29.397', NULL);
INSERT INTO `jra_runners` (`id`, `race_id`, `horse_number`, `frame_number`, `horse_name`, `status`, `created_at`, `updated_at`, `deleted_at`) VALUES (8, 1, 8, 4, 'メイショウタバル', 'demo', '2026-12-27 19:17:29.397', '2026-12-27 19:17:29.397', NULL);
INSERT INTO `jra_runners` (`id`, `race_id`, `horse_number`, `frame_number`, `horse_name`, `status`, `created_at`, `updated_at`, `deleted_at`) VALUES (9, 1, 9, 5, 'スティンガーグラス', 'demo', '2026-12-27 19:17:29.398', '2026-12-27 19:17:29.398', NULL);
INSERT INTO `jra_runners` (`id`, `race_id`, `horse_number`, `frame_number`, `horse_name`, `status`, `created_at`, `updated_at`, `deleted_at`) VALUES (10, 1, 10, 5, 'マスカレードボール', 'demo', '2026-12-27 19:17:29.398', '2026-12-27 19:17:29.398', NULL);
INSERT INTO `jra_runners` (`id`, `race_id`, `horse_number`, `frame_number`, `horse_name`, `status`, `created_at`, `updated_at`, `deleted_at`) VALUES (11, 1, 11, 6, 'レガレイラ', 'demo', '2026-12-27 19:17:29.398', '2026-12-27 19:17:29.398', NULL);
INSERT INTO `jra_runners` (`id`, `race_id`, `horse_number`, `frame_number`, `horse_name`, `status`, `created_at`, `updated_at`, `deleted_at`) VALUES (12, 1, 12, 6, 'ヘデントール', 'demo', '2026-12-27 19:17:29.398', '2026-12-27 19:17:29.398', NULL);
INSERT INTO `jra_runners` (`id`, `race_id`, `horse_number`, `frame_number`, `horse_name`, `status`, `created_at`, `updated_at`, `deleted_at`) VALUES (13, 1, 13, 7, 'ロブチェン', 'demo', '2026-12-27 19:17:29.399', '2026-12-27 19:17:29.399', NULL);
INSERT INTO `jra_runners` (`id`, `race_id`, `horse_number`, `frame_number`, `horse_name`, `status`, `created_at`, `updated_at`, `deleted_at`) VALUES (14, 1, 14, 7, 'ジュウリョクピエロ', 'demo', '2026-12-27 19:17:29.399', '2026-12-27 19:17:29.399', NULL);
INSERT INTO `jra_runners` (`id`, `race_id`, `horse_number`, `frame_number`, `horse_name`, `status`, `created_at`, `updated_at`, `deleted_at`) VALUES (15, 1, 15, 8, 'バステール', 'demo', '2026-12-27 19:17:29.399', '2026-12-27 19:17:29.399', NULL);
INSERT INTO `jra_runners` (`id`, `race_id`, `horse_number`, `frame_number`, `horse_name`, `status`, `created_at`, `updated_at`, `deleted_at`) VALUES (16, 1, 16, 8, 'ゴリアット', 'demo', '2026-12-27 19:17:29.400', '2026-12-27 19:17:29.400', NULL);
COMMIT;

-- ----------------------------
-- Table structure for jra_sessions
-- ----------------------------
DROP TABLE IF EXISTS `jra_sessions`;
CREATE TABLE `jra_sessions` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `user_id` bigint unsigned NOT NULL,
  `token_hash` char(64) NOT NULL,
  `expires_at` datetime(3) NOT NULL,
  `created_at` datetime(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  `updated_at` datetime(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  `deleted_at` datetime(3) DEFAULT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uq_jra_sessions_token` (`token_hash`),
  KEY `idx_jra_sessions_user_expiry` (`user_id`,`expires_at`),
  CONSTRAINT `fk_jra_sessions_user` FOREIGN KEY (`user_id`) REFERENCES `jra_users` (`id`)
) ENGINE=InnoDB AUTO_INCREMENT=11 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

-- ----------------------------
-- Records of jra_sessions
-- ----------------------------
BEGIN;
INSERT INTO `jra_sessions` (`id`, `user_id`, `token_hash`, `expires_at`, `created_at`, `updated_at`, `deleted_at`) VALUES (1, 3, '5749d4e5aa8bf841de47858fd8ca1ff25412004b81055711232a67c9a5d40704', '2026-12-27 23:36:15.169', '2026-12-27 19:36:15.176', '2026-12-27 19:36:15.176', NULL);
INSERT INTO `jra_sessions` (`id`, `user_id`, `token_hash`, `expires_at`, `created_at`, `updated_at`, `deleted_at`) VALUES (2, 3, '60d970f59c1d60acdd7ad4d914e76c0faac4861e04be9368f0aeb24651c1c554', '2026-12-27 23:36:23.710', '2026-12-27 19:36:23.710', '2026-12-27 19:36:23.718', '2026-12-27 11:36:23.718');
INSERT INTO `jra_sessions` (`id`, `user_id`, `token_hash`, `expires_at`, `created_at`, `updated_at`, `deleted_at`) VALUES (3, 3, 'e66a2f41d64df5e2f95acb2b3be7d73c5392fd7dd7669201259a642d15b0327c', '2026-12-27 23:36:33.763', '2026-12-27 19:36:33.763', '2026-12-27 19:36:33.772', '2026-12-27 11:36:33.772');
INSERT INTO `jra_sessions` (`id`, `user_id`, `token_hash`, `expires_at`, `created_at`, `updated_at`, `deleted_at`) VALUES (4, 3, 'd87b23f32de8c1b3b44d486560f671c619680321051f083badd05f9b7b0284fe', '2026-12-27 23:38:12.361', '2026-12-27 19:38:12.362', '2026-12-27 19:38:12.362', NULL);
INSERT INTO `jra_sessions` (`id`, `user_id`, `token_hash`, `expires_at`, `created_at`, `updated_at`, `deleted_at`) VALUES (5, 3, 'f403c226d4561b7871121b607c770ac632e9b97e0875dcdfa61ddd2c68a5c1f8', '2026-12-27 23:51:37.167', '2026-12-27 19:51:37.167', '2026-12-27 19:51:37.167', NULL);
INSERT INTO `jra_sessions` (`id`, `user_id`, `token_hash`, `expires_at`, `created_at`, `updated_at`, `deleted_at`) VALUES (6, 3, '92088d82ded185ba7ec513dca7733c2458b642ac52eab4ee8338fb4665107c6b', '2026-12-28 02:59:19.798', '2026-12-27 22:59:19.800', '2026-12-27 22:59:19.800', NULL);
INSERT INTO `jra_sessions` (`id`, `user_id`, `token_hash`, `expires_at`, `created_at`, `updated_at`, `deleted_at`) VALUES (7, 3, '31d985e0fa25a93f3de2323a9d5e61698911a19e770126c603196f76998ea54b', '2026-12-28 03:00:00.446', '2026-12-27 23:00:00.446', '2026-12-27 23:00:00.446', NULL);
INSERT INTO `jra_sessions` (`id`, `user_id`, `token_hash`, `expires_at`, `created_at`, `updated_at`, `deleted_at`) VALUES (8, 3, 'ca98e8113fd4fc751ed8405d0a6821cdbbc777943afba03fb5787f9679b393ba', '2026-12-28 03:19:36.605', '2026-12-27 23:19:36.605', '2026-12-27 23:19:36.605', NULL);
INSERT INTO `jra_sessions` (`id`, `user_id`, `token_hash`, `expires_at`, `created_at`, `updated_at`, `deleted_at`) VALUES (9, 3, '44c29fcb01fa662d402bb827ce870f552533886044d625e116c2cd38d51344dd', '2026-12-28 03:21:09.200', '2026-12-27 23:21:09.200', '2026-12-27 23:21:09.200', NULL);
INSERT INTO `jra_sessions` (`id`, `user_id`, `token_hash`, `expires_at`, `created_at`, `updated_at`, `deleted_at`) VALUES (10, 3, '1877edab200f2849e82623a4427e4c732b1f10a9b65b77833e08148fc521a712', '2026-12-28 03:35:51.926', '2026-12-27 23:35:51.926', '2026-12-27 23:35:51.926', NULL);
COMMIT;

-- ----------------------------
-- Table structure for jra_site_settings
-- ----------------------------
DROP TABLE IF EXISTS `jra_site_settings`;
CREATE TABLE `jra_site_settings` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `maintenance_enabled` tinyint(1) NOT NULL DEFAULT '0',
  `created_at` datetime(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  `updated_at` datetime(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  `deleted_at` datetime(3) DEFAULT NULL,
  PRIMARY KEY (`id`)
) ENGINE=InnoDB AUTO_INCREMENT=2 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

-- ----------------------------
-- Records of jra_site_settings
-- ----------------------------
BEGIN;
INSERT INTO `jra_site_settings` (`id`, `maintenance_enabled`, `created_at`, `updated_at`, `deleted_at`) VALUES (1, 0, '2026-12-27 23:21:56.246', '2026-12-27 23:22:58.513', NULL);
COMMIT;

-- ----------------------------
-- Table structure for jra_users
-- ----------------------------
DROP TABLE IF EXISTS `jra_users`;
CREATE TABLE `jra_users` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `external_ref` varchar(128) DEFAULT NULL,
  `display_name` varchar(160) NOT NULL,
  `created_at` datetime(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  `updated_at` datetime(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  `deleted_at` datetime(3) DEFAULT NULL,
  `active_marker` tinyint GENERATED ALWAYS AS (if((`deleted_at` is null),1,NULL)) STORED,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uq_jra_users_external_active` (`external_ref`,`active_marker`),
  KEY `idx_jra_users_deleted` (`deleted_at`)
) ENGINE=InnoDB AUTO_INCREMENT=4 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

-- ----------------------------
-- Records of jra_users
-- ----------------------------
BEGIN;
INSERT INTO `jra_users` (`id`, `external_ref`, `display_name`, `created_at`, `updated_at`, `deleted_at`) VALUES (3, 'local:04922412', 'Local demo', '2026-12-27 19:33:22.223', '2026-12-27 19:33:22.223', NULL);
COMMIT;

-- ----------------------------
-- Table structure for jra_venues
-- ----------------------------
DROP TABLE IF EXISTS `jra_venues`;
CREATE TABLE `jra_venues` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `code` varchar(16) NOT NULL,
  `name` varchar(80) NOT NULL,
  `region` varchar(40) DEFAULT NULL,
  `created_at` datetime(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  `updated_at` datetime(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  `deleted_at` datetime(3) DEFAULT NULL,
  `active_marker` tinyint GENERATED ALWAYS AS (if((`deleted_at` is null),1,NULL)) STORED,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uq_jra_venues_code_active` (`code`,`active_marker`)
) ENGINE=InnoDB AUTO_INCREMENT=3 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

-- ----------------------------
-- Records of jra_venues
-- ----------------------------
BEGIN;
INSERT INTO `jra_venues` (`id`, `code`, `name`, `region`, `created_at`, `updated_at`, `deleted_at`) VALUES (1, 'NAK', '中山', NULL, '2026-12-27 19:17:29.390', '2026-12-27 19:17:29.390', NULL);
COMMIT;

-- ----------------------------
-- Table structure for jra_wallet_transactions
-- ----------------------------
DROP TABLE IF EXISTS `jra_wallet_transactions`;
CREATE TABLE `jra_wallet_transactions` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `user_id` bigint unsigned NOT NULL,
  `wallet_id` bigint unsigned NOT NULL,
  `direction` varchar(8) NOT NULL,
  `reason` varchar(32) NOT NULL,
  `amount_yen` bigint unsigned NOT NULL,
  `balance_after_yen` bigint unsigned NOT NULL,
  `reference_key` varchar(100) NOT NULL,
  `created_at` datetime(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  `updated_at` datetime(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  `deleted_at` datetime(3) DEFAULT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uq_jra_wallet_transactions_ref` (`user_id`,`reference_key`),
  KEY `idx_jra_wallet_transactions_user_date` (`user_id`,`created_at`),
  KEY `fk_jra_wallet_transactions_wallet` (`wallet_id`),
  CONSTRAINT `fk_jra_wallet_transactions_user` FOREIGN KEY (`user_id`) REFERENCES `jra_users` (`id`),
  CONSTRAINT `fk_jra_wallet_transactions_wallet` FOREIGN KEY (`wallet_id`) REFERENCES `jra_wallets` (`id`),
  CONSTRAINT `chk_jra_wallet_transactions_amount` CHECK ((`amount_yen` > 0)),
  CONSTRAINT `chk_jra_wallet_transactions_direction` CHECK ((`direction` in (_utf8mb3'credit',_utf8mb3'debit')))
) ENGINE=InnoDB AUTO_INCREMENT=3 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

-- ----------------------------
-- Records of jra_wallet_transactions
-- ----------------------------
BEGIN;
INSERT INTO `jra_wallet_transactions` (`id`, `user_id`, `wallet_id`, `direction`, `reason`, `amount_yen`, `balance_after_yen`, `reference_key`, `created_at`, `updated_at`, `deleted_at`) VALUES (1, 3, 1, 'credit', 'manual_adjustment', 200, 200, 'manual:6b90f0b974460833a31cd823a1fcc5c8', '2026-12-27 19:45:40.511', '2026-12-27 19:45:40.511', NULL);
INSERT INTO `jra_wallet_transactions` (`id`, `user_id`, `wallet_id`, `direction`, `reason`, `amount_yen`, `balance_after_yen`, `reference_key`, `created_at`, `updated_at`, `deleted_at`) VALUES (2, 3, 1, 'debit', 'manual_adjustment', 200, 0, 'manual:31e71f1102dbcecca8fca50957416f85', '2026-12-27 19:45:40.999', '2026-12-27 19:45:40.999', NULL);
COMMIT;

-- ----------------------------
-- Table structure for jra_wallets
-- ----------------------------
DROP TABLE IF EXISTS `jra_wallets`;
CREATE TABLE `jra_wallets` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `user_id` bigint unsigned NOT NULL,
  `balance_yen` bigint unsigned NOT NULL DEFAULT '0',
  `created_at` datetime(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  `updated_at` datetime(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  `deleted_at` datetime(3) DEFAULT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uq_jra_wallets_user` (`user_id`),
  CONSTRAINT `fk_jra_wallets_user` FOREIGN KEY (`user_id`) REFERENCES `jra_users` (`id`)
) ENGINE=InnoDB AUTO_INCREMENT=5 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

-- ----------------------------
-- Records of jra_wallets
-- ----------------------------
BEGIN;
INSERT INTO `jra_wallets` (`id`, `user_id`, `balance_yen`, `created_at`, `updated_at`, `deleted_at`) VALUES (1, 3, 9999999, '2026-12-27 19:41:19.922', '2026-12-27 19:50:57.048', NULL);
COMMIT;

-- ----------------------------
-- Table structure for jra_win5_legs
-- ----------------------------
DROP TABLE IF EXISTS `jra_win5_legs`;
CREATE TABLE `jra_win5_legs` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `round_id` bigint unsigned NOT NULL,
  `leg_number` tinyint unsigned NOT NULL,
  `race_id` bigint unsigned NOT NULL,
  `created_at` datetime(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  `updated_at` datetime(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  `deleted_at` datetime(3) DEFAULT NULL,
  `active_marker` tinyint GENERATED ALWAYS AS (if((`deleted_at` is null),1,NULL)) STORED,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uq_jra_win5_legs_order_active` (`round_id`,`leg_number`,`active_marker`),
  UNIQUE KEY `uq_jra_win5_legs_race_active` (`round_id`,`race_id`,`active_marker`),
  KEY `idx_jra_win5_legs_race` (`race_id`),
  CONSTRAINT `fk_jra_win5_legs_race` FOREIGN KEY (`race_id`) REFERENCES `jra_races` (`id`),
  CONSTRAINT `fk_jra_win5_legs_round` FOREIGN KEY (`round_id`) REFERENCES `jra_win5_rounds` (`id`),
  CONSTRAINT `chk_jra_win5_legs_number` CHECK ((`leg_number` between 1 and 5))
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

-- ----------------------------
-- Records of jra_win5_legs
-- ----------------------------
BEGIN;
COMMIT;

-- ----------------------------
-- Table structure for jra_win5_rounds
-- ----------------------------
DROP TABLE IF EXISTS `jra_win5_rounds`;
CREATE TABLE `jra_win5_rounds` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `round_code` varchar(32) NOT NULL,
  `sales_date` date NOT NULL,
  `close_at` datetime(3) NOT NULL,
  `status` varchar(24) NOT NULL,
  `version` int unsigned NOT NULL DEFAULT '1',
  `created_at` datetime(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  `updated_at` datetime(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  `deleted_at` datetime(3) DEFAULT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uq_jra_win5_rounds_code` (`round_code`),
  KEY `idx_jra_win5_rounds_date` (`sales_date`,`status`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

-- ----------------------------
-- Records of jra_win5_rounds
-- ----------------------------
BEGIN;
COMMIT;

SET FOREIGN_KEY_CHECKS = 1;
