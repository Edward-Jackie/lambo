-- Lambo PostgreSQL 全量初始化脚本（platform → system → business）
--
-- 本文件是总入口，内容依次取自 platform.sql、system.sql、business.sql，
-- 在一个事务内执行，任一语句失败即全部回滚。执行后 schema_migrations 登记版本 1–7，
-- 等价于逐版本执行 backend/migrations。
--
-- 由 tools/sql/build_init_sql.py 从 backend/migrations 的建表语句和 backend/internal 下的种子文件原样拼接，
-- 请勿手工修改；新增迁移版本、表或种子后重新运行该脚本。
-- 全部语句可重复执行，已存在的角色、菜单和字典成员保持不变。
-- 版本 6 将姓名普通索引替换为唯一索引。已有重名时会中止，请先核对处理。
-- 初始账号及其密码不在静态 SQL 中创建。按钮权限、角色授权、侧栏目录和各模块页面
-- 由服务按权限目录生成，部门岗位等页面种子也由服务安装。
-- 执行静态 SQL 后运行 `APP_CONF=/绝对路径/私有配置.yml lambo db init` 补齐这些内容，该命令可重复执行。
-- 用法：
--   psql -X -v ON_ERROR_STOP=1 -d <数据库名> -f docs/sql/postgresql/init.sql
--   APP_CONF=/绝对路径/私有配置.yml lambo db init
--
-- MySQL 与 SQLite 继续使用 backend/migrations/<方言>/ 下的版本迁移。

BEGIN;

-- 与服务内的 IAM 写锁使用同一把锁，避免脚本执行期间有进程同时修改权限数据。
SELECT pg_advisory_xact_lock(1279345218);

-- ═══ 平台模块 ═══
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

-- ═══ 系统模块 ═══
-- ── 账号、会话与凭据 ──
-- 账号：Account 与 SystemUser 共用 lambo_accounts，列取两者并集。
CREATE TABLE IF NOT EXISTS lambo_accounts (
    id BIGSERIAL PRIMARY KEY,
    username VARCHAR(64) NOT NULL,
    password_hash VARCHAR(100) NOT NULL,
    real_name VARCHAR(64) NOT NULL,
    role VARCHAR(32) NOT NULL DEFAULT '',
    enabled BOOLEAN NOT NULL,
    dept_id BIGINT NOT NULL DEFAULT 0,
    remark VARCHAR(500),
    created_at TIMESTAMPTZ,
    updated_at TIMESTAMPTZ
);
CREATE UNIQUE INDEX IF NOT EXISTS ux_lambo_accounts_username ON lambo_accounts (username);
CREATE INDEX IF NOT EXISTS idx_lambo_accounts_real_name ON lambo_accounts (real_name);
CREATE INDEX IF NOT EXISTS idx_lambo_accounts_dept_id ON lambo_accounts (dept_id);
CREATE INDEX IF NOT EXISTS idx_lambo_accounts_enabled ON lambo_accounts (enabled);
-- 来自版本 000006。
CREATE UNIQUE INDEX IF NOT EXISTS ux_lambo_accounts_real_name ON lambo_accounts (real_name);
DROP INDEX IF EXISTS idx_lambo_accounts_real_name;
-- 来自版本 000007。
ALTER TABLE lambo_accounts ADD COLUMN IF NOT EXISTS version BIGINT NOT NULL DEFAULT 1;

-- 会话：仅持久化令牌摘要。
CREATE TABLE IF NOT EXISTS lambo_sessions (
    token_hash VARCHAR(64) PRIMARY KEY,
    account_id BIGINT NOT NULL,
    expires_at TIMESTAMPTZ NOT NULL,
    created_at TIMESTAMPTZ
);
CREATE INDEX IF NOT EXISTS idx_lambo_sessions_account_id ON lambo_sessions (account_id);
CREATE INDEX IF NOT EXISTS idx_lambo_sessions_expires_at ON lambo_sessions (expires_at);

-- 来自版本 000004。
CREATE TABLE IF NOT EXISTS system_account_profile (
 account_id BIGINT PRIMARY KEY NOT NULL,
 email VARCHAR(254) NOT NULL,
 introduction VARCHAR(500) NOT NULL,
 avatar TEXT NOT NULL
);

