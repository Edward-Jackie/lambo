import type { VbenFormSchema } from '#/adapter/form';
import type { VxeTableGridOptions } from '#/adapter/vxe-table';
import type { SystemDeptApi } from '#/api/business/system-dept';

import { z } from '#/adapter/form';

export const title = '部门管理';
export const permissions = {
  create: 'system:dept:create',
  update: 'system:dept:update',
  delete: 'system:dept:delete',
  query: 'system:dept:query',
};

// 详情只读字段；parentId/ancestors 等由表单页单独渲染，不进入这里。
export const fields = [
  { name: 'name', label: '部门名称' },
  { name: 'sort', label: '排序' },
  { name: 'leader', label: '负责人' },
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

// parentId 默认用 InputNumber；表单页拿到部门树后替换为 TreeSelect 并注入数据。
export function getFormSchema(): VbenFormSchema[] {
  return [
    {
      fieldName: 'parentId',
      label: '上级部门',
      component: 'InputNumber',
      defaultValue: 0,
      componentProps: { class: 'w-full', min: 0 },
      rules: z.number().finite(),
    },
    {
      fieldName: 'name',
      label: '部门名称',
      component: 'Input',
      defaultValue: '',
      componentProps: {
        maxlength: 64,
        showWordLimit: true,
        class: 'w-full',
      },
      rules: z.string().trim().min(1, '请输入部门名称').max(64),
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
      fieldName: 'leader',
      label: '负责人',
      component: 'Input',
      defaultValue: '',
      componentProps: { maxlength: 64, showWordLimit: true, class: 'w-full' },
      rules: z.preprocess(
        (value) => (value === null || value === '' ? undefined : value),
        z.string().max(64).optional(),
      ),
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
      fieldName: 'name',
      label: '部门名称',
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

export const columns: VxeTableGridOptions<SystemDeptApi.Row>['columns'] = [
  { field: 'name', title: '部门名称', minWidth: 220, treeNode: true },
  {
    field: 'leader',
    title: '负责人',
    minWidth: 120,
    formatter: ({ cellValue }) => fieldText('leader', cellValue),
  },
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
  { field: 'id', title: 'ID', visible: false },
  { field: 'parentId', title: '上级部门', visible: false },
  { title: '操作', width: 200, fixed: 'right', slots: { default: 'actions' } },
];
