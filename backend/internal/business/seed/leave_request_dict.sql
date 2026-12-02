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
