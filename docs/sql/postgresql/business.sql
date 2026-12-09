-- Lambo 业务模块 SQL（PostgreSQL）：表结构与契约字典
--
-- 表的范围以 backend/internal/business/model 的 TableName 为准。
-- 契约字典写入系统模块的字典表，因此必须在 system.sql 之后执行。
--
-- 由 tools/sql/build_init_sql.py 从 backend/migrations 的建表语句和 backend/internal 下的种子文件原样拼接，
-- 请勿手工修改；新增迁移版本、表或种子后重新运行该脚本。
-- 全部语句可重复执行，已存在的表、索引、角色、菜单和字典成员保持不变。
-- 单独执行时使用
--   psql -X -v ON_ERROR_STOP=1 -1 -d <数据库名> -f docs/sql/postgresql/business.sql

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
