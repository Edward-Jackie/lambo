import type { VbenFormSchema } from '#/adapter/form';
import type { VxeTableGridOptions } from '#/adapter/vxe-table';
import type { SystemPostApi } from '#/api/business/system-post';

import { z } from '#/adapter/form';

export const title = '岗位管理';
export const permissions = {
  create: 'system:post:create',
  update: 'system:post:update',
  delete: 'system:post:delete',
  query: 'system:post:query',
};

export const fields = [
  { name: 'code', label: '岗位编码' },
  { name: 'name', label: '岗位名称' },
  { name: 'sort', label: '排序' },
  { name: 'enabled', label: '状态' },
  { name: 'remark', label: '备注' },
] as const;

const options: Record<
  string,
  { label: string; value: boolean | number | string }[]
> = {
  enabled: [
    { label: '启用', value: true },
    { label: '停用', value: false },
  ],
};

export function fieldText(name: string, value: unknown): string {
  if (value === null || value === undefined || value === '') return '—';
  const option = options[name]?.find((item) => item.value === value);
  return option?.label ?? String(value);
}

export function getFormSchema(): VbenFormSchema<SystemPostApi.Payload>[] {
  return [
    {
      fieldName: 'code',
      label: '岗位编码',
      component: 'Input',
      defaultValue: '',
      componentProps: {
        maxlength: 64,
        showWordLimit: true,
        class: 'w-full',
      },
      rules: z.string().trim().min(1, '请输入岗位编码').max(64),
    },
    {
      fieldName: 'name',
      label: '岗位名称',
      component: 'Input',
      defaultValue: '',
      componentProps: {
        maxlength: 64,
        showWordLimit: true,
        class: 'w-full',
      },
      rules: z.string().trim().min(1, '请输入岗位名称').max(64),
    },
    {
      fieldName: 'sort',
      label: '排序',
      component: 'InputNumber',
      defaultValue: 0,
      componentProps: { class: 'w-full', min: 0, max: 1000000000 },
      rules: z.number().finite(),
    },
    {
      fieldName: 'enabled',
      label: '状态',
      component: 'Select',
      defaultValue: true,
      componentProps: { options: options.enabled, class: 'w-full' },
      rules: z
        .boolean()
        .refine(
          (value) => options.enabled?.some((item) => item.value === value),
          '请选择有效的状态',
        ),
    },
    {
      fieldName: 'remark',
      label: '备注',
      component: 'Input',
      defaultValue: '',
      componentProps: {
        type: 'textarea',
        maxlength: 500,
        showWordLimit: true,
        class: 'w-full',
      },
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
      fieldName: 'code',
      label: '岗位编码',
      component: 'Input',
      componentProps: { clearable: true },
    },
    {
      fieldName: 'name',
      label: '岗位名称',
      component: 'Input',
      componentProps: { clearable: true },
    },
    {
      fieldName: 'enabled',
      label: '状态',
      component: 'Select',
      componentProps: { clearable: true, options: options.enabled },
    },
  ];
}

export const columns: VxeTableGridOptions<SystemPostApi.Row>['columns'] = [
  { field: 'id', title: 'ID', width: 80 },
  { field: 'code', title: '岗位编码', minWidth: 150 },
  { field: 'name', title: '岗位名称', minWidth: 150 },
  { field: 'sort', title: '排序', width: 80 },
  {
    field: 'enabled',
    title: '状态',
    width: 90,
    formatter: ({ cellValue }) => fieldText('enabled', cellValue),
  },
  {
    field: 'remark',
    title: '备注',
    minWidth: 160,
    formatter: ({ cellValue }) => fieldText('remark', cellValue),
  },
  { title: '操作', width: 200, fixed: 'right', slots: { default: 'actions' } },
];
