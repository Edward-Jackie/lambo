<script lang="ts" setup>
import type { SystemMenuApi } from '#/api/business/system-menu';

import { computed, ref } from 'vue';

import { useVbenDrawer } from '@vben/common-ui';

import {
  ElAlert,
  ElDescriptions,
  ElDescriptionsItem,
  ElMessage,
} from 'element-plus';

import { getManagementOptions } from '#/api/business/management';
import { useVbenForm } from '#/adapter/form';
import {
  createSystemMenu,
  getSystemMenu,
  updateSystemMenu,
} from '#/api/business/system-menu';

import { fields, fieldText, getFormSchema, title } from './data';

// 此组件与页面共用一份字段定义；只读字段不进入提交体。
interface DrawerData {
  id?: SystemMenuApi.ID;
  parent?: SystemMenuApi.Row;
  mode: 'create' | 'detail' | 'edit';
}

const emit = defineEmits<{ success: [] }>();
const record = ref<SystemMenuApi.Row>();
const mode = ref<DrawerData['mode']>('create');
const loadError = ref(false);
const recordID = ref<SystemMenuApi.ID>();
const menuNames = ref(new Map<number, string>());
const drawerTitle = computed(
  () =>
    `${mode.value === 'create' ? '新增' : mode.value === 'edit' ? '编辑' : '详情'} · ${title}`,
);
let requestSequence = 0;
let saving = false;

const [Form, formApi] = useVbenForm<SystemMenuApi.Payload>({
  schema: [],
  showDefaultActions: false,
  commonConfig: { componentProps: { class: 'w-full' } },
});

const [Drawer, drawerApi] = useVbenDrawer<DrawerData>({
  onOpenChange: async (open) => {
    const sequence = ++requestSequence;
    if (!open) return;
    const data = drawerApi.getData();
    mode.value = data?.mode ?? 'create';
    recordID.value = data?.id;
    record.value = undefined;
    loadError.value = false;
    drawerApi.setState({ loading: true, showConfirmButton: false });
    try {
      const options = await getManagementOptions();
      if (sequence !== requestSequence) return;
      menuNames.value = new Map(
        options.menus.map((item) => [item.id, item.name]),
      );
      if (mode.value !== 'detail') {
        formApi.setState({ schema: getFormSchema(options, recordID.value) });
        await formApi.reset();
        if (mode.value === 'create')
          await formApi.setValues({
            kind: data?.parent?.kind === 'page' ? 'button' : 'page',
            parentId: data?.parent?.id ?? 0,
            sort: 0,
            enabled: true,
          });
      }
      if (sequence !== requestSequence) return;
      if (mode.value !== 'create') {
        if (recordID.value === undefined) throw new Error('缺少记录 ID');
        const result = await getSystemMenu(recordID.value);
        if (sequence !== requestSequence) return;
        record.value = result;
        if (mode.value === 'edit') {
          await formApi.setValues({
            name: result.name,
            kind: result.kind,
            parentId: result.parentId,
            routeName: result.routeName,
            path: result.path,
            component: result.component,
            permission: result.permission,
            icon: result.icon,
            sort: result.sort,
            enabled: result.enabled,
          });
        }
      }
      if (sequence === requestSequence)
        drawerApi.setState({ showConfirmButton: mode.value !== 'detail' });
    } catch {
      if (sequence === requestSequence) loadError.value = true;
    } finally {
      if (sequence === requestSequence) drawerApi.setState({ loading: false });
    }
  },
  onConfirm: async () => {
    if (loadError.value || mode.value === 'detail' || saving) return;
    saving = true;
    drawerApi.lock();
    try {
      const { valid } = await formApi.validate();
      if (!valid) return;
      const values = await formApi.getValues();
      const payload: SystemMenuApi.Payload = {
        name: values.name,
        kind: values.kind,
        parentId: values.parentId,
        routeName:
          values.kind === 'button'
            ? undefined
            : values.routeName === ''
              ? undefined
              : (values.routeName ?? undefined),
        path:
          values.kind === 'button'
            ? undefined
            : values.path === ''
              ? undefined
              : (values.path ?? undefined),
        component:
          values.kind !== 'page'
            ? undefined
            : values.component === ''
              ? undefined
              : (values.component ?? undefined),
        permission:
          values.kind === 'directory'
            ? undefined
            : values.permission === ''
              ? undefined
              : (values.permission ?? undefined),
        icon:
          values.kind === 'button'
            ? undefined
            : values.icon === ''
              ? undefined
              : (values.icon ?? undefined),
        sort: values.sort,
        enabled: values.enabled,
      };
      if (mode.value === 'edit') {
        if (recordID.value === undefined) throw new Error('缺少记录 ID');
        await updateSystemMenu(recordID.value, payload);
      } else {
        await createSystemMenu(payload);
      }
      ElMessage.success('保存成功');
      drawerApi.close();
      emit('success');
    } catch {
      // 请求客户端已显示错误，保留表单供用户修改或重试。
    } finally {
      saving = false;
      drawerApi.unlock();
    }
  },
});
defineExpose({ drawerApi });
</script>

<template>
  <Drawer :title="drawerTitle" class="w-full sm:max-w-[640px]">
    <ElAlert
      v-if="loadError"
      title="加载失败，请关闭后重试"
      type="error"
      :closable="false"
    />
    <ElDescriptions v-else-if="mode === 'detail'" :column="1" border>
      <ElDescriptionsItem
        v-for="field in fields"
        :key="field.name"
        :label="field.label"
      >
        {{
          field.name === 'parentId'
            ? record?.parentId
              ? (menuNames.get(record.parentId) ?? record.parentId)
              : '顶级菜单'
            : fieldText(field.name, record?.[field.name])
        }}
      </ElDescriptionsItem>
    </ElDescriptions>
    <template v-else>
      <ElAlert
        class="mb-4"
        title="编辑菜单后，已登录用户需重新登录以刷新导航与按钮。新增菜单需在角色中授权。"
        type="info"
        :closable="false"
      />
      <Form />
    </template>
  </Drawer>
</template>
