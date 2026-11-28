-- Lambo 基线迁移 000001：账号、会话、IAM、部门、岗位、字典、参数、日志、文件、分类、申请单。
-- 依据 backend/internal/system/model 与 backend/internal/business/model 的当前模型定义。
-- 全部使用 IF NOT EXISTS，可与既有的 AutoMigrate 结果共存；只建表结构与索引，不写入业务数据。
-- 注意：本机未连接 PostgreSQL 执行验证，上线前需在预发库按 deploy/README.md 流程演练。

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

-- 会话：仅持久化令牌摘要。
CREATE TABLE IF NOT EXISTS lambo_sessions (
    token_hash VARCHAR(64) PRIMARY KEY,
    account_id BIGINT NOT NULL,
    expires_at TIMESTAMPTZ NOT NULL,
    created_at TIMESTAMPTZ
);
CREATE INDEX IF NOT EXISTS idx_lambo_sessions_account_id ON lambo_sessions (account_id);
CREATE INDEX IF NOT EXISTS idx_lambo_sessions_expires_at ON lambo_sessions (expires_at);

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

CREATE TABLE IF NOT EXISTS lambo_iam_migrations (
    key VARCHAR(64) PRIMARY KEY
);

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

-- 业务分类。
CREATE TABLE IF NOT EXISTS category (
    id BIGSERIAL PRIMARY KEY,
    name VARCHAR(64) NOT NULL,
    status DOUBLE PRECISION NOT NULL,
    sort DOUBLE PRECISION NOT NULL,
    remark VARCHAR(500),
    created_at TIMESTAMPTZ,
    updated_at TIMESTAMPTZ
);
CREATE INDEX IF NOT EXISTS idx_category_name ON category (name);
CREATE INDEX IF NOT EXISTS idx_category_status ON category (status);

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
