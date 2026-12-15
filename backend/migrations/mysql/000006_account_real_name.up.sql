-- lambo:when SELECT NOT EXISTS (SELECT 1 FROM information_schema.statistics WHERE table_schema = DATABASE() AND table_name = 'lambo_accounts' AND index_name = 'ux_lambo_accounts_real_name')
CREATE UNIQUE INDEX ux_lambo_accounts_real_name ON lambo_accounts (real_name);

-- lambo:when SELECT EXISTS (SELECT 1 FROM information_schema.statistics WHERE table_schema = DATABASE() AND table_name = 'lambo_accounts' AND index_name = 'idx_lambo_accounts_real_name')
DROP INDEX idx_lambo_accounts_real_name ON lambo_accounts;
