-- 先建唯一索引，已有重名时中止升级，保留账号数据和原索引。
CREATE UNIQUE INDEX IF NOT EXISTS ux_lambo_accounts_real_name ON lambo_accounts (real_name);
DROP INDEX IF EXISTS idx_lambo_accounts_real_name;
