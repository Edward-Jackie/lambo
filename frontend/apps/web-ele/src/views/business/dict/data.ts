import type { VbenFormSchema } from '#/adapter/form';
import type { VxeTableGridOptions } from '#/adapter/vxe-table';
import type { DictApi, DictSelectOption } from '#/api/business/dict';

import { z } from '#/adapter/form';
import { dictOptionsApi } from '#/api/business/dict';

export const title = '字典管理';
export const permissions = {
  create: 'system:dict:create',
  update: 'system:dict:update',
  delete: 'system:dict:delete',
  query: 'system:dict:query',
};

// 下拉选项统一由后端批量接口提供，此处只登记要读取的类型编码。
export const optionCodes = [
  'sys.dict.value_type',
  'sys.dict.tone',
] as const;

export type DictKind = 'item' | 'type';

export const typeFields = [
  { name: 'code', label: '类型编码' },
  { name: 'name', label: '类型名称' },
  { name: 'enabled', label: '状态' },
  { name: 'remark', label: '备注' },
] as const;

export const itemFields = [
  { name: 'typeCode', label: '所属类型' },
  { name: 'itemKey', label: '稳定标识' },
  { name: 'value', label: '存储值' },
  { name: 'label', label: '显示名称' },
  { name: 'valueType', label: '值类型' },
  { name: 'tone', label: '语义色调' },
  { name: 'sort', label: '排序' },
  { name: 'enabled', label: '状态' },
  { name: 'remark', label: '备注' },
] as const;

// 仅用于表格/详情的展示文案，不作为任何下拉选项来源。
const displayText: Record<string, string> = {
  string: '字符串',
  number: '数字',
  boolean: '布尔',
  success: '成功',
  warning: '警告',
  danger: '危险',
  info: '信息',
};

export function fieldText(name: string, value: unknown): string {
  if (value === null || value === undefined || value === '') return '—';
  if (name === 'enabled' && typeof value === 'boolean') {
    return value ? '启用' : '停用';
  }
  if (
    (name === 'valueType' || name === 'tone') &&
    typeof value === 'string' &&
    Object.hasOwn(displayText, value)
  ) {
    return displayText[value] ?? value;
  }
  return String(value);
}

// getTypeFormSchema 字典类型表单。
export function getTypeFormSchema(isEdit: boolean): VbenFormSchema[] {
  return [
    {
      fieldName: 'code',
      label: '类型编码',
      component: 'Input',
      defaultValue: '',
      componentProps: {
        maxlength: 64,
        showWordLimit: true,
        disabled: isEdit,
        class: 'w-full',
      },
      rules: z
        .string({ error: '请输入类型编码' })
        .trim()
        .min(1, '请输入类型编码')
        .max(64),
    },
    {
      fieldName: 'name',
      label: '类型名称',
      component: 'Input',
      defaultValue: '',
      componentProps: { maxlength: 64, showWordLimit: true, class: 'w-full' },
      rules: z
        .string({ error: '请输入类型名称' })
        .trim()
        .min(1, '请输入类型名称')
        .max(64),
    },
    {
      fieldName: 'enabled',
      label: '状态',
      component: 'Switch',
      defaultValue: true,
    },
    {
      fieldName: 'remark',
      label: '备注',
      component: 'Input',
      defaultValue: '',
      componentProps: {
        maxlength: 500,
        showWordLimit: true,
        type: 'textarea',
        class: 'w-full',
      },
      rules: z.preprocess(
        (value) => (value === null || value === '' ? undefined : value),
        z.string().max(500).optional(),
      ),
    },
  ];
}

