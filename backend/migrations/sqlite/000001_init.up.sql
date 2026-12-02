-- 类型与字符串默认值的写法和 SQLite 驱动一致，避免自动迁移误判差异并重建表。

-- 账号：Account 与 SystemUser 共用 lambo_accounts，列取两者并集。
CREATE TABLE IF NOT EXISTS lambo_accounts (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    username TEXT NOT NULL,
    password_hash TEXT NOT NULL,
    real_name TEXT NOT NULL,
    role TEXT NOT NULL DEFAULT "",
    enabled NUMERIC NOT NULL,
    dept_id INTEGER NOT NULL DEFAULT 0,
    remark TEXT,
    created_at DATETIME,
    updated_at DATETIME
);
CREATE UNIQUE INDEX IF NOT EXISTS ux_lambo_accounts_username ON lambo_accounts (username);
CREATE INDEX IF NOT EXISTS idx_lambo_accounts_real_name ON lambo_accounts (real_name);
CREATE INDEX IF NOT EXISTS idx_lambo_accounts_dept_id ON lambo_accounts (dept_id);
CREATE INDEX IF NOT EXISTS idx_lambo_accounts_enabled ON lambo_accounts (enabled);

-- 会话：仅持久化令牌摘要。
CREATE TABLE IF NOT EXISTS lambo_sessions (
    token_hash TEXT NOT NULL PRIMARY KEY,
    account_id INTEGER NOT NULL,
    expires_at DATETIME NOT NULL,
    created_at DATETIME
);
CREATE INDEX IF NOT EXISTS idx_lambo_sessions_account_id ON lambo_sessions (account_id);
CREATE INDEX IF NOT EXISTS idx_lambo_sessions_expires_at ON lambo_sessions (expires_at);

-- IAM：角色、菜单与三张关联表。
CREATE TABLE IF NOT EXISTS system_role (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    code TEXT NOT NULL,
    name TEXT NOT NULL,
    enabled NUMERIC NOT NULL,
    data_scope TEXT NOT NULL DEFAULT "self",
    remark TEXT,
    created_at DATETIME,
    updated_at DATETIME
);
CREATE UNIQUE INDEX IF NOT EXISTS idx_system_role_code ON system_role (code);
CREATE INDEX IF NOT EXISTS idx_system_role_name ON system_role (name);
CREATE INDEX IF NOT EXISTS idx_system_role_enabled ON system_role (enabled);

CREATE TABLE IF NOT EXISTS system_menu (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    name TEXT NOT NULL,
    kind TEXT NOT NULL,
    parent_id REAL NOT NULL,
    route_name TEXT,
    path TEXT,
    component TEXT,
    permission TEXT,
    icon TEXT,
    sort REAL NOT NULL,
    enabled NUMERIC NOT NULL,
    created_at DATETIME,
    updated_at DATETIME
);
CREATE INDEX IF NOT EXISTS idx_system_menu_name ON system_menu (name);
CREATE INDEX IF NOT EXISTS idx_system_menu_kind ON system_menu (kind);
CREATE INDEX IF NOT EXISTS idx_system_menu_enabled ON system_menu (enabled);

CREATE TABLE IF NOT EXISTS lambo_account_roles (
    account_id INTEGER NOT NULL,
    role_id INTEGER NOT NULL,
    PRIMARY KEY (account_id, role_id)
);
CREATE INDEX IF NOT EXISTS idx_lambo_account_roles_role_id ON lambo_account_roles (role_id);

CREATE TABLE IF NOT EXISTS lambo_role_menus (
    role_id INTEGER NOT NULL,
    menu_id INTEGER NOT NULL,
    PRIMARY KEY (role_id, menu_id)
);
CREATE INDEX IF NOT EXISTS idx_lambo_role_menus_menu_id ON lambo_role_menus (menu_id);