-- 来自版本 000002。
-- 记录管理方为账号设定现行密码时已掌握该凭据的主体，重置时替换。
CREATE TABLE IF NOT EXISTS lambo_account_credential_holders (
    account_id bigint NOT NULL,
    holder_id bigint NOT NULL,
    PRIMARY KEY (account_id, holder_id)
);
CREATE INDEX IF NOT EXISTS idx_lambo_account_credential_holders_holder_id ON lambo_account_credential_holders(holder_id);

-- ── 角色、菜单与授权关系 ──
-- IAM：角色、菜单与三张关联表。
CREATE TABLE IF NOT EXISTS system_role (
    id BIGSERIAL PRIMARY KEY,
    code VARCHAR(64) NOT NULL,
    name VARCHAR(64) NOT NULL,
    enabled BOOLEAN NOT NULL,
    data_scope VARCHAR(32) NOT NULL DEFAULT 'self',
    remark VARCHAR(500),
    created_at TIMESTAMPTZ,
    updated_at TIMESTAMPTZ
);
CREATE UNIQUE INDEX IF NOT EXISTS idx_system_role_code ON system_role (code);
CREATE INDEX IF NOT EXISTS idx_system_role_name ON system_role (name);
CREATE INDEX IF NOT EXISTS idx_system_role_enabled ON system_role (enabled);
-- 来自版本 000007。
ALTER TABLE system_role ADD COLUMN IF NOT EXISTS version BIGINT NOT NULL DEFAULT 1;

CREATE TABLE IF NOT EXISTS system_menu (
    id BIGSERIAL PRIMARY KEY,
    name VARCHAR(64) NOT NULL,
    kind VARCHAR(64) NOT NULL,
    parent_id DOUBLE PRECISION NOT NULL,
    route_name VARCHAR(64),
    path VARCHAR(128),
    component VARCHAR(128),
    permission VARCHAR(96),
    icon VARCHAR(64),
    sort DOUBLE PRECISION NOT NULL,
    enabled BOOLEAN NOT NULL,
    created_at TIMESTAMPTZ,
    updated_at TIMESTAMPTZ
);
CREATE INDEX IF NOT EXISTS idx_system_menu_name ON system_menu (name);
CREATE INDEX IF NOT EXISTS idx_system_menu_kind ON system_menu (kind);
CREATE INDEX IF NOT EXISTS idx_system_menu_enabled ON system_menu (enabled);

CREATE TABLE IF NOT EXISTS lambo_account_roles (
    account_id BIGINT NOT NULL,
    role_id BIGINT NOT NULL,
    PRIMARY KEY (account_id, role_id)
);
CREATE INDEX IF NOT EXISTS idx_lambo_account_roles_role_id ON lambo_account_roles (role_id);

CREATE TABLE IF NOT EXISTS lambo_role_menus (
    role_id BIGINT NOT NULL,
    menu_id BIGINT NOT NULL,
    PRIMARY KEY (role_id, menu_id)
);
CREATE INDEX IF NOT EXISTS idx_lambo_role_menus_menu_id ON lambo_role_menus (menu_id);

-- 来自版本 000002。
CREATE TABLE IF NOT EXISTS lambo_role_delegable_menus (
    role_id bigint NOT NULL,
    menu_id bigint NOT NULL,
    PRIMARY KEY (role_id, menu_id)
);
CREATE INDEX IF NOT EXISTS idx_lambo_role_delegable_menus_menu_id ON lambo_role_delegable_menus(menu_id);

CREATE TABLE IF NOT EXISTS lambo_iam_migrations (
    key VARCHAR(64) PRIMARY KEY
);

-- ── 部门、岗位与数据范围 ──
-- 部门、岗位与数据范围关联。
CREATE TABLE IF NOT EXISTS system_dept (
    id BIGSERIAL PRIMARY KEY,
    parent_id BIGINT NOT NULL DEFAULT 0,
    ancestors VARCHAR(500) NOT NULL DEFAULT '0',
    name VARCHAR(64) NOT NULL,
    sort BIGINT NOT NULL DEFAULT 0,
    leader VARCHAR(64),
    enabled BOOLEAN NOT NULL,
    remark VARCHAR(500),
    created_at TIMESTAMPTZ,
    updated_at TIMESTAMPTZ
);
CREATE UNIQUE INDEX IF NOT EXISTS ux_system_dept_parent_name ON system_dept (parent_id, name);
CREATE INDEX IF NOT EXISTS idx_system_dept_parent_id ON system_dept (parent_id);
CREATE INDEX IF NOT EXISTS idx_system_dept_name ON system_dept (name);
CREATE INDEX IF NOT EXISTS idx_system_dept_enabled ON system_dept (enabled);

