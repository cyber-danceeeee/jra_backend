-- Normalize legacy states before enforcing a single active racing channel.
UPDATE jra_racing_channels
SET central_enabled = 1, local_enabled = 0
WHERE deleted_at IS NULL AND central_enabled = local_enabled;

SET @channel_constraint_exists = (
  SELECT COUNT(*) FROM information_schema.TABLE_CONSTRAINTS
  WHERE TABLE_SCHEMA = DATABASE()
    AND TABLE_NAME = 'jra_racing_channels'
    AND CONSTRAINT_NAME = 'chk_jra_racing_channels_exclusive'
);
SET @channel_ddl = IF(@channel_constraint_exists = 0,
  'ALTER TABLE jra_racing_channels ADD CONSTRAINT chk_jra_racing_channels_exclusive CHECK (central_enabled + local_enabled = 1)',
  'SELECT 1');
PREPARE channel_statement FROM @channel_ddl;
EXECUTE channel_statement;
DEALLOCATE PREPARE channel_statement;
