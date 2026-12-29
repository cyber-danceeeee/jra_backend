-- Fixed local-racing fixture until the scheduled data importer is connected.
INSERT IGNORE INTO jra_race_days (race_date, status) VALUES ('2026-12-29', 'demo');
SET @local_day = (SELECT id FROM jra_race_days WHERE race_date='2026-12-29' AND deleted_at IS NULL LIMIT 1);
INSERT IGNORE INTO jra_venues (code, name, region) VALUES ('KOCHI', '高知', '地方');
SET @local_venue = (SELECT id FROM jra_venues WHERE code='KOCHI' AND deleted_at IS NULL LIMIT 1);
INSERT IGNORE INTO jra_meetings (race_day_id, venue_id, meeting_number, day_number) VALUES (@local_day, @local_venue, 1, 1);
SET @local_meeting = (SELECT id FROM jra_meetings WHERE race_day_id=@local_day AND venue_id=@local_venue AND meeting_number=1 AND day_number=1 AND deleted_at IS NULL LIMIT 1);
INSERT IGNORE INTO jra_races (meeting_id, race_number, name, status) VALUES (@local_meeting, 7, '準重賞　２歳', 'demo');
SET @local_race = (SELECT id FROM jra_races WHERE meeting_id=@local_meeting AND race_number=7 AND deleted_at IS NULL LIMIT 1);
INSERT IGNORE INTO jra_runners (race_id, horse_number, frame_number, horse_name, status) VALUES
(@local_race,1,1,'マカイエンセ','demo'),(@local_race,2,2,'トサノミラクル','demo'),
(@local_race,3,3,'ムーランエベーヌ','demo'),(@local_race,4,4,'アントルシャ','demo'),
(@local_race,5,5,'エスケーガーネット','demo'),(@local_race,6,6,'イケイケシンシャ','demo'),
(@local_race,7,7,'ダイナヴェール','demo'),(@local_race,8,8,'カバチタレ','demo'),
(@local_race,9,1,'ヨンパクイッキ','demo'),(@local_race,10,2,'シシマル','demo'),
(@local_race,11,3,'マッコトムーディ','demo'),(@local_race,12,4,'レーヴェンハーツ','demo');
INSERT IGNORE INTO jra_race_bet_types (race_id, bet_type_code, sale_status, min_unit_yen) VALUES (@local_race,'2','demo',100);
INSERT IGNORE INTO jra_venues (code, name, region) VALUES ('OI', '大井', '地方');
SET @oi_venue = (SELECT id FROM jra_venues WHERE code='OI' AND deleted_at IS NULL LIMIT 1);
INSERT IGNORE INTO jra_meetings (race_day_id, venue_id, meeting_number, day_number) VALUES (@local_day, @oi_venue, 1, 1);
SET @oi_meeting = (SELECT id FROM jra_meetings WHERE race_day_id=@local_day AND venue_id=@oi_venue AND meeting_number=1 AND day_number=1 AND deleted_at IS NULL LIMIT 1);
INSERT IGNORE INTO jra_races (meeting_id, race_number, name, status) VALUES (@oi_meeting, 12, 'Ｂ２二特別', 'demo');
SET @oi_race = (SELECT id FROM jra_races WHERE meeting_id=@oi_meeting AND race_number=12 AND deleted_at IS NULL LIMIT 1);
INSERT IGNORE INTO jra_runners (race_id, horse_number, frame_number, horse_name, status) VALUES
(@oi_race,1,1,'ミッキーストライク','demo'),(@oi_race,2,2,'メイショウタビズキ','demo'),
(@oi_race,3,3,'イエスウィズキャン','demo'),(@oi_race,4,4,'アレンパ','demo'),
(@oi_race,5,5,'アポロリヤム','demo'),(@oi_race,6,6,'ショウナンヤッホー','demo'),
(@oi_race,7,7,'フェアゴー','demo'),(@oi_race,8,8,'ハーレムシャフル','demo'),
(@oi_race,9,1,'ヴュルディヒ','demo'),(@oi_race,10,2,'ガンモレジェンド','demo'),
(@oi_race,11,3,'エルツ','demo'),(@oi_race,12,4,'スミソニアン','demo');
UPDATE jra_runners SET frame_number=horse_number WHERE race_id IN (@local_race,@oi_race) AND horse_number BETWEEN 5 AND 8 AND deleted_at IS NULL;
INSERT IGNORE INTO jra_race_bet_types (race_id, bet_type_code, sale_status, min_unit_yen)
SELECT id, '1', 'demo', 100 FROM jra_races WHERE id IN (@local_race,@oi_race);
INSERT IGNORE INTO jra_race_bet_types (race_id, bet_type_code, sale_status, min_unit_yen)
SELECT id, '2', 'demo', 100 FROM jra_races WHERE id IN (@local_race,@oi_race);
INSERT IGNORE INTO jra_race_bet_types (race_id, bet_type_code, sale_status, min_unit_yen)
SELECT id, '3', 'demo', 100 FROM jra_races WHERE id IN (@local_race,@oi_race);
INSERT IGNORE INTO jra_race_bet_types (race_id, bet_type_code, sale_status, min_unit_yen)
SELECT id, '4', 'demo', 100 FROM jra_races WHERE id IN (@local_race,@oi_race);
INSERT IGNORE INTO jra_race_bet_types (race_id, bet_type_code, sale_status, min_unit_yen)
SELECT id, '5', 'demo', 100 FROM jra_races WHERE id IN (@local_race,@oi_race);
INSERT IGNORE INTO jra_race_bet_types (race_id, bet_type_code, sale_status, min_unit_yen)
SELECT id, '6', 'demo', 100 FROM jra_races WHERE id IN (@local_race,@oi_race);
INSERT IGNORE INTO jra_race_bet_types (race_id, bet_type_code, sale_status, min_unit_yen)
SELECT id, '7', 'demo', 100 FROM jra_races WHERE id IN (@local_race,@oi_race);
INSERT IGNORE INTO jra_race_bet_types (race_id, bet_type_code, sale_status, min_unit_yen)
SELECT id, '8', 'demo', 100 FROM jra_races WHERE id IN (@local_race,@oi_race);
