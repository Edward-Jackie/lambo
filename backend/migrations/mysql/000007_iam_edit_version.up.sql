-- lambo:when SELECT NOT EXISTS (SELECT 1 FROM information_schema.columns WHERE table_schema = DATABASE() AND table_name = 'lambo_accounts' AND column_name = 'version')
ALTER TABLE lambo_accounts ADD COLUMN version BIGINT UNSIGNED NOT NULL DEFAULT 1;

-- lambo:when SELECT NOT EXISTS (SELECT 1 FROM information_schema.columns WHERE table_schema = DATABASE() AND table_name = 'system_role' AND column_name = 'version')
ALTER TABLE system_role ADD COLUMN version BIGINT UNSIGNED NOT NULL DEFAULT 1;