CREATE TABLE IF NOT EXISTS lambo_iam_migrations (
    key TEXT NOT NULL PRIMARY KEY
);

-- 部门、岗位与数据范围关联。
CREATE TABLE IF NOT EXISTS system_dept (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    parent_id INTEGER NOT NULL DEFAULT 0,
    ancestors TEXT NOT NULL DEFAULT "0",
    name TEXT NOT NULL,
    sort INTEGER NOT NULL DEFAULT 0,
    leader TEXT,
    enabled NUMERIC NOT NULL,
    remark TEXT,
    created_at DATETIME,
    updated_at DATETIME
);
CREATE UNIQUE INDEX IF NOT EXISTS ux_system_dept_parent_name ON system_dept (parent_id, name);
CREATE INDEX IF NOT EXISTS idx_system_dept_parent_id ON system_dept (parent_id);
CREATE INDEX IF NOT EXISTS idx_system_dept_name ON system_dept (name);
CREATE INDEX IF NOT EXISTS idx_system_dept_enabled ON system_dept (enabled);

CREATE TABLE IF NOT EXISTS system_post (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    code TEXT NOT NULL,
    name TEXT NOT NULL,
    sort INTEGER NOT NULL DEFAULT 0,
    enabled NUMERIC NOT NULL,
    remark TEXT,
    created_at DATETIME,
    updated_at DATETIME
);
CREATE UNIQUE INDEX IF NOT EXISTS idx_system_post_code ON system_post (code);
CREATE INDEX IF NOT EXISTS idx_system_post_name ON system_post (name);
CREATE INDEX IF NOT EXISTS idx_system_post_enabled ON system_post (enabled);

CREATE TABLE IF NOT EXISTS system_account_posts (
    account_id INTEGER NOT NULL,
    post_id INTEGER NOT NULL,
    PRIMARY KEY (account_id, post_id)
);
CREATE INDEX IF NOT EXISTS idx_system_account_posts_post_id ON system_account_posts (post_id);

CREATE TABLE IF NOT EXISTS system_role_depts (
    role_id INTEGER NOT NULL,
    dept_id INTEGER NOT NULL,
    PRIMARY KEY (role_id, dept_id)
);
CREATE INDEX IF NOT EXISTS idx_system_role_depts_dept_id ON system_role_depts (dept_id);

-- 字典类型与成员。
CREATE TABLE IF NOT EXISTS system_dict_type (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    code TEXT NOT NULL,
    name TEXT NOT NULL,
    enabled NUMERIC NOT NULL,
    remark TEXT,
    created_at DATETIME,
    updated_at DATETIME
);
CREATE UNIQUE INDEX IF NOT EXISTS idx_system_dict_type_code ON system_dict_type (code);
CREATE INDEX IF NOT EXISTS idx_system_dict_type_name ON system_dict_type (name);
CREATE INDEX IF NOT EXISTS idx_system_dict_type_enabled ON system_dict_type (enabled);

CREATE TABLE IF NOT EXISTS system_dict_item (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    type_code TEXT NOT NULL,
    item_key TEXT NOT NULL,
    value TEXT NOT NULL,
    label TEXT NOT NULL,
    value_type TEXT NOT NULL,
    tone TEXT NOT NULL,
    sort REAL NOT NULL,
    enabled NUMERIC NOT NULL,
    remark TEXT,
    created_at DATETIME,
    updated_at DATETIME
);
CREATE UNIQUE INDEX IF NOT EXISTS uk_dict_item_key ON system_dict_item (type_code, item_key);
CREATE UNIQUE INDEX IF NOT EXISTS uk_dict_item_value ON system_dict_item (type_code, value);
CREATE INDEX IF NOT EXISTS idx_system_dict_item_enabled ON system_dict_item (enabled);

