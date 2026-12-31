-- Editable HTML for the orange notice on the logged-in maintenance page.
SET NAMES utf8mb4;
SET @notice_column_exists = (
  SELECT COUNT(*) FROM information_schema.COLUMNS
  WHERE TABLE_SCHEMA = DATABASE()
    AND TABLE_NAME = 'jra_site_settings'
    AND COLUMN_NAME = 'maintenance_notice_html'
);
SET @notice_ddl = IF(@notice_column_exists = 0,
  'ALTER TABLE jra_site_settings ADD COLUMN maintenance_notice_html TEXT NULL AFTER maintenance_enabled',
  'SELECT 1');
PREPARE notice_statement FROM @notice_ddl;
EXECUTE notice_statement;
DEALLOCATE PREPARE notice_statement;

UPDATE jra_site_settings
SET maintenance_notice_html = '<span style="color:#ff0000">2027年の中央競馬は、1月4日（月）の【中山競馬】中山金杯（GIII）・【京都競馬】京都金杯（GIII）からスタートいたします。</span><br><br>【即PAT会員】<br>1月3日（日）18：30から発売開始いたします。<br><br>【A-PAT会員】<br>1月4日（月）7：00から発売開始いたします。<br>※年末年始の銀行口座のロックスケジュールは<a href="https://jra.jp/news/202612/120902.html">JRAホームページ</a>をご確認ください。<br><br>【UMACAスマートをご利用の方】<br>1月4日（月）8：30から発売開始いたします。'
WHERE id = 1 AND deleted_at IS NULL
  AND (maintenance_notice_html IS NULL OR maintenance_notice_html = ''
    OR maintenance_notice_html LIKE '%2027å¹´%');
