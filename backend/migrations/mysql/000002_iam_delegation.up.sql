-- 可委派菜单独立存储，旧角色默认无额外授权能力。
CREATE TABLE IF NOT EXISTS lambo_role_delegable_menus (
    role_id bigint unsigned NOT NULL,
    menu_id bigint unsigned NOT NULL,
    PRIMARY KEY (role_id, menu_id),
    INDEX idx_lambo_role_delegable_menus_menu_id (menu_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin;
-- 记录管理方为账号设定现行密码时已掌握该凭据的主体，重置时替换。
CREATE TABLE IF NOT EXISTS lambo_account_credential_holders (
    account_id bigint unsigned NOT NULL,
    holder_id bigint unsigned NOT NULL,
    PRIMARY KEY (account_id, holder_id),
    INDEX idx_lambo_account_credential_holders_holder_id (holder_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin;
