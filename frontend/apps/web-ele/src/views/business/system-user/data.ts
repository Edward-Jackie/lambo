// 由 Lambo 生成的起始代码，可按业务修改；再次生成遇到差异会停止。
import type { VbenFormSchema } from '#/adapter/form';
import type { VxeTableGridOptions } from '#/adapter/vxe-table';
import type { ManagementOptions } from '#/api/business/management';
import type { SystemUserApi } from '#/api/business/system-user';

import { newPasswordProps, newPasswordRule, z } from '#/adapter/form';
import { getUserOrgOptions } from '#/api/business/system-user';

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
  { name: 'roleNames', label: '所属角色' },
  { name: 'deptName', label: '所属部门' },
  { name: 'postNames', label: '所属岗位' },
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
  if (name === 'deptName' && value === '') return '未分配';
  if (value === null || value === undefined || value === '') return '—';
  const option = options[name]?.find((item) => item.value === value);
  return option?.label ?? String(value);
}

export function userLabel(
  user: Pick<SystemUserApi.Row, 'realName' | 'username'>,
) {
  return `${user.realName}（${user.username}）`;
}

function roleOptions(options: ManagementOptions, controlled: boolean) {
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

function orgOptions(items: SystemUserApi.OrgOption[]) {
  const names = new Set<string>();
  const duplicates = new Set<string>();
  for (const { name } of items) {
    if (names.has(name)) duplicates.add(name);
    names.add(name);
  }
  return items.map(({ id, name }) => ({
    label: duplicates.has(name) ? `${name}（#${id}）` : name,
    value: id,
  }));
}

export function getFormSchema(
  management: ManagementOptions,
  org: SystemUserApi.OrgOptions,
  user?: SystemUserApi.Row,
): VbenFormSchema<SystemUserApi.Payload>[] {
  const userId = user?.id;
  const controlled =
    userId === undefined || management.controlledAccountIds.includes(userId);
  const restricted =
    controlled &&
    management.grantableCodes.some(
      (code) => !management.grantedCodes.includes(code),
    );
  const depts = orgOptions(org.depts);
  const posts = orgOptions(org.posts);
  // 已停用或当前无权分配的旧归属继续回显，未修改时保留原关联。
  if (user && !depts.some((option) => option.value === user.deptId)) {
    depts.push({
      label:
        user.deptName || (user.deptId ? `原部门 #${user.deptId}` : '未分配'),
      value: user.deptId,
    });
  }
  user?.postIds.forEach((id) => {
    if (!posts.some((option) => option.value === id)) {
      posts.push({ label: `已停用岗位 #${id}`, value: id });
    }
  });
  const usernameRule = z
    .string({ error: '请输入登录账号' })
    .trim()
    .min(1, '请输入登录账号')
    .max(64, '登录账号最多 64 个字符')
    .regex(/^[a-zA-Z]/, '登录账号须以英文字母开头')
    .regex(/^[a-zA-Z0-9_-]+$/, '仅支持英文字母、数字、_ 和 -');
  const schema: VbenFormSchema<SystemUserApi.Payload>[] = [
    {
      fieldName: 'username',
      label: '登录账号',
      component: 'Input',
      defaultValue: '',
      description:
        user && !usernameRule.safeParse(user.username).success
          ? '历史登录账号不符合当前规则，请更名后保存，并通知用户使用新账号登录。'
          : '英文字母开头，可用字母、数字、_ 和 -',
      componentProps: {
        maxlength: 64,
        placeholder: '例如 zhangsan',
        showWordLimit: true,
        class: 'w-full',
      },
      rules: usernameRule,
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
      description: restricted
        ? '给本人或由你管理密码的账号分配角色时，只能授予你自己可执行的权限。'
        : undefined,
      defaultValue: [],
      componentProps: {
        multiple: true,
        filterable: true,
        options: roleOptions(management, controlled),
      },
      rules: z.array(z.number()).optional(),
    },
    {
      fieldName: 'deptId',
      label: '所属部门',
      component: 'Select',
      defaultValue: user?.deptId ?? org.defaultDeptId,
      componentProps: {
        clearable: false,
        disabled: org.depts.length === 0,
        filterable: true,
        options: depts,
        placeholder: '请选择所属部门',
      },
      rules: z.number({ error: '请选择所属部门' }),
    },
    {
      fieldName: 'postIds',
      label: '所属岗位',
      component: 'Select',
      defaultValue: [],
      componentProps: {
        clearable: true,
        multiple: true,
        filterable: true,
        options: posts,
        placeholder: '请选择岗位，可多选',
      },
      rules: z.array(z.number()).max(100, '岗位最多 100 个').optional(),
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
  // 两个筛选框同时挂载时共用一次请求，不跨页面或账号缓存。
  let pending: Promise<SystemUserApi.OrgOptions> | undefined;
  const load = async (key: 'depts' | 'posts') => {
    pending ??= getUserOrgOptions('query').finally(() => {
      pending = undefined;
    });
    return orgOptions((await pending)[key]);
  };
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
    {
      fieldName: 'deptId',
      label: '所属部门',
      component: 'ApiSelect',
      componentProps: {
        api: () => load('depts'),
        clearable: true,
        filterable: true,
        placeholder: '含下级部门',
      },
    },
    {
      fieldName: 'postId',
      label: '所属岗位',
      component: 'ApiSelect',
      componentProps: {
        api: () => load('posts'),
        clearable: true,
        filterable: true,
      },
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
  {
    field: 'deptName',
    title: '所属部门',
    minWidth: 140,
    formatter: ({ cellValue }) => fieldText('deptName', cellValue),
  },
  {
    field: 'postNames',
    title: '所属岗位',
    minWidth: 140,
    formatter: ({ cellValue }) => fieldText('postNames', cellValue),
  },
  { field: 'remark', title: '备注', minWidth: 140 },
  { title: '操作', width: 240, fixed: 'right', slots: { default: 'actions' } },
];