CREATE TABLE IF NOT EXISTS system_post (
    id BIGSERIAL PRIMARY KEY,
    code VARCHAR(64) NOT NULL,
    name VARCHAR(64) NOT NULL,
    sort BIGINT NOT NULL DEFAULT 0,
    enabled BOOLEAN NOT NULL,
    remark VARCHAR(500),
    created_at TIMESTAMPTZ,
    updated_at TIMESTAMPTZ
);
CREATE UNIQUE INDEX IF NOT EXISTS idx_system_post_code ON system_post (code);
CREATE INDEX IF NOT EXISTS idx_system_post_name ON system_post (name);
CREATE INDEX IF NOT EXISTS idx_system_post_enabled ON system_post (enabled);

CREATE TABLE IF NOT EXISTS system_account_posts (
    account_id BIGINT NOT NULL,
    post_id BIGINT NOT NULL,
    PRIMARY KEY (account_id, post_id)
);
CREATE INDEX IF NOT EXISTS idx_system_account_posts_post_id ON system_account_posts (post_id);

CREATE TABLE IF NOT EXISTS system_role_depts (
    role_id BIGINT NOT NULL,
    dept_id BIGINT NOT NULL,
    PRIMARY KEY (role_id, dept_id)
);
CREATE INDEX IF NOT EXISTS idx_system_role_depts_dept_id ON system_role_depts (dept_id);

-- ── 字典 ──
-- 字典类型与成员。
CREATE TABLE IF NOT EXISTS system_dict_type (
    id BIGSERIAL PRIMARY KEY,
    code VARCHAR(64) NOT NULL,
    name VARCHAR(64) NOT NULL,
    enabled BOOLEAN NOT NULL,
    remark VARCHAR(500),
    created_at TIMESTAMPTZ,
    updated_at TIMESTAMPTZ
);
CREATE UNIQUE INDEX IF NOT EXISTS idx_system_dict_type_code ON system_dict_type (code);
CREATE INDEX IF NOT EXISTS idx_system_dict_type_name ON system_dict_type (name);
CREATE INDEX IF NOT EXISTS idx_system_dict_type_enabled ON system_dict_type (enabled);

CREATE TABLE IF NOT EXISTS system_dict_item (
    id BIGSERIAL PRIMARY KEY,
    type_code VARCHAR(64) NOT NULL,
    item_key VARCHAR(64) NOT NULL,
    value VARCHAR(128) NOT NULL,
    label VARCHAR(128) NOT NULL,
    value_type VARCHAR(16) NOT NULL,
    tone VARCHAR(16) NOT NULL,
    sort DOUBLE PRECISION NOT NULL,
    enabled BOOLEAN NOT NULL,
    remark VARCHAR(500),
    created_at TIMESTAMPTZ,
    updated_at TIMESTAMPTZ
);
CREATE UNIQUE INDEX IF NOT EXISTS uk_dict_item_key ON system_dict_item (type_code, item_key);
CREATE UNIQUE INDEX IF NOT EXISTS uk_dict_item_value ON system_dict_item (type_code, value);
CREATE INDEX IF NOT EXISTS idx_system_dict_item_enabled ON system_dict_item (enabled);

-- ── 参数配置 ──
-- 参数配置：列名规避 SQL 关键字。
CREATE TABLE IF NOT EXISTS system_config (
    id BIGSERIAL PRIMARY KEY,
    config_key VARCHAR(128) NOT NULL,
    config_value VARCHAR(2000) NOT NULL,
    default_value VARCHAR(2000) NOT NULL,
    value_type VARCHAR(16) NOT NULL,
    kind VARCHAR(16) NOT NULL,
    remark VARCHAR(500),
    created_at TIMESTAMPTZ,
    updated_at TIMESTAMPTZ
);
CREATE UNIQUE INDEX IF NOT EXISTS idx_system_config_config_key ON system_config (config_key);
CREATE INDEX IF NOT EXISTS idx_system_config_kind ON system_config (kind);

