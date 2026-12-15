import type { VbenFormSchema } from '#/adapter/form';
import type { VxeTableGridOptions } from '#/adapter/vxe-table';
import type { ConfigApi } from '#/api/business/config';

import { z } from '#/adapter/form';
import { dictOptionsApi } from '#/api/business/dict';

export const title = '参数配置';
export const permissions = {
  create: 'system:config:create',
  update: 'system:config:update',
  delete: 'system:config:delete',
  query: 'system:config:query',
};

export const optionCodes = [
  'sys.config.kind',
  'sys.config.value_type',
] as const;

export interface SelectOption {
  label: string;
  value: string;
}

export const fields = [
  { name: 'key', label: '参数键' },
  { name: 'value', label: '参数值' },
  { name: 'defaultValue', label: '默认值' },
  { name: 'valueType', label: '值类型' },
  { name: 'kind', label: '种类' },
  { name: 'remark', label: '备注' },
] as const;

const displayText: Record<string, string> = {
  string: '字符串',
  number: '数字',
  boolean: '布尔',
  json: 'JSON',
  system: '系统参数',
  public: '可下发前端参数',
};

export function fieldText(name: string, value: unknown): string {
  if (value === null || value === undefined || value === '') return '—';
  if (
    (name === 'valueType' || name === 'kind') &&
    typeof value === 'string' &&
    Object.hasOwn(displayText, value)
  ) {
    return displayText[value] ?? value;
  }
  return String(value);
}

// getFormSchema 参数表单；kind/valueType 选项由后端批量字典接口注入。
export function getFormSchema(
  isEdit: boolean,
  kindOptions: SelectOption[],
  valueTypeOptions: SelectOption[],
): VbenFormSchema[] {
  return [
    {
      fieldName: 'key',
      label: '参数键',
      component: 'Input',
      defaultValue: '',
      componentProps: {
        maxlength: 128,
        showWordLimit: true,
        disabled: isEdit,
        class: 'w-full',
      },
      rules: z
        .string({ error: '请输入参数键' })
        .trim()
        .min(1, '请输入参数键')
        .max(128),
    },
    {
      fieldName: 'value',
      label: '参数值',
      component: 'Input',
      defaultValue: '',
      componentProps: { type: 'textarea', maxlength: 2000, showWordLimit: true, class: 'w-full' },
      help: '留空时读取会回退到默认值；值类型决定校验规则',
    },
    {
      fieldName: 'defaultValue',
      label: '默认值',
      component: 'Input',
      defaultValue: '',
      componentProps: { type: 'textarea', maxlength: 2000, showWordLimit: true, class: 'w-full' },
    },
    {
      fieldName: 'valueType',
      label: '值类型',
      component: 'Select',
      defaultValue: valueTypeOptions[0]?.value,
      componentProps: { options: valueTypeOptions, class: 'w-full' },
      rules: z
        .string({ error: '请选择值类型' })
        .trim()
        .min(1, '请选择值类型'),
    },
    {
      fieldName: 'kind',
      label: '种类',
      component: 'Select',
      defaultValue: kindOptions[0]?.value,
      componentProps: { options: kindOptions, class: 'w-full' },
      help: '系统参数仅后端维护；运行密钥（DSN、密码、JWT 等）不会被下发到前端',
      rules: z
        .string({ error: '请选择种类' })
        .trim()
        .min(1, '请选择种类'),
    },
    {
      fieldName: 'remark',
      label: '备注',
      component: 'Input',
      defaultValue: '',
      componentProps: { type: 'textarea', maxlength: 500, showWordLimit: true, class: 'w-full' },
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
      fieldName: 'key',
      label: '参数键',
      component: 'Input',
      componentProps: { clearable: true },
    },
    {
      fieldName: 'prefix',
      label: '前缀',
      component: 'Input',
      componentProps: { clearable: true },
    },
    {
      fieldName: 'kind',
      label: '种类',
      component: 'ApiSelect',
      componentProps: { api: dictOptionsApi('sys.config.kind'), clearable: true },
    },
  ];
}

export const columns: VxeTableGridOptions<ConfigApi.Row>['columns'] = [
  { field: 'key', title: '参数键', minWidth: 180 },
  {
    field: 'value',
    title: '参数值',
    minWidth: 180,
    formatter: ({ cellValue }) => fieldText('value', cellValue),
  },
  {
    field: 'defaultValue',
    title: '默认值',
    minWidth: 140,
    formatter: ({ cellValue }) => fieldText('defaultValue', cellValue),
  },
  {
    field: 'valueType',
    title: '值类型',
    minWidth: 100,
    formatter: ({ cellValue }) => fieldText('valueType', cellValue),
  },
  {
    field: 'kind',
    title: '种类',
    minWidth: 150,
    formatter: ({ cellValue }) => fieldText('kind', cellValue),
  },
  {
    field: 'remark',
    title: '备注',
    minWidth: 140,
    formatter: ({ cellValue }) => fieldText('remark', cellValue),
  },
  { title: '操作', width: 200, fixed: 'right', slots: { default: 'actions' } },
];