// getItemFormSchema 字典项表单；valueType/tone/typeCode 选项由后端批量接口注入。
export function getItemFormSchema(
  isEdit: boolean,
  valueTypeOptions: DictSelectOption[],
  toneOptions: DictSelectOption[],
  typeOptions: DictSelectOption[],
): VbenFormSchema[] {
  return [
    {
      fieldName: 'typeCode',
      label: '所属类型',
      component: 'Select',
      defaultValue: undefined,
      componentProps: {
        options: typeOptions,
        filterable: true,
        disabled: isEdit,
        class: 'w-full',
      },
      rules: z
        .string({ error: '请选择所属类型' })
        .trim()
        .min(1, '请选择所属类型'),
    },
    {
      fieldName: 'itemKey',
      label: '稳定标识',
      component: 'Input',
      defaultValue: '',
      componentProps: {
        maxlength: 64,
        showWordLimit: true,
        disabled: isEdit,
        class: 'w-full',
      },
      rules: z
        .string({ error: '请输入稳定标识' })
        .trim()
        .min(1, '请输入稳定标识')
        .max(64),
    },
    {
      fieldName: 'value',
      label: '存储值',
      component: 'Input',
      defaultValue: '',
      componentProps: {
        maxlength: 128,
        showWordLimit: true,
        disabled: isEdit,
        class: 'w-full',
      },
      rules: z
        .string({ error: '请输入存储值' })
        .min(1, '请输入存储值')
        .max(128),
    },
    {
      fieldName: 'label',
      label: '显示名称',
      component: 'Input',
      defaultValue: '',
      componentProps: { maxlength: 128, showWordLimit: true, class: 'w-full' },
      rules: z
        .string({ error: '请输入显示名称' })
        .trim()
        .min(1, '请输入显示名称')
        .max(128),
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
      fieldName: 'tone',
      label: '语义色调',
      component: 'Select',
      defaultValue: '',
      componentProps: {
        options: toneOptions,
        clearable: true,
        class: 'w-full',
      },
      help: '仅保存语义标识，由前端决定展示样式，不保存任何 UI 库类名',
    },
    {
      fieldName: 'sort',
      label: '排序',
      component: 'InputNumber',
      defaultValue: 0,
      componentProps: { class: 'w-full' },
      rules: z.number({ error: '请输入排序' }).finite(),
    },
    {
      fieldName: 'enabled',
      label: '状态',
      component: 'Switch',
      defaultValue: true,
    },
    {
      fieldName: 'remark',
      label: '备注',
      component: 'Input',
      defaultValue: '',
      componentProps: {
        maxlength: 500,
        showWordLimit: true,
        type: 'textarea',
        class: 'w-full',
      },
      rules: z.preprocess(
        (value) => (value === null || value === '' ? undefined : value),
        z.string().max(500).optional(),
      ),
    },
  ];
}

export function getTypeSearchSchema(): VbenFormSchema[] {
  return [
    {
      fieldName: 'code',
      label: '类型编码',
      component: 'Input',
      componentProps: { clearable: true },
    },
    {
      fieldName: 'name',
      label: '类型名称',
      component: 'Input',
      componentProps: { clearable: true },
    },
  ];
}

export function getItemSearchSchema(): VbenFormSchema[] {
  return [
    {
      fieldName: 'typeCode',
      label: '所属类型',
      component: 'Input',
      componentProps: { clearable: true },
    },
    {
      fieldName: 'keyword',
      label: '关键字',
      component: 'Input',
      componentProps: { clearable: true },
    },
    {
      fieldName: 'valueType',
      label: '值类型',
      component: 'ApiSelect',
      componentProps: {
        api: dictOptionsApi('sys.dict.value_type'),
        clearable: true,
      },
    },
  ];
}

export const typeColumns: VxeTableGridOptions<DictApi.TypeRow>['columns'] = [
  { field: 'code', title: '类型编码', minWidth: 160 },
  { field: 'name', title: '类型名称', minWidth: 160 },
  {
    field: 'enabled',
    title: '状态',
    minWidth: 100,
    formatter: ({ cellValue }) => fieldText('enabled', cellValue),
  },
  {
    field: 'remark',
    title: '备注',
    minWidth: 160,
    formatter: ({ cellValue }) => fieldText('remark', cellValue),
  },
  { title: '操作', width: 260, fixed: 'right', slots: { default: 'type-actions' } },
];

export const itemColumns: VxeTableGridOptions<DictApi.ItemRow>['columns'] = [
  { field: 'typeCode', title: '所属类型', minWidth: 150 },
  { field: 'itemKey', title: '稳定标识', minWidth: 140 },
  { field: 'value', title: '存储值', minWidth: 120 },
  { field: 'label', title: '显示名称', minWidth: 140 },
  {
    field: 'valueType',
    title: '值类型',
    minWidth: 100,
    formatter: ({ cellValue }) => fieldText('valueType', cellValue),
  },
  {
    field: 'tone',
    title: '语义色调',
    minWidth: 110,
    formatter: ({ cellValue }) => fieldText('tone', cellValue),
  },
  { field: 'sort', title: '排序', minWidth: 80 },
  {
    field: 'enabled',
    title: '状态',
    minWidth: 100,
    formatter: ({ cellValue }) => fieldText('enabled', cellValue),
  },
  { title: '操作', width: 200, fixed: 'right', slots: { default: 'item-actions' } },
];