-- ── 日志审计 ──
-- 日志审计。
CREATE TABLE IF NOT EXISTS system_audit_log (
    id BIGSERIAL PRIMARY KEY,
    request_id VARCHAR(64),
    category VARCHAR(16) NOT NULL,
    actor_id BIGINT NOT NULL,
    actor_name VARCHAR(64) NOT NULL,
    module VARCHAR(64) NOT NULL,
    action VARCHAR(64) NOT NULL,
    result VARCHAR(16) NOT NULL,
    duration_ms BIGINT NOT NULL,
    summary VARCHAR(2000) NOT NULL,
    ip VARCHAR(64),
    created_at TIMESTAMPTZ
);
CREATE INDEX IF NOT EXISTS idx_system_audit_log_request_id ON system_audit_log (request_id);
CREATE INDEX IF NOT EXISTS idx_system_audit_log_category ON system_audit_log (category);
CREATE INDEX IF NOT EXISTS idx_system_audit_log_actor_id ON system_audit_log (actor_id);
CREATE INDEX IF NOT EXISTS idx_system_audit_log_module ON system_audit_log (module);
CREATE INDEX IF NOT EXISTS idx_system_audit_log_action ON system_audit_log (action);
CREATE INDEX IF NOT EXISTS idx_system_audit_log_result ON system_audit_log (result);

-- ── 文件 ──
-- 文件元数据。
CREATE TABLE IF NOT EXISTS system_file (
    id BIGSERIAL PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    stored_path VARCHAR(512) NOT NULL,
    extension VARCHAR(16) NOT NULL,
    content_type VARCHAR(128) NOT NULL,
    size BIGINT NOT NULL,
    uploader_id BIGINT NOT NULL,
    uploader_name VARCHAR(64) NOT NULL,
    created_at TIMESTAMPTZ
);
CREATE UNIQUE INDEX IF NOT EXISTS idx_system_file_stored_path ON system_file (stored_path);
CREATE INDEX IF NOT EXISTS idx_system_file_extension ON system_file (extension);
CREATE INDEX IF NOT EXISTS idx_system_file_uploader_id ON system_file (uploader_id);

-- ── 定时任务 ──
-- 来自版本 000005。
CREATE TABLE IF NOT EXISTS system_job (
    id BIGSERIAL PRIMARY KEY,
    name VARCHAR(64) NOT NULL,
    task VARCHAR(32) NOT NULL,
    schedule VARCHAR(96) NOT NULL,
    enabled BOOLEAN NOT NULL,
    next_run BIGINT NOT NULL,
    created_at TIMESTAMPTZ,
    updated_at TIMESTAMPTZ
);
CREATE INDEX IF NOT EXISTS idx_job_due ON system_job (enabled, next_run);

