-- 账号、IAM、系统与业务表的基线结构。

-- 账号：Account 与 SystemUser 共用 lambo_accounts，列取两者并集。
CREATE TABLE IF NOT EXISTS lambo_accounts (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    username VARCHAR(64) NOT NULL,
    password_hash VARCHAR(100) NOT NULL,
    real_name VARCHAR(64) NOT NULL,
    role VARCHAR(32) NOT NULL DEFAULT '',
    enabled BOOLEAN NOT NULL,
    dept_id BIGINT UNSIGNED NOT NULL DEFAULT 0,
    remark VARCHAR(500),
    created_at DATETIME(3),
    updated_at DATETIME(3),
    UNIQUE INDEX ux_lambo_accounts_username (username),
    INDEX idx_lambo_accounts_real_name (real_name),
    INDEX idx_lambo_accounts_dept_id (dept_id),
    INDEX idx_lambo_accounts_enabled (enabled)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin;

-- 会话：仅持久化令牌摘要。
CREATE TABLE IF NOT EXISTS lambo_sessions (
    token_hash VARCHAR(64) PRIMARY KEY,
    account_id BIGINT UNSIGNED NOT NULL,
    expires_at DATETIME(3) NOT NULL,
    created_at DATETIME(3),
    INDEX idx_lambo_sessions_account_id (account_id),
    INDEX idx_lambo_sessions_expires_at (expires_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin;

-- IAM：角色、菜单与三张关联表。
CREATE TABLE IF NOT EXISTS system_role (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    code VARCHAR(64) NOT NULL,
    name VARCHAR(64) NOT NULL,
    enabled BOOLEAN NOT NULL,
    data_scope VARCHAR(32) NOT NULL DEFAULT 'self',
    remark VARCHAR(500),
    created_at DATETIME(3),
    updated_at DATETIME(3),
    UNIQUE INDEX idx_system_role_code (code),
    INDEX idx_system_role_name (name),
    INDEX idx_system_role_enabled (enabled)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin;

CREATE TABLE IF NOT EXISTS system_menu (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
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
    created_at DATETIME(3),
    updated_at DATETIME(3),
    INDEX idx_system_menu_name (name),
    INDEX idx_system_menu_kind (kind),
    INDEX idx_system_menu_enabled (enabled)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin;

CREATE TABLE IF NOT EXISTS lambo_account_roles (
    account_id BIGINT UNSIGNED NOT NULL,
    role_id BIGINT UNSIGNED NOT NULL,
    PRIMARY KEY (account_id, role_id),
    INDEX idx_lambo_account_roles_role_id (role_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin;

CREATE TABLE IF NOT EXISTS lambo_role_menus (
    role_id BIGINT UNSIGNED NOT NULL,
    menu_id BIGINT UNSIGNED NOT NULL,
    PRIMARY KEY (role_id, menu_id),
    INDEX idx_lambo_role_menus_menu_id (menu_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin;

CREATE TABLE IF NOT EXISTS lambo_iam_migrations (
    `key` VARCHAR(64) PRIMARY KEY
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin;

-- 部门、岗位与数据范围关联。
CREATE TABLE IF NOT EXISTS system_dept (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    parent_id BIGINT UNSIGNED NOT NULL DEFAULT 0,
    ancestors VARCHAR(500) NOT NULL DEFAULT '0',
    name VARCHAR(64) NOT NULL,
    sort BIGINT NOT NULL DEFAULT 0,
    leader VARCHAR(64),
    enabled BOOLEAN NOT NULL,
    remark VARCHAR(500),
    created_at DATETIME(3),
    updated_at DATETIME(3),
    UNIQUE INDEX ux_system_dept_parent_name (parent_id, name),
    INDEX idx_system_dept_parent_id (parent_id),
    INDEX idx_system_dept_name (name),
    INDEX idx_system_dept_enabled (enabled)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin;

CREATE TABLE IF NOT EXISTS system_post (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    code VARCHAR(64) NOT NULL,
    name VARCHAR(64) NOT NULL,
    sort BIGINT NOT NULL DEFAULT 0,
    enabled BOOLEAN NOT NULL,
    remark VARCHAR(500),
    created_at DATETIME(3),
    updated_at DATETIME(3),
    UNIQUE INDEX idx_system_post_code (code),
    INDEX idx_system_post_name (name),
    INDEX idx_system_post_enabled (enabled)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin;

CREATE TABLE IF NOT EXISTS system_account_posts (
    account_id BIGINT UNSIGNED NOT NULL,
    post_id BIGINT UNSIGNED NOT NULL,
    PRIMARY KEY (account_id, post_id),
    INDEX idx_system_account_posts_post_id (post_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin;

CREATE TABLE IF NOT EXISTS system_role_depts (
    role_id BIGINT UNSIGNED NOT NULL,
    dept_id BIGINT UNSIGNED NOT NULL,
    PRIMARY KEY (role_id, dept_id),
    INDEX idx_system_role_depts_dept_id (dept_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin;

-- 字典类型与成员。
CREATE TABLE IF NOT EXISTS system_dict_type (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    code VARCHAR(64) NOT NULL,
    name VARCHAR(64) NOT NULL,
    enabled BOOLEAN NOT NULL,
    remark VARCHAR(500),
    created_at DATETIME(3),
    updated_at DATETIME(3),
    UNIQUE INDEX idx_system_dict_type_code (code),
    INDEX idx_system_dict_type_name (name),
    INDEX idx_system_dict_type_enabled (enabled)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin;

CREATE TABLE IF NOT EXISTS system_dict_item (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    type_code VARCHAR(64) NOT NULL,
    item_key VARCHAR(64) NOT NULL,
    value VARCHAR(128) NOT NULL,
    label VARCHAR(128) NOT NULL,
    value_type VARCHAR(16) NOT NULL,
    tone VARCHAR(16) NOT NULL,
    sort DOUBLE PRECISION NOT NULL,
    enabled BOOLEAN NOT NULL,
    remark VARCHAR(500),
    created_at DATETIME(3),
    updated_at DATETIME(3),
    UNIQUE INDEX uk_dict_item_key (type_code, item_key),
    UNIQUE INDEX uk_dict_item_value (type_code, value),
    INDEX idx_system_dict_item_enabled (enabled)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin;

-- 参数配置：列名规避 SQL 关键字。
CREATE TABLE IF NOT EXISTS system_config (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    config_key VARCHAR(128) NOT NULL,
    config_value VARCHAR(2000) NOT NULL,
    default_value VARCHAR(2000) NOT NULL,
    value_type VARCHAR(16) NOT NULL,
    kind VARCHAR(16) NOT NULL,
    remark VARCHAR(500),
    created_at DATETIME(3),
    updated_at DATETIME(3),
    UNIQUE INDEX idx_system_config_config_key (config_key),
    INDEX idx_system_config_kind (kind)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin;

-- 日志审计。
CREATE TABLE IF NOT EXISTS system_audit_log (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    request_id VARCHAR(64),
    category VARCHAR(16) NOT NULL,
    actor_id BIGINT UNSIGNED NOT NULL,
    actor_name VARCHAR(64) NOT NULL,
    module VARCHAR(64) NOT NULL,
    action VARCHAR(64) NOT NULL,
    result VARCHAR(16) NOT NULL,
    duration_ms BIGINT NOT NULL,
    summary VARCHAR(2000) NOT NULL,
    ip VARCHAR(64),
    created_at DATETIME(3),
    INDEX idx_system_audit_log_request_id (request_id),
    INDEX idx_system_audit_log_category (category),
    INDEX idx_system_audit_log_actor_id (actor_id),
    INDEX idx_system_audit_log_module (module),
    INDEX idx_system_audit_log_action (action),
    INDEX idx_system_audit_log_result (result)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin;

-- 文件元数据。
CREATE TABLE IF NOT EXISTS system_file (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    stored_path VARCHAR(512) NOT NULL,
    extension VARCHAR(16) NOT NULL,
    content_type VARCHAR(128) NOT NULL,
    size BIGINT NOT NULL,
    uploader_id BIGINT UNSIGNED NOT NULL,
    uploader_name VARCHAR(64) NOT NULL,
    created_at DATETIME(3),
    UNIQUE INDEX idx_system_file_stored_path (stored_path),
    INDEX idx_system_file_extension (extension),
    INDEX idx_system_file_uploader_id (uploader_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin;

-- 业务分类。
CREATE TABLE IF NOT EXISTS category (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    name VARCHAR(64) NOT NULL,
    status DOUBLE PRECISION NOT NULL,
    sort DOUBLE PRECISION NOT NULL,
    remark VARCHAR(500),
    created_at DATETIME(3),
    updated_at DATETIME(3),
    INDEX idx_category_name (name),
    INDEX idx_category_status (status)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin;

-- 部门申请审批（依据 docs/contracts/leave-request.json 与 LeaveRequest 模型）。
CREATE TABLE IF NOT EXISTS leave_request (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    title VARCHAR(128) NOT NULL,
    days DOUBLE PRECISION NOT NULL,
    reason VARCHAR(500),
    status VARCHAR(32) NOT NULL DEFAULT 'draft',
    applicant_id BIGINT UNSIGNED NOT NULL,
    dept_id BIGINT UNSIGNED NOT NULL DEFAULT 0,
    approver_id BIGINT UNSIGNED,
    approver_comment VARCHAR(500),
    submitted_at DATETIME(3),
    approved_at DATETIME(3),
    version BIGINT NOT NULL DEFAULT 1,
    created_at DATETIME(3),
    updated_at DATETIME(3),
    INDEX idx_leave_request_title (title),
    INDEX idx_leave_request_status (status),
    INDEX idx_leave_request_applicant_id (applicant_id),
    INDEX idx_leave_request_dept_id (dept_id),
    INDEX idx_leave_request_approver_id (approver_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin;
