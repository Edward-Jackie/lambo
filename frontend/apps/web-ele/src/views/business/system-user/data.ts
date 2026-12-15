// 由 Lambo 生成的起始代码，可按业务修改；再次生成遇到差异会停止。
import type { VbenFormSchema } from '#/adapter/form';
import type { VxeTableGridOptions } from '#/adapter/vxe-table';
import type { ManagementOptions } from '#/api/business/management';
import type { SystemUserApi } from '#/api/business/system-user';

import { newPasswordProps, newPasswordRule, z } from '#/adapter/form';

export const title = '用户管理';
export const permissions = {
  create: 'system:user:create',
  update: 'system:user:update',
  delete: 'system:user:delete',
  query: 'system:user:query',
};

export const fields = [
  { name: 'username', label: '登录账号' },
  { name: 'realName', label: '姓名' },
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

export function fieldText(name: string, value: unknown) {
  if (value === null || value === undefined || value === '') return '—';
  const option = options[name]?.find((item) => item.value === value);
  return option?.label ?? String(value);
}

export function userLabel(
  user: Pick<SystemUserApi.Row, 'realName' | 'username'>,
) {
  return `${user.realName}（${user.username}）`;
}

function roleOptions(options: ManagementOptions, userId?: SystemUserApi.ID) {
  // 新增账号或由当前操作者设置密码的账号，只能分配操作者本人可执行的权限。
  const controlled =
    userId === undefined || options.controlledAccountIds?.includes(userId);
  const granted = new Set(options.grantedCodes);
  const assignable = controlled
    ? granted
    : new Set(options.grantableCodes ?? options.grantedCodes);
  const codes = new Map(
    options.menus.map((menu) => [menu.id, menu.permission]),
  );
  function exceedsScope(ids: number[], allowed: Set<string>) {
    return ids.some((id) => {
      const code = codes.get(id);
      return !!code && !allowed.has(code);
    });
  }
  return options.roles.map((role) => ({
    label: role.name + (role.enabled ? '' : '（停用）'),
    value: role.id,
    disabled:
      exceedsScope(role.delegableMenuIds ?? [], granted) ||
      exceedsScope(role.menuIds ?? [], assignable),
  }));
}

export function getFormSchema(
  management: ManagementOptions,
  userId?: SystemUserApi.ID,
): VbenFormSchema<SystemUserApi.Payload>[] {
  const schema: VbenFormSchema<SystemUserApi.Payload>[] = [
    {
      fieldName: 'username',
      label: '登录账号',
      component: 'Input',
      defaultValue: '',
      description: '英文字母开头，可用字母、数字、_ 和 -',
      componentProps: {
        maxlength: 64,
        placeholder: '例如 zhangsan',
        showWordLimit: true,
        class: 'w-full',
      },
      rules: z
        .string({ error: '请输入登录账号' })
        .trim()
        .min(1, '请输入登录账号')
        .max(64, '登录账号最多 64 个字符')
        .regex(/^[a-zA-Z]/, '登录账号须以英文字母开头')
        .regex(/^[a-zA-Z0-9_-]+$/, '仅支持英文字母、数字、_ 和 -'),
    },
  ];
  if (userId === undefined) {
    schema.push({
      fieldName: 'password',
      label: '初始密码',
      component: 'VbenInputPassword',
      componentProps: newPasswordProps,
      rules: newPasswordRule,
    });
  }
  schema.push(
    {
      fieldName: 'realName',
      label: '姓名',
      component: 'Input',
      defaultValue: '',
      componentProps: {
        maxlength: 64,
        placeholder: '请输入姓名，不能重复',
        showWordLimit: true,
        class: 'w-full',
      },
      rules: z
        .string({ error: '请输入姓名' })
        .trim()
        .min(1, '请输入姓名')
        .max(64, '姓名最多 64 个字符'),
    },
    {
      fieldName: 'roleIds',
      label: '所属角色',
      component: 'Select',
      defaultValue: [],
      componentProps: {
        multiple: true,
        filterable: true,
        options: roleOptions(management, userId),
      },
      rules: z.array(z.number()).optional(),
    },
    {
      fieldName: 'enabled',
      label: '状态',
      component: 'Select',
      defaultValue: true,
      componentProps: {
        options: options.enabled,
        class: 'w-full',
      },
      rules: z
        .boolean({ error: '请选择状态' })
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
        maxlength: 500,
        showWordLimit: true,
        class: 'w-full',
      },
      rules: z.preprocess(
        (value) => (value === null || value === '' ? undefined : value),
        z.string().max(500).optional(),
      ),
    },
  );
  return schema;
}

export function getSearchSchema(): VbenFormSchema[] {
  return [
    {
      fieldName: 'username',
      label: '登录账号',
      component: 'Input',
      componentProps: { clearable: true },
    },
    {
      fieldName: 'realName',
      label: '姓名',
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

export const columns: VxeTableGridOptions<SystemUserApi.Row>['columns'] = [
  { field: 'id', title: 'ID', width: 70 },
  { field: 'username', title: '登录账号', minWidth: 130 },
  { field: 'realName', title: '姓名', minWidth: 150 },
  {
    field: 'enabled',
    title: '状态',
    width: 80,
    formatter: ({ cellValue }) => fieldText('enabled', cellValue),
  },
  { field: 'roleNames', title: '所属角色', minWidth: 180 },
  { field: 'remark', title: '备注', minWidth: 140 },
  { title: '操作', width: 240, fixed: 'right', slots: { default: 'actions' } },
];
