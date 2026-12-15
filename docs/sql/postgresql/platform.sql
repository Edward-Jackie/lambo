-- Lambo 平台模块 SQL（PostgreSQL）：迁移版本表与版本登记
--
-- 由 tools/sql/build_init_sql.py 从 backend/migrations 的建表语句和 backend/internal 下的种子文件原样拼接，
-- 请勿手工修改；新增迁移版本、表或种子后重新运行该脚本。
-- 全部语句可重复执行，已存在的角色、菜单和字典成员保持不变。
-- 本文件不含事务，建议通过 init.sql 执行。单独执行时使用
--   psql -X -v ON_ERROR_STOP=1 -1 -d <数据库名> -f docs/sql/postgresql/platform.sql
-- 其中 -1 表示把整个文件放在一个事务里。

-- 迁移版本表由后端的迁移执行器创建，这里使用同一条建表语句；
-- 源码常量不带结尾分号，拼接时补上。
CREATE TABLE IF NOT EXISTS schema_migrations (
    version BIGINT PRIMARY KEY,
    applied_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- 登记已包含在各模块 SQL 中的版本，迁移器据此跳过它们。
INSERT INTO schema_migrations (version, applied_at)
VALUES
    (1, CURRENT_TIMESTAMP),
    (2, CURRENT_TIMESTAMP),
    (3, CURRENT_TIMESTAMP),
    (4, CURRENT_TIMESTAMP),
    (5, CURRENT_TIMESTAMP),
    (6, CURRENT_TIMESTAMP),
    (7, CURRENT_TIMESTAMP)
ON CONFLICT (version) DO NOTHING;
