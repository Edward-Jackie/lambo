// 由 Lambo 生成的起始代码，可按业务修改；再次生成遇到差异会停止。
import type { VbenFormSchema } from '#/adapter/form';
import type { ManagementOptions, MenuNode } from '#/api/business/management';
import { menuTree } from '#/api/business/management';
import type { VxeTableGridOptions } from '#/adapter/vxe-table';
import type { SystemMenuApi } from '#/api/business/system-menu';

import { z } from '#/adapter/form';

export const title = '菜单管理';
export const permissions = {
  create: 'system:menu:create',
  update: 'system:menu:update',
  delete: 'system:menu:delete',
  query: 'system:menu:query',
};

export const fields = [
  { name: 'name', label: '菜单名称' },
  { name: 'kind', label: '类型' },
  { name: 'parentId', label: '上级菜单' },
  { name: 'routeName', label: '路由名称' },
  { name: 'path', label: '路由路径' },
  { name: 'component', label: '页面组件' },
  { name: 'permission', label: '权限码' },
  { name: 'icon', label: '图标' },
  { name: 'sort', label: '排序' },
  { name: 'enabled', label: '状态' },
] as const;

const options: Record<
  string,
  { label: string; value: boolean | number | string }[]
> = {
  kind: [
    { label: '目录', value: 'directory' },
    { label: '页面', value: 'page' },
    { label: '按钮', value: 'button' },
  ],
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

const kindOptions = options.kind;
const enabledOptions = options.enabled;

export function getFormSchema(
  options: ManagementOptions,
  editId?: number,
): VbenFormSchema<SystemMenuApi.Payload>[] {
  const hierarchy = menuTree(options.menus);
  const grantedCodes = new Set(options.grantedCodes);
  function parents(
    nodes: MenuNode[],
    forButton: boolean,
  ): Record<string, unknown>[] {
    return nodes
      .filter(
        (m) =>
          m.id !== editId &&
          m.kind !== 'button' &&
          (forButton || m.kind === 'directory'),
      )
      .map((m) => ({
        id: m.id,
        name: m.name,
        disabled: forButton && m.kind !== 'page',
        children: parents(m.children ?? [], forButton),
      }));
  }
  const permissionOptions = Object.entries(options.permissions).map(
    ([value, label]) => ({
      value,
      label: label + ' · ' + value,
      disabled: !grantedCodes.has(value),
    }),
  );
  return [
    {
      fieldName: 'kind',
      label: '类型',
      component: 'Select',
      componentProps: { options: kindOptions },
      rules: 'required',
    },
    {
      fieldName: 'name',
      label: '菜单名称',
      component: 'Input',
      componentProps: { maxlength: 64, showWordLimit: true },
      rules: z.string().trim().min(1, '请输入菜单名称').max(64),
    },
    {
      fieldName: 'parentId',
      label: '上级菜单',
      component: 'TreeSelect',
      defaultValue: 0,
      dependencies: {
        triggerFields: ['kind'],
        resolve: ({ values }) => {
          const forButton = values.kind === 'button';
          const validParent = (id: number) => {
            if (id === 0) return !forButton;
            return (
              options.menus.find((m) => m.id === id)?.kind ===
              (forButton ? 'page' : 'directory')
            );
          };
          return {
            rules: z
              .number()
              .refine(
                validParent,
                forButton ? '请选择所属页面' : '请选择上级目录或顶级菜单',
              ),
            componentProps: {
              data: [
                {
                  id: 0,
                  name: '顶级菜单',
                  disabled: forButton,
                  children: parents(hierarchy, forButton),
                },
              ],
              nodeKey: 'id',
              valueKey: 'id',
              defaultExpandedKeys: [0],
              checkStrictly: true,
              filterable: true,
              props: {
                label: 'name',
                value: 'id',
                children: 'children',
                disabled: 'disabled',
              },
            },
          };
        },
      },
    },
    {
      fieldName: 'routeName',
      label: '路由名称',
      component: 'Input',
      componentProps: { maxlength: 64, placeholder: '例如 BusinessReport' },
      rules: z
        .string()
        .trim()
        .regex(/^[a-zA-Z][a-zA-Z0-9_-]{0,63}$/, '请使用字母开头的路由名称'),
      dependencies: {
        triggerFields: ['kind'],
        resolve: ({ values }) => ({ if: values.kind !== 'button' }),
      },
    },
    {
      fieldName: 'path',
      label: '路由路径',
      component: 'Input',
      componentProps: { maxlength: 128, placeholder: '/business/report' },
      rules: z
        .string()
        .trim()
        .regex(
          /^\/business\/[a-zA-Z0-9/_-]+$/,
          '请输入 /business/ 下的路由路径',
        ),
      dependencies: {
        triggerFields: ['kind'],
        resolve: ({ values }) => ({ if: values.kind !== 'button' }),
      },
    },
    {
      fieldName: 'component',
      label: '页面组件',
      component: 'Select',
      rules: 'selectRequired',
      componentProps: {
        filterable: true,
        options: Object.entries(options.components).map(([value, label]) => ({
          value,
          label: label + ' · ' + value,
        })),
      },
      dependencies: {
        triggerFields: ['kind'],
        resolve: ({ values }) => ({ if: values.kind === 'page' }),
      },
    },
    {
      fieldName: 'permission',
      label: '权限码',
      component: 'Select',
      dependencies: {
        triggerFields: ['kind'],
        resolve: ({ values }) => {
          const query = values.kind === 'page';
          return {
            if: values.kind !== 'directory',
            rules: z
              .string()
              .min(1, '请选择权限码')
              .refine(
                (code) => code.endsWith(':query') === query,
                '请选择对应类型的权限码',
              ),
            componentProps: {
              filterable: true,
              options: permissionOptions.filter(
                (p) => p.value.endsWith(':query') === query,
              ),
            },
          };
        },
      },
    },
    {
      fieldName: 'icon',
      label: '图标',
      component: 'IconPicker',
      dependencies: {
        triggerFields: ['kind'],
        resolve: ({ values }) => ({ if: values.kind !== 'button' }),
      },
    },
    {
      fieldName: 'sort',
      label: '排序',
      component: 'InputNumber',
      defaultValue: 0,
      componentProps: { min: 0, precision: 0 },
      rules: z.number().int().nonnegative(),
    },
    {
      fieldName: 'enabled',
      label: '状态',
      component: 'Select',
      defaultValue: true,
      componentProps: { options: enabledOptions },
      rules: z.boolean(),
    },
  ];
}

export function getSearchSchema(): VbenFormSchema[] {
  return [
    {
      fieldName: 'name',
      label: '菜单名称',
      component: 'Input',
      componentProps: { clearable: true },
    },
    {
      fieldName: 'kind',
      label: '类型',
      component: 'Select',
      componentProps: { clearable: true, options: options.kind },
    },
    {
      fieldName: 'enabled',
      label: '状态',
      component: 'Select',
      componentProps: { clearable: true, options: options.enabled },
    },
  ];
}

export const columns: VxeTableGridOptions<SystemMenuApi.Row>['columns'] = [
  {
    field: 'name',
    title: '菜单名称',
    minWidth: 240,
    align: 'left',
    treeNode: true,
    slots: { default: 'menuName' },
  },
  { field: 'kind', title: '类型', width: 80, slots: { default: 'kind' } },
  { field: 'enabled', title: '状态', width: 76, slots: { default: 'status' } },
  { field: 'permission', title: '权限码', minWidth: 205, align: 'left' },
  { field: 'path', title: '路由路径', minWidth: 195, align: 'left' },
  { field: 'component', title: '页面组件', minWidth: 210, align: 'left' },
  { field: 'sort', title: '排序', width: 68 },
  { field: 'id', title: 'ID', visible: false },
  { field: 'routeName', title: '路由名称', visible: false },
  { title: '操作', width: 218, fixed: 'right', slots: { default: 'actions' } },
];
