import type { VbenFormSchema } from '#/adapter/form';
import type { VxeTableGridOptions } from '#/adapter/vxe-table';
import type { DataScopeApi } from '#/api/business/system-datascope';

import { z } from '#/adapter/form';

export const title = '数据范围配置';
export const permissions = {
  create: 'system:datascope:create',
  update: 'system:datascope:update',
  delete: 'system:datascope:delete',
  query: 'system:datascope:query',
};

// 与 Go 侧 model.DataScopeCustom 的存储值对应，仅用于判断「该档位是否需要部门清单」；
// 五档的中文标签与说明一律由 GET /api/system/datascope-options 下发，前端不硬编码。
export const CUSTOM_SCOPE_VALUE = 'custom';

export interface SelectOption {
  label: string;
  value: number | string;
}

// 详情只读字段；dataScope 与 deptIds 由表单页按后端选项单独翻译成中文。
export const fields = [
  { name: 'roleCode', label: '角色编码' },
  { name: 'roleName', label: '角色名称' },
] as const;

// 列表无后端查询参数，关键字在前端按角色名称/编码过滤。
export function getSearchSchema(): VbenFormSchema[] {
  return [
    {
      fieldName: 'keyword',
      label: '角色',
      component: 'Input',
      componentProps: { clearable: true, placeholder: '角色名称 / 编码' },
    },
  ];
}

export function getFormSchema(
  mode: 'create' | 'detail' | 'edit',
  scopes: DataScopeApi.Option[],
  roles: DataScopeApi.Row[],
  depts: SelectOption[],
): VbenFormSchema[] {
  const schema: VbenFormSchema[] = [];

  // POST 首次创建需要 roleId；PUT 修改的角色 ID 走路径参数，故仅新增模式渲染。
  if (mode === 'create') {
    schema.push({
      fieldName: 'roleId',
      label: '角色',
      component: 'Select',
      defaultValue: undefined,
      componentProps: {
        filterable: true,
        options: roles.map((role) => ({
          label: `${role.roleName} · ${role.roleCode}`,
          value: role.roleId,
        })),
        class: 'w-full',
      },
      rules: z
        .number()
        .finite()
        .refine(
          (value) => roles.some((role) => role.roleId === value),
          '请选择有效的角色',
        ),
    });
  }

  schema.push({
    fieldName: 'dataScope',
    label: '数据范围',
    component: 'Select',
    defaultValue: undefined,
    componentProps: {
      // 选项顺序与文案全部来自后端 DataScopeOptions() 的单一真源。
      options: scopes.map((option) => ({
        label: option.label,
        value: option.value,
      })),
      class: 'w-full',
    },
    help: '档位与说明来自后端 /api/system/datascope-options',
    rules: z
      .string()
      .trim()
      .min(1, '请选择数据范围')
      .refine(
        (value) => scopes.some((option) => option.value === value),
        '请选择有效的数据范围',
      ),
  });

  schema.push({
    fieldName: 'deptIds',
    label: '自定义部门',
    component: 'Select',
    defaultValue: [],
    componentProps: {
      multiple: true,
      filterable: true,
      options: depts,
      class: 'w-full',
    },
    // 仅需要部门清单的档位展示；后端校验「非自定义范围不得携带部门」。
    dependencies: {
      show: (values: Record<string, unknown>) =>
        values.dataScope === CUSTOM_SCOPE_VALUE,
      triggerFields: ['dataScope'],
    },
    rules: z.array(z.number()),
  });

  return schema;
}

export const columns: VxeTableGridOptions<DataScopeApi.Row>['columns'] = [
  { field: 'roleCode', title: '角色编码', minWidth: 150 },
  { field: 'roleName', title: '角色名称', minWidth: 150 },
  {
    field: 'dataScope',
    title: '数据范围',
    minWidth: 140,
    slots: { default: 'scope' },
  },
  {
    field: 'deptIds',
    title: '自定义部门',
    minWidth: 220,
    slots: { default: 'depts' },
  },
  { title: '操作', width: 240, fixed: 'right', slots: { default: 'actions' } },
];
