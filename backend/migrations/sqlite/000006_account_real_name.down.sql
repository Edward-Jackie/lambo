CREATE INDEX IF NOT EXISTS idx_lambo_accounts_real_name ON lambo_accounts (real_name);
DROP INDEX IF EXISTS ux_lambo_accounts_real_name;