-- 参数配置：列名规避 SQL 关键字。
CREATE TABLE IF NOT EXISTS system_config (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    config_key TEXT NOT NULL,
    config_value TEXT NOT NULL,
    default_value TEXT NOT NULL,
    value_type TEXT NOT NULL,
    kind TEXT NOT NULL,
    remark TEXT,
    created_at DATETIME,
    updated_at DATETIME
);
CREATE UNIQUE INDEX IF NOT EXISTS idx_system_config_config_key ON system_config (config_key);
CREATE INDEX IF NOT EXISTS idx_system_config_kind ON system_config (kind);

-- 日志审计。
CREATE TABLE IF NOT EXISTS system_audit_log (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    request_id TEXT,
    category TEXT NOT NULL,
    actor_id INTEGER NOT NULL,
    actor_name TEXT NOT NULL,
    module TEXT NOT NULL,
    action TEXT NOT NULL,
    result TEXT NOT NULL,
    duration_ms INTEGER NOT NULL,
    summary TEXT NOT NULL,
    ip TEXT,
    created_at DATETIME
);
CREATE INDEX IF NOT EXISTS idx_system_audit_log_request_id ON system_audit_log (request_id);
CREATE INDEX IF NOT EXISTS idx_system_audit_log_category ON system_audit_log (category);
CREATE INDEX IF NOT EXISTS idx_system_audit_log_actor_id ON system_audit_log (actor_id);
CREATE INDEX IF NOT EXISTS idx_system_audit_log_module ON system_audit_log (module);
CREATE INDEX IF NOT EXISTS idx_system_audit_log_action ON system_audit_log (action);
CREATE INDEX IF NOT EXISTS idx_system_audit_log_result ON system_audit_log (result);

-- 文件元数据。
CREATE TABLE IF NOT EXISTS system_file (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    name TEXT NOT NULL,
    stored_path TEXT NOT NULL,
    extension TEXT NOT NULL,
    content_type TEXT NOT NULL,
    size INTEGER NOT NULL,
    uploader_id INTEGER NOT NULL,
    uploader_name TEXT NOT NULL,
    created_at DATETIME
);
CREATE UNIQUE INDEX IF NOT EXISTS idx_system_file_stored_path ON system_file (stored_path);
CREATE INDEX IF NOT EXISTS idx_system_file_extension ON system_file (extension);
CREATE INDEX IF NOT EXISTS idx_system_file_uploader_id ON system_file (uploader_id);

-- 业务分类。
CREATE TABLE IF NOT EXISTS category (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    name TEXT NOT NULL,
    status REAL NOT NULL,
    sort REAL NOT NULL,
    remark TEXT,
    created_at DATETIME,
    updated_at DATETIME
);
CREATE INDEX IF NOT EXISTS idx_category_name ON category (name);
CREATE INDEX IF NOT EXISTS idx_category_status ON category (status);

-- 部门申请审批（依据 docs/contracts/leave-request.json 与 LeaveRequest 模型）。
CREATE TABLE IF NOT EXISTS leave_request (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    title TEXT NOT NULL,
    days REAL NOT NULL,
    reason TEXT,
    status TEXT NOT NULL DEFAULT "draft",
    applicant_id INTEGER NOT NULL,
    dept_id INTEGER NOT NULL DEFAULT 0,
    approver_id INTEGER,
    approver_comment TEXT,
    submitted_at DATETIME,
    approved_at DATETIME,
    version INTEGER NOT NULL DEFAULT 1,
    created_at DATETIME,
    updated_at DATETIME
);
CREATE INDEX IF NOT EXISTS idx_leave_request_title ON leave_request (title);
CREATE INDEX IF NOT EXISTS idx_leave_request_status ON leave_request (status);
CREATE INDEX IF NOT EXISTS idx_leave_request_applicant_id ON leave_request (applicant_id);
CREATE INDEX IF NOT EXISTS idx_leave_request_dept_id ON leave_request (dept_id);
CREATE INDEX IF NOT EXISTS idx_leave_request_approver_id ON leave_request (approver_id);
