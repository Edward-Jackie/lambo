-- Lambo 基线迁移 000001 回滚脚本（仅供人工审核后执行，MigrationRunner 不自动执行 down）。
-- 按与 up 相反的顺序删除业务表；schema_migrations 由迁移执行器管理，不在此处删除。
-- 警告：DROP TABLE 会永久删除数据，执行前必须完成 pg_dump 备份并确认无业务流量。
-- 警告：本机未连接 PostgreSQL 执行验证，回滚需先在预发库演练。

DROP TABLE IF EXISTS leave_request;
DROP TABLE IF EXISTS category;
DROP TABLE IF EXISTS system_file;
DROP TABLE IF EXISTS system_audit_log;
DROP TABLE IF EXISTS system_config;
DROP TABLE IF EXISTS system_dict_item;
DROP TABLE IF EXISTS system_dict_type;
DROP TABLE IF EXISTS system_role_depts;
DROP TABLE IF EXISTS system_account_posts;
DROP TABLE IF EXISTS system_post;
DROP TABLE IF EXISTS system_dept;
DROP TABLE IF EXISTS lambo_iam_migrations;
DROP TABLE IF EXISTS lambo_role_menus;
DROP TABLE IF EXISTS lambo_account_roles;
DROP TABLE IF EXISTS system_menu;
DROP TABLE IF EXISTS system_role;
DROP TABLE IF EXISTS lambo_sessions;
DROP TABLE IF EXISTS lambo_accounts;
