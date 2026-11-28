// 手写页面定义：状态选项与回显复用契约生成的 dict.ts，动作按钮只做可见性判断，
// 后端动作接口会重新校验状态、权限、数据范围、归属与版本号。
import type { VbenFormSchema } from '#/adapter/form';
import type { VxeTableGridOptions } from '#/adapter/vxe-table';
import type { LeaveRequestApi } from '#/api/business/leave-request';

import { z } from '#/adapter/form';

import {
  activeLeaveRequestStatusOptions,
  leaveRequestStatusLabel,
} from './dict';

export const title = '部门申请审批';

export const permissions = {
  query: 'leave:request:query',
  create: 'leave:request:create',
  update: 'leave:request:update',
  submit: 'leave:request:submit',
  withdraw: 'leave:request:withdraw',
  approve: 'leave:request:approve',
  reject: 'leave:request:reject',
};

export const statusOptions = activeLeaveRequestStatusOptions.map((item) => ({
  label: item.label,
  value: item.value,
}));

export const actionNames: LeaveRequestApi.ActionName[] = [
  'submit',
  'withdraw',
  'approve',
  'reject',
];

export const actionLabels: Record<LeaveRequestApi.ActionName, string> = {
  submit: '提交',
  withdraw: '撤回',
  approve: '通过',
  reject: '驳回',
};

export const actionPermissions: Record<LeaveRequestApi.ActionName, string> = {
  submit: permissions.submit,
  withdraw: permissions.withdraw,
  approve: permissions.approve,
  reject: permissions.reject,
};

// 仅用于按钮可见性；非法状态、自审、越部门与重复处理由后端动作接口拒绝。
export const actionAvailability: Record<
  LeaveRequestApi.ActionName,
  LeaveRequestApi.Status[]
> = {
  submit: ['draft', 'rejected'],
  withdraw: ['submitted'],
  approve: ['submitted'],
  reject: ['submitted'],
};

export const editableStatuses: LeaveRequestApi.Status[] = [
  'draft',
  'rejected',
];

export const fields = [
  { name: 'title', label: '申请标题' },
  { name: 'days', label: '申请天数' },
  { name: 'reason', label: '申请事由' },
  { name: 'status', label: '状态' },
  { name: 'applicantId', label: '申请人 ID' },
  { name: 'deptId', label: '所属部门 ID' },
  { name: 'approverId', label: '审核人 ID' },
  { name: 'approverComment', label: '审核意见' },
  { name: 'submittedAt', label: '提交时间' },
  { name: 'approvedAt', label: '审核时间' },
  { name: 'version', label: '版本号' },
] as const;

export function fieldText(name: string, value: unknown) {
  if (value === null || value === undefined || value === '') return '—';
  if (name === 'status') return leaveRequestStatusLabel(String(value));
  return String(value);
}

export function getFormSchema(): VbenFormSchema<LeaveRequestApi.Payload>[] {
  return [
    {
      fieldName: 'title',
      label: '申请标题',
      component: 'Input',
      defaultValue: '',
      componentProps: { maxlength: 128, showWordLimit: true, class: 'w-full' },
      rules: z.string().trim().min(1, '请输入申请标题').max(128),
    },
    {
      fieldName: 'days',
      label: '申请天数',
      component: 'InputNumber',
      defaultValue: 1,
      componentProps: { min: 0.5, max: 365, class: 'w-full' },
      rules: z
        .number()
        .finite()
        .refine((value) => value > 0 && value <= 365, '申请天数必须为 0 到 365 之间的正数'),
    },
    {
      fieldName: 'reason',
      label: '申请事由',
      component: 'Input',
      defaultValue: '',
      componentProps: { maxlength: 500, showWordLimit: true, class: 'w-full' },
      rules: z.preprocess(
        (value) => (value === null || value === '' ? undefined : value),
        z.string().max(500).optional(),
      ),
    },
  ];
}

export function getSearchSchema(): VbenFormSchema[] {
  return [
    {
      fieldName: 'title',
      label: '申请标题',
      component: 'Input',
      componentProps: { clearable: true },
    },
    {
      fieldName: 'status',
      label: '状态',
      component: 'Select',
      componentProps: { clearable: true, options: statusOptions },
    },
    {
      fieldName: 'mine',
      label: '只看本人',
      component: 'Select',
      componentProps: {
        clearable: true,
        options: [
          { label: '是', value: true },
          { label: '否', value: false },
        ],
      },
    },
  ];
}

export const columns: VxeTableGridOptions<LeaveRequestApi.Row>['columns'] = [
  { field: 'id', title: 'ID', minWidth: 90 },
  { field: 'title', title: '申请标题', minWidth: 160 },
  { field: 'days', title: '申请天数', minWidth: 100 },
  {
    field: 'status',
    title: '状态',
    minWidth: 110,
    slots: { default: 'statusCell' },
  },
  { field: 'applicantId', title: '申请人 ID', minWidth: 110 },
  { field: 'deptId', title: '部门 ID', minWidth: 100 },
  { field: 'version', title: '版本', minWidth: 80 },
  { title: '操作', width: 340, fixed: 'right', slots: { default: 'actions' } },
];
