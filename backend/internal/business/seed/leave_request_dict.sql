-- #region lambo:generated
-- Lambo 字典初始化数据 v1
-- 契约：docs/contracts/leave-request.json（v1.0.0）
-- 幂等：按类型编码与成员稳定标识去重；已存在成员只更新展示文案，不改存储值。

-- LeaveRequestStatus：申请单状态
INSERT INTO system_dict_type (code, name, enabled, remark)
VALUES ('leave-request_leaverequeststatus', '申请单状态', true, '由 Domain 契约 leave-request v1.0.0 生成')
ON CONFLICT (code) DO UPDATE SET name = EXCLUDED.name, remark = EXCLUDED.remark;

INSERT INTO system_dict_item (type_code, item_key, value, label, value_type, tone, sort, enabled, remark)
VALUES ('leave-request_leaverequeststatus', 'Draft', 'draft', '草稿', 'string', 'info', 1, true, '员工可编辑或提交')
ON CONFLICT (type_code, item_key) DO UPDATE SET label = EXCLUDED.label, tone = EXCLUDED.tone, sort = EXCLUDED.sort, enabled = EXCLUDED.enabled, remark = EXCLUDED.remark;
INSERT INTO system_dict_item (type_code, item_key, value, label, value_type, tone, sort, enabled, remark)
VALUES ('leave-request_leaverequeststatus', 'Submitted', 'submitted', '待审核', 'string', 'warning', 2, true, '等待主管处理')
ON CONFLICT (type_code, item_key) DO UPDATE SET label = EXCLUDED.label, tone = EXCLUDED.tone, sort = EXCLUDED.sort, enabled = EXCLUDED.enabled, remark = EXCLUDED.remark;
INSERT INTO system_dict_item (type_code, item_key, value, label, value_type, tone, sort, enabled, remark)
VALUES ('leave-request_leaverequeststatus', 'Approved', 'approved', '已通过', 'string', 'success', 3, true, '流程终止')
ON CONFLICT (type_code, item_key) DO UPDATE SET label = EXCLUDED.label, tone = EXCLUDED.tone, sort = EXCLUDED.sort, enabled = EXCLUDED.enabled, remark = EXCLUDED.remark;
INSERT INTO system_dict_item (type_code, item_key, value, label, value_type, tone, sort, enabled, remark)
VALUES ('leave-request_leaverequeststatus', 'Rejected', 'rejected', '已驳回', 'string', 'danger', 4, true, '流程终止，可重新编辑后提交')
ON CONFLICT (type_code, item_key) DO UPDATE SET label = EXCLUDED.label, tone = EXCLUDED.tone, sort = EXCLUDED.sort, enabled = EXCLUDED.enabled, remark = EXCLUDED.remark;
INSERT INTO system_dict_item (type_code, item_key, value, label, value_type, tone, sort, enabled, remark)
VALUES ('leave-request_leaverequeststatus', 'Withdrawn', 'withdrawn', '已撤回', 'string', 'info', 5, true, '员工主动撤回')
ON CONFLICT (type_code, item_key) DO UPDATE SET label = EXCLUDED.label, tone = EXCLUDED.tone, sort = EXCLUDED.sort, enabled = EXCLUDED.enabled, remark = EXCLUDED.remark;
-- #endregion lambo:generated
