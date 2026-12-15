import type { VbenFormSchema } from '#/adapter/form';
import type { VxeTableGridOptions } from '#/adapter/vxe-table';
import type { AuditApi } from '#/api/business/audit';

import { z } from '#/adapter/form';
import { dictOptionsApi } from '#/api/business/dict';

export const title = '日志审计';
export const permissions = {
  create: 'system:audit:create',
  delete: 'system:audit:delete',
  query: 'system:audit:query',
};

export const optionCodes = [
  'sys.audit.category',
  'sys.audit.result',
] as const;

export interface SelectOption {
  label: string;
  value: string;
}

export const fields = [
  { name: 'requestId', label: '请求 ID' },
  { name: 'category', label: '类别' },
  { name: 'actorName', label: '操作者' },
  { name: 'module', label: '模块' },
  { name: 'action', label: '动作' },
  { name: 'result', label: '结果' },
  { name: 'durationMs', label: '耗时(ms)' },
  { name: 'ip', label: '来源 IP' },
  { name: 'summary', label: '摘要' },
  { name: 'createdAt', label: '时间' },
] as const;

const displayText: Record<string, string> = {
  login: '登录日志',
  operation: '操作日志',
  success: '成功',
  failure: '失败',
};

export function fieldText(name: string, value: unknown): string {
  if (value === null || value === undefined || value === '') return '—';
  if (
    (name === 'category' || name === 'result') &&
    typeof value === 'string' &&
    Object.hasOwn(displayText, value)
  ) {
    return displayText[value] ?? value;
  }
  return String(value);
}

// getFormSchema 登记日志；category/result 选项由后端批量字典接口注入。
export function getFormSchema(
  categoryOptions: SelectOption[],
  resultOptions: SelectOption[],
): VbenFormSchema[] {
  return [
    {
      fieldName: 'category',
      label: '类别',
      component: 'Select',
      defaultValue: categoryOptions[0]?.value,
      componentProps: { options: categoryOptions, class: 'w-full' },
      rules: z
        .string({ error: '请选择类别' })
        .trim()
        .min(1, '请选择类别'),
    },
    {
      fieldName: 'module',
      label: '模块',
      component: 'Input',
      defaultValue: '',
      componentProps: { maxlength: 64, showWordLimit: true, class: 'w-full' },
      rules: z
        .string({ error: '请输入模块' })
        .trim()
        .min(1, '请输入模块')
        .max(64),
    },
    {
      fieldName: 'action',
      label: '动作',
      component: 'Input',
      defaultValue: '',
      componentProps: { maxlength: 64, showWordLimit: true, class: 'w-full' },
      rules: z
        .string({ error: '请输入动作' })
        .trim()
        .min(1, '请输入动作')
        .max(64),
    },
    {
      fieldName: 'result',
      label: '结果',
      component: 'Select',
      defaultValue: resultOptions[0]?.value,
      componentProps: { options: resultOptions, class: 'w-full' },
      rules: z
        .string({ error: '请选择结果' })
        .trim()
        .min(1, '请选择结果'),
    },
    {
      fieldName: 'durationMs',
      label: '耗时(ms)',
      component: 'InputNumber',
      defaultValue: 0,
      componentProps: { min: 0, class: 'w-full' },
      rules: z.number({ error: '请输入耗时' }).finite(),
    },
    {
      fieldName: 'summary',
      label: '摘要',
      component: 'Input',
      defaultValue: '',
      componentProps: { type: 'textarea', maxlength: 2000, showWordLimit: true, class: 'w-full' },
      help: '密码、令牌、手机号等敏感内容在写入前自动脱敏',
    },
  ];
}

export function getSearchSchema(): VbenFormSchema[] {
  return [
    {
      fieldName: 'actorId',
      label: '操作者 ID',
      component: 'InputNumber',
      componentProps: { min: 1, clearable: true },
    },
    {
      fieldName: 'module',
      label: '模块',
      component: 'Input',
      componentProps: { clearable: true },
    },
    {
      fieldName: 'category',
      label: '类别',
      component: 'ApiSelect',
      componentProps: { api: dictOptionsApi('sys.audit.category'), clearable: true },
    },
    {
      fieldName: 'result',
      label: '结果',
      component: 'ApiSelect',
      componentProps: { api: dictOptionsApi('sys.audit.result'), clearable: true },
    },
    {
      fieldName: 'startTime',
      label: '开始时间',
      component: 'Input',
      componentProps: { clearable: true, placeholder: '2026-01-01T00:00:00Z' },
    },
    {
      fieldName: 'endTime',
      label: '结束时间',
      component: 'Input',
      componentProps: { clearable: true, placeholder: '2026-01-02T00:00:00Z' },
    },
  ];
}

export const columns: VxeTableGridOptions<AuditApi.Row>['columns'] = [
  { field: 'requestId', title: '请求 ID', minWidth: 140 },
  {
    field: 'category',
    title: '类别',
    minWidth: 110,
    formatter: ({ cellValue }) => fieldText('category', cellValue),
  },
  { field: 'actorName', title: '操作者', minWidth: 120 },
  { field: 'module', title: '模块', minWidth: 120 },
  { field: 'action', title: '动作', minWidth: 120 },
  {
    field: 'result',
    title: '结果',
    minWidth: 90,
    formatter: ({ cellValue }) => fieldText('result', cellValue),
  },
  { field: 'durationMs', title: '耗时(ms)', minWidth: 100 },
  { field: 'ip', title: '来源 IP', minWidth: 130 },
  {
    field: 'summary',
    title: '摘要',
    minWidth: 220,
    formatter: ({ cellValue }) => fieldText('summary', cellValue),
  },
  { field: 'createdAt', title: '时间', minWidth: 170 },
  { title: '操作', width: 160, fixed: 'right', slots: { default: 'actions' } },
];
