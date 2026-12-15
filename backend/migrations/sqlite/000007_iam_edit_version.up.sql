-- lambo:when SELECT NOT EXISTS (SELECT 1 FROM pragma_table_info('lambo_accounts') WHERE name = 'version')
ALTER TABLE lambo_accounts ADD COLUMN version INTEGER NOT NULL DEFAULT 1;

-- lambo:when SELECT NOT EXISTS (SELECT 1 FROM pragma_table_info('system_role') WHERE name = 'version')
ALTER TABLE system_role ADD COLUMN version INTEGER NOT NULL DEFAULT 1;
