// #region lambo:generated
// 由 Lambo 契约生成；选项、查询筛选与详情回显复用同一份定义。生成区外可追加手写逻辑。
// 契约：docs/contracts/leave-request.json（v1.0.0）

export type LeaveRequestStatus = "draft" | "submitted" | "approved" | "rejected" | "withdrawn";

export interface LeaveRequestStatusOption {
  value: string;
  label: string;
  description?: string;
  tone?: string;
  disabled?: boolean;
  sort?: number;
}

export const LeaveRequestStatusOptions: LeaveRequestStatusOption[] = [
  { value: "draft", label: "草稿", description: "员工可编辑或提交", tone: "info", disabled: false, sort: 1 },
  { value: "submitted", label: "待审核", description: "等待主管处理", tone: "warning", disabled: false, sort: 2 },
  { value: "approved", label: "已通过", description: "流程终止", tone: "success", disabled: false, sort: 3 },
  { value: "rejected", label: "已驳回", description: "流程终止，可重新编辑后提交", tone: "danger", disabled: false, sort: 4 },
  { value: "withdrawn", label: "已撤回", description: "员工主动撤回", tone: "info", disabled: false, sort: 5 },
];

export const activeLeaveRequestStatusOptions = LeaveRequestStatusOptions.filter((item) => !item.disabled);

export function leaveRequestStatusLabel(
  value: string | null | undefined,
): string {
  if (value === null || value === undefined || value === '') return '—';
  const found = LeaveRequestStatusOptions.find((item) => item.value === value);
  if (!found) return '未知（' + String(value) + '）';
  return found.disabled ? found.label + '（已停用）' : found.label;
}

export function leaveRequestStatusTone(
  value: string | null | undefined,
): string {
  if (value === null || value === undefined || value === '') return 'info';
  const found = LeaveRequestStatusOptions.find((item) => item.value === value);
  return found?.tone ?? 'danger';
}

export function isKnownLeaveRequestStatus(value: string): boolean {
  return LeaveRequestStatusOptions.some((item) => item.value === value);
}

export interface ActionSpec {
  name: string;
  from: string[];
  to: string;
  permission: string;
  guard: string;
  scope: string;
}

export const actionSpecs: ActionSpec[] = [
  { name: "submit", from: ["Draft", "Rejected"], to: "Submitted", permission: "leave:request:submit", guard: "仅申请人本人可提交，标题与天数已校验，状态为草稿或已驳回", scope: "owner" },
  { name: "withdraw", from: ["Submitted"], to: "Withdrawn", permission: "leave:request:withdraw", guard: "仅申请人本人可撤回待审申请", scope: "owner" },
  { name: "approve", from: ["Submitted"], to: "Approved", permission: "leave:request:approve", guard: "主管角色、数据范围覆盖本部门及以下、禁止自审", scope: "deptAndChild" },
  { name: "reject", from: ["Submitted"], to: "Rejected", permission: "leave:request:reject", guard: "主管角色、数据范围覆盖本部门及以下、禁止自审、需填写驳回意见", scope: "deptAndChild" },
];
// #endregion lambo:generated
