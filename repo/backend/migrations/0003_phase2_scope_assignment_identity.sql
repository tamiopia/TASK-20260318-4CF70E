SET @has_id := (
  SELECT COUNT(*)
  FROM information_schema.COLUMNS
  WHERE TABLE_SCHEMA = DATABASE()
    AND TABLE_NAME = 'user_scope_assignments'
    AND COLUMN_NAME = 'id'
);

SET @add_identity_sql := IF(
  @has_id = 0,
  'ALTER TABLE user_scope_assignments
     DROP PRIMARY KEY,
     ADD COLUMN id BIGINT NOT NULL AUTO_INCREMENT PRIMARY KEY FIRST',
  'SELECT 1'
);

PREPARE add_identity_stmt FROM @add_identity_sql;
EXECUTE add_identity_stmt;
DEALLOCATE PREPARE add_identity_stmt;

SET @has_scope_unique := (
  SELECT COUNT(*)
  FROM information_schema.STATISTICS
  WHERE TABLE_SCHEMA = DATABASE()
    AND TABLE_NAME = 'user_scope_assignments'
    AND INDEX_NAME = 'uq_user_scope_assignment'
);

SET @add_scope_unique_sql := IF(
  @has_scope_unique = 0,
  'ALTER TABLE user_scope_assignments
     ADD UNIQUE KEY uq_user_scope_assignment (
       user_id,
       scope_id,
       institution_id,
       department_id,
       team_id
     )',
  'SELECT 1'
);

PREPARE add_scope_unique_stmt FROM @add_scope_unique_sql;
EXECUTE add_scope_unique_stmt;
DEALLOCATE PREPARE add_scope_unique_stmt;