-- 来自版本 000005。
CREATE TABLE IF NOT EXISTS system_job_run (
    id BIGSERIAL PRIMARY KEY,
    job_id BIGINT NOT NULL,
    name VARCHAR(64) NOT NULL,
    task VARCHAR(32) NOT NULL,
    source VARCHAR(12) NOT NULL,
    actor_id BIGINT NOT NULL,
    started_at BIGINT NOT NULL,
    finished_at BIGINT NOT NULL,
    success BOOLEAN NOT NULL,
    message VARCHAR(256) NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_job_run_history ON system_job_run (job_id, id);

-- 角色与基础菜单骨架。语句取自 backend/internal/system/repository/seed/iam.sql，不显式指定主键。
-- 已有任一初始化标记时跳过；存在角色或菜单却没有任何标记时中止，避免在来源不明的库上重复写入。
DO $iam$
BEGIN
    IF EXISTS (
        SELECT 1 FROM lambo_iam_migrations
        WHERE key IN ('rbac-base-sql-v1', 'rbac-v1')
    ) THEN
        RETURN;
    END IF;

    IF EXISTS (SELECT 1 FROM system_role) OR EXISTS (SELECT 1 FROM system_menu) THEN
        RAISE EXCEPTION '检测到已有角色或菜单但缺少初始化标记，请核对目标库';
    END IF;

    INSERT INTO system_role (code, name, enabled, created_at, updated_at)
    SELECT roles.code, roles.name, true, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP
    FROM (
        SELECT 'admin' AS code, '管理员' AS name
        UNION ALL SELECT 'reader', '只读用户'
    ) roles
    WHERE NOT EXISTS (SELECT 1 FROM lambo_iam_migrations m WHERE m.key = 'rbac-base-sql-v1');

    INSERT INTO system_menu (name, kind, parent_id, route_name, path, icon, sort, enabled, created_at, updated_at)
    SELECT '系统管理', 'directory', 0, 'SystemManagement', '/business/system', 'lucide:settings', 20, true, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP
    WHERE NOT EXISTS (SELECT 1 FROM lambo_iam_migrations m WHERE m.key = 'rbac-base-sql-v1');

    INSERT INTO system_menu (name, kind, parent_id, route_name, path, component, permission, icon, sort, enabled, created_at, updated_at)
    SELECT pages.name, 'page', CASE WHEN pages.under_system THEN directory.id ELSE 0 END,
           pages.route_name, pages.path, pages.component, pages.permission, pages.icon, pages.sort, true, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP
    FROM (SELECT id FROM system_menu WHERE kind = 'directory' AND route_name = 'SystemManagement' ORDER BY id DESC LIMIT 1) directory
    CROSS JOIN (
        SELECT '分类管理' AS name, false AS under_system, 'BusinessCategory' AS route_name, '/business/category' AS path, '/business/category/index' AS component, 'catalog:category:query' AS permission, 'lucide:folder' AS icon, 0 AS sort
        UNION ALL SELECT '用户管理', true, 'BusinessSystemUser', '/business/system-user', '/business/system-user/index', 'system:user:query', 'lucide:users', 1
        UNION ALL SELECT '角色管理', true, 'BusinessSystemRole', '/business/system-role', '/business/system-role/index', 'system:role:query', 'lucide:shield', 2
        UNION ALL SELECT '菜单管理', true, 'BusinessSystemMenu', '/business/system-menu', '/business/system-menu/index', 'system:menu:query', 'lucide:menu', 3
    ) pages
    WHERE NOT EXISTS (SELECT 1 FROM lambo_iam_migrations m WHERE m.key = 'rbac-base-sql-v1');

    INSERT INTO lambo_iam_migrations (key) VALUES ('rbac-base-sql-v1');
END;
$iam$;

-- ── 种子数据 ──
-- 系统元字典只补缺失成员，保留人工编辑过的展示值。
-- 系统元字典只补缺失成员，保留人工编辑过的展示值。
INSERT INTO system_dict_type (id, code, name, enabled, remark, created_at, updated_at)
SELECT seed.id, seed.code, seed.name, seed.enabled, seed.remark, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP
FROM (
    SELECT 9001 AS id, 'sys.dict.value_type' AS code, '字典值类型' AS name, true AS enabled, '字典成员 valueType 的可选值' AS remark
    UNION ALL SELECT 9002, 'sys.dict.tone', '语义色调', true, '仅保存语义标识，不含任何 UI 库 CSS 类名'
    UNION ALL SELECT 9003, 'sys.config.kind', '参数种类', true, 'system 系统参数 / public 可下发前端参数'
    UNION ALL SELECT 9004, 'sys.config.value_type', '参数值类型', true, '参数校验使用的类型'
    UNION ALL SELECT 9005, 'sys.audit.category', '日志类别', true, '登录日志 / 操作日志'
    UNION ALL SELECT 9006, 'sys.audit.result', '操作结果', true, '成功 / 失败'
    UNION ALL SELECT 9007, 'sys.common.enabled', '启停状态', true, '通用启用停用'
) seed
LEFT JOIN system_dict_type existing ON existing.code = seed.code
WHERE existing.id IS NULL;

INSERT INTO system_dict_item (id, type_code, item_key, value, label, value_type, tone, sort, enabled, remark, created_at, updated_at)
SELECT seed.id, seed.type_code, seed.item_key, seed.value, seed.label, seed.value_type, seed.tone, seed.sort, seed.enabled, seed.remark, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP
FROM (
    SELECT 91001 AS id, 'sys.dict.value_type' AS type_code, 'string' AS item_key, 'string' AS value, '字符串' AS label, 'string' AS value_type, 'info' AS tone, 1 AS sort, true AS enabled, NULL AS remark
    UNION ALL SELECT 91002, 'sys.dict.value_type', 'number', 'number', '数字', 'string', 'info', 2, true, NULL
    UNION ALL SELECT 91003, 'sys.dict.value_type', 'boolean', 'boolean', '布尔', 'string', 'info', 3, true, NULL
    UNION ALL SELECT 91101, 'sys.dict.tone', 'success', 'success', '成功（绿）', 'string', 'success', 1, true, NULL
    UNION ALL SELECT 91102, 'sys.dict.tone', 'warning', 'warning', '警告（橙）', 'string', 'warning', 2, true, NULL
    UNION ALL SELECT 91103, 'sys.dict.tone', 'danger', 'danger', '危险（红）', 'string', 'danger', 3, true, NULL
    UNION ALL SELECT 91104, 'sys.dict.tone', 'info', 'info', '信息（灰）', 'string', 'info', 4, true, NULL
    UNION ALL SELECT 91201, 'sys.config.kind', 'system', 'system', '系统参数', 'string', 'info', 1, true, NULL
    UNION ALL SELECT 91202, 'sys.config.kind', 'public', 'public', '可下发前端参数', 'string', 'success', 2, true, NULL
    UNION ALL SELECT 91301, 'sys.config.value_type', 'string', 'string', '字符串', 'string', 'info', 1, true, NULL
    UNION ALL SELECT 91302, 'sys.config.value_type', 'number', 'number', '数字', 'string', 'info', 2, true, NULL
    UNION ALL SELECT 91303, 'sys.config.value_type', 'boolean', 'boolean', '布尔', 'string', 'info', 3, true, NULL
    UNION ALL SELECT 91304, 'sys.config.value_type', 'json', 'json', 'JSON', 'string', 'info', 4, true, NULL
    UNION ALL SELECT 91401, 'sys.audit.category', 'login', 'login', '登录日志', 'string', 'info', 1, true, NULL
    UNION ALL SELECT 91402, 'sys.audit.category', 'operation', 'operation', '操作日志', 'string', 'info', 2, true, NULL
    UNION ALL SELECT 91501, 'sys.audit.result', 'success', 'success', '成功', 'string', 'success', 1, true, NULL
    UNION ALL SELECT 91502, 'sys.audit.result', 'failure', 'failure', '失败', 'string', 'danger', 2, true, NULL
    UNION ALL SELECT 91601, 'sys.common.enabled', 'enabled', 'true', '启用', 'boolean', 'success', 1, true, NULL
    UNION ALL SELECT 91602, 'sys.common.enabled', 'disabled', 'false', '停用', 'boolean', 'info', 2, true, NULL
) seed
LEFT JOIN system_dict_item existing ON existing.id = seed.id
    OR (existing.type_code = seed.type_code AND (existing.item_key = seed.item_key OR existing.value = seed.value))
WHERE existing.id IS NULL;

-- ═══ 业务模块 ═══
-- ── 分类与申请单 ──
-- 业务分类。
CREATE TABLE IF NOT EXISTS category (
    id BIGSERIAL PRIMARY KEY,
    name VARCHAR(64) NOT NULL,
    status DOUBLE PRECISION NOT NULL,
    sort DOUBLE PRECISION NOT NULL,
    remark VARCHAR(500),
    created_at TIMESTAMPTZ,
    updated_at TIMESTAMPTZ,
    -- 以下两列来自版本 3，与逐版本迁移得到的列顺序一致。
    created_by BIGINT,
    dept_id BIGINT
);
CREATE INDEX IF NOT EXISTS idx_category_name ON category (name);
CREATE INDEX IF NOT EXISTS idx_category_status ON category (status);
-- 版本 3 的幂等加列：保留给只建过早期版本分类表的旧库，新库执行时不再产生变化。
ALTER TABLE category ADD COLUMN IF NOT EXISTS created_by BIGINT, ADD COLUMN IF NOT EXISTS dept_id BIGINT;
CREATE INDEX IF NOT EXISTS idx_category_created_by ON category (created_by);
CREATE INDEX IF NOT EXISTS idx_category_dept_id ON category (dept_id);

-- 部门申请审批（依据 docs/contracts/leave-request.json 与 LeaveRequest 模型）。
CREATE TABLE IF NOT EXISTS leave_request (
    id BIGSERIAL PRIMARY KEY,
    title VARCHAR(128) NOT NULL,
    days DOUBLE PRECISION NOT NULL,
    reason VARCHAR(500),
    status VARCHAR(32) NOT NULL DEFAULT 'draft',
    applicant_id BIGINT NOT NULL,
    dept_id BIGINT NOT NULL DEFAULT 0,
    approver_id BIGINT,
    approver_comment VARCHAR(500),
    submitted_at TIMESTAMPTZ,
    approved_at TIMESTAMPTZ,
    version BIGINT NOT NULL DEFAULT 1,
    created_at TIMESTAMPTZ,
    updated_at TIMESTAMPTZ
);
CREATE INDEX IF NOT EXISTS idx_leave_request_title ON leave_request (title);
CREATE INDEX IF NOT EXISTS idx_leave_request_status ON leave_request (status);
CREATE INDEX IF NOT EXISTS idx_leave_request_applicant_id ON leave_request (applicant_id);
CREATE INDEX IF NOT EXISTS idx_leave_request_dept_id ON leave_request (dept_id);
CREATE INDEX IF NOT EXISTS idx_leave_request_approver_id ON leave_request (approver_id);

-- ── 种子数据 ──
-- 契约字典只补缺失成员；再次执行只同步展示属性。
-- #region lambo:generated
-- Lambo 字典初始化数据 v2
-- 契约：docs/contracts/category.json
-- 初始化事务内按稳定标识补齐记录；再次执行只同步展示属性。

-- CategoryStatus
UPDATE system_dict_type SET name = '分类启停状态', remark = '由 Domain 契约 category v1.0.0 生成' WHERE code = 'category_categorystatus';
INSERT INTO system_dict_type (code, name, enabled, remark)
SELECT 'category_categorystatus', '分类启停状态', true, '由 Domain 契约 category v1.0.0 生成'
FROM (SELECT 1 AS marker) AS seed LEFT JOIN system_dict_type AS existing ON existing.code = 'category_categorystatus'
WHERE existing.id IS NULL;

UPDATE system_dict_item SET label = '启用', tone = 'success', sort = 1, enabled = true, remark = '正常展示与使用'
WHERE type_code = 'category_categorystatus' AND item_key = 'Enabled';
INSERT INTO system_dict_item (type_code, item_key, value, label, value_type, tone, sort, enabled, remark)
SELECT 'category_categorystatus', 'Enabled', '1', '启用', 'number', 'success', 1, true, '正常展示与使用'
FROM (SELECT 1 AS marker) AS seed LEFT JOIN system_dict_item AS existing ON existing.type_code = 'category_categorystatus' AND existing.item_key = 'Enabled'
WHERE existing.id IS NULL;

UPDATE system_dict_item SET label = '停用', tone = 'info', sort = 2, enabled = true, remark = '不再参与新增可选范围'
WHERE type_code = 'category_categorystatus' AND item_key = 'Disabled';
INSERT INTO system_dict_item (type_code, item_key, value, label, value_type, tone, sort, enabled, remark)
SELECT 'category_categorystatus', 'Disabled', '0', '停用', 'number', 'info', 2, true, '不再参与新增可选范围'
FROM (SELECT 1 AS marker) AS seed LEFT JOIN system_dict_item AS existing ON existing.type_code = 'category_categorystatus' AND existing.item_key = 'Disabled'
WHERE existing.id IS NULL;
-- #endregion lambo:generated

-- #region lambo:generated
-- Lambo 字典初始化数据 v2
-- 契约：docs/contracts/leave-request.json
-- 初始化事务内按稳定标识补齐记录；再次执行只同步展示属性。

-- LeaveRequestStatus
UPDATE system_dict_type SET name = '申请单状态', remark = '由 Domain 契约 leave-request v1.0.0 生成' WHERE code = 'leave-request_leaverequeststatus';
INSERT INTO system_dict_type (code, name, enabled, remark)
SELECT 'leave-request_leaverequeststatus', '申请单状态', true, '由 Domain 契约 leave-request v1.0.0 生成'
FROM (SELECT 1 AS marker) AS seed LEFT JOIN system_dict_type AS existing ON existing.code = 'leave-request_leaverequeststatus'
WHERE existing.id IS NULL;

UPDATE system_dict_item SET label = '草稿', tone = 'info', sort = 1, enabled = true, remark = '员工可编辑或提交'
WHERE type_code = 'leave-request_leaverequeststatus' AND item_key = 'Draft';
INSERT INTO system_dict_item (type_code, item_key, value, label, value_type, tone, sort, enabled, remark)
SELECT 'leave-request_leaverequeststatus', 'Draft', 'draft', '草稿', 'string', 'info', 1, true, '员工可编辑或提交'
FROM (SELECT 1 AS marker) AS seed LEFT JOIN system_dict_item AS existing ON existing.type_code = 'leave-request_leaverequeststatus' AND existing.item_key = 'Draft'
WHERE existing.id IS NULL;

UPDATE system_dict_item SET label = '待审核', tone = 'warning', sort = 2, enabled = true, remark = '等待主管处理'
WHERE type_code = 'leave-request_leaverequeststatus' AND item_key = 'Submitted';
INSERT INTO system_dict_item (type_code, item_key, value, label, value_type, tone, sort, enabled, remark)
SELECT 'leave-request_leaverequeststatus', 'Submitted', 'submitted', '待审核', 'string', 'warning', 2, true, '等待主管处理'
FROM (SELECT 1 AS marker) AS seed LEFT JOIN system_dict_item AS existing ON existing.type_code = 'leave-request_leaverequeststatus' AND existing.item_key = 'Submitted'
WHERE existing.id IS NULL;

UPDATE system_dict_item SET label = '已通过', tone = 'success', sort = 3, enabled = true, remark = '流程终止'
WHERE type_code = 'leave-request_leaverequeststatus' AND item_key = 'Approved';
INSERT INTO system_dict_item (type_code, item_key, value, label, value_type, tone, sort, enabled, remark)
SELECT 'leave-request_leaverequeststatus', 'Approved', 'approved', '已通过', 'string', 'success', 3, true, '流程终止'
FROM (SELECT 1 AS marker) AS seed LEFT JOIN system_dict_item AS existing ON existing.type_code = 'leave-request_leaverequeststatus' AND existing.item_key = 'Approved'
WHERE existing.id IS NULL;

UPDATE system_dict_item SET label = '已驳回', tone = 'danger', sort = 4, enabled = true, remark = '流程终止，可重新编辑后提交'
WHERE type_code = 'leave-request_leaverequeststatus' AND item_key = 'Rejected';
INSERT INTO system_dict_item (type_code, item_key, value, label, value_type, tone, sort, enabled, remark)
SELECT 'leave-request_leaverequeststatus', 'Rejected', 'rejected', '已驳回', 'string', 'danger', 4, true, '流程终止，可重新编辑后提交'
FROM (SELECT 1 AS marker) AS seed LEFT JOIN system_dict_item AS existing ON existing.type_code = 'leave-request_leaverequeststatus' AND existing.item_key = 'Rejected'
WHERE existing.id IS NULL;

UPDATE system_dict_item SET label = '已撤回', tone = 'info', sort = 5, enabled = true, remark = '员工主动撤回'
WHERE type_code = 'leave-request_leaverequeststatus' AND item_key = 'Withdrawn';
INSERT INTO system_dict_item (type_code, item_key, value, label, value_type, tone, sort, enabled, remark)
SELECT 'leave-request_leaverequeststatus', 'Withdrawn', 'withdrawn', '已撤回', 'string', 'info', 5, true, '员工主动撤回'
FROM (SELECT 1 AS marker) AS seed LEFT JOIN system_dict_item AS existing ON existing.type_code = 'leave-request_leaverequeststatus' AND existing.item_key = 'Withdrawn'
WHERE existing.id IS NULL;
-- #endregion lambo:generated

COMMIT;
