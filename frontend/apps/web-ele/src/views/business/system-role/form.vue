<script lang="ts" setup>
import type { MenuNode } from '#/api/business/management';
import type { SystemRoleApi } from '#/api/business/system-role';

import { computed, ref } from 'vue';

import { useVbenDrawer } from '@vben/common-ui';

import {
  ElAlert,
  ElDescriptions,
  ElDescriptionsItem,
  ElMessage,
  ElTabPane,
  ElTabs,
  ElTree,
} from 'element-plus';

import { useVbenForm } from '#/adapter/form';
import { getManagementOptions, menuTree } from '#/api/business/management';
import {
  createSystemRole,
  getSystemRole,
  updateSystemRole,
} from '#/api/business/system-role';
import { isEditConflict } from '#/api/core/user';

import { fields, fieldText, getFormSchema, title } from './data';
import PermissionTree from './permission-tree.vue';

// 此组件与页面共用一份字段定义；只读字段不进入提交体。
interface DrawerData {
  id?: SystemRoleApi.ID;
  mode: 'create' | 'detail' | 'edit';
}

const emit = defineEmits<{ success: [] }>();
const record = ref<SystemRoleApi.Row>();
const mode = ref<DrawerData['mode']>('create');
const loadError = ref(false);
const stale = ref(false);
const recordID = ref<SystemRoleApi.ID>();
const drawerTitle = computed(
  () =>
    `${mode.value === 'create' ? '新增' : mode.value === 'edit' ? '编辑' : '详情'} · ${title}`,
);
let requestSequence = 0;
let saving = false;
const grantTab = ref('execute');
const treeData = ref<MenuNode[]>([]);
const selectedMenus = ref<number[]>([]);

const delegationData = ref<MenuNode[]>([]);
const selectedDelegations = ref<number[]>([]);
const delegatedNames = computed(() =>
  flattenMenus(delegationData.value)
    .filter((item) => selectedDelegations.value.includes(item.id))
    .map((item) => item.name),
);
function flattenMenus(items: MenuNode[]): MenuNode[] {
  return items.flatMap((item) => [item, ...flattenMenus(item.children ?? [])]);
}
const grantedMenus = computed(() => {
  const ids = new Set(selectedMenus.value);
  return flattenMenus(treeData.value).filter((item) => ids.has(item.id));
});
// 执行权限与页面计数均按权限码统计，目录只参与菜单展示。
const executionCount = computed(
  () => grantedMenus.value.filter((item) => item.permission).length,
);
const detailTree = computed(() => menuTree(grantedMenus.value));

const [Form, formApi] = useVbenForm<SystemRoleApi.Payload>({
  schema: getFormSchema(),
  showDefaultActions: false,
  commonConfig: { componentProps: { class: 'w-full' } },
});

const [Drawer, drawerApi] = useVbenDrawer<DrawerData>({
  onOpenChange: async (open) => {
    const sequence = ++requestSequence;
    if (!open) return;
    const data = drawerApi.getData();
    mode.value = data?.mode ?? 'create';
    grantTab.value = 'execute';
    recordID.value = data?.id;
    record.value = undefined;
    loadError.value = false;
    stale.value = false;
    drawerApi.setState({ loading: true, showConfirmButton: false });
    try {
      const options = await getManagementOptions();
      if (sequence !== requestSequence) return;
      treeData.value = menuTree(
        options.menus.map((menu) => ({
          ...menu,
          disabled:
            !menu.enabled ||
            (!!menu.permission &&
              !(options.grantableCodes ?? options.grantedCodes).includes(
                menu.permission,
              )),
        })),
      );
      delegationData.value = menuTree(
        options.menus.map((menu) => ({
          ...menu,
          disabled:
            !menu.enabled ||
            !menu.permission ||
            !options.grantedCodes.includes(menu.permission),
        })),
      );
      selectedDelegations.value = [];
      selectedMenus.value = [];
      // 详情模式不渲染编辑表单，不能等待它挂载后再加载记录。
      if (mode.value !== 'detail') await formApi.reset();
      if (sequence !== requestSequence) return;
      if (mode.value !== 'create') {
        if (recordID.value === undefined) throw new Error('缺少记录 ID');
        const result = await getSystemRole(recordID.value);
        if (sequence !== requestSequence) return;
        record.value = result;
        selectedMenus.value = result.menuIds;
        selectedDelegations.value = result.delegableMenuIds ?? [];
        if (mode.value === 'edit') {
          await formApi.setValues({
            code: result.code,
            name: result.name,
            enabled: result.enabled,
            remark: result.remark,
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
      const payload: SystemRoleApi.Payload = {
        menuIds: selectedMenus.value,
        delegableMenuIds: selectedDelegations.value,
        code: values.code,
        name: values.name,
        enabled: values.enabled,
        remark: values.remark === '' ? undefined : (values.remark ?? undefined),
      };
      if (mode.value === 'edit') {
        if (!record.value) throw new Error('缺少角色详情');
        await updateSystemRole(record.value.id, {
          ...payload,
          version: record.value.version,
        });
      } else {
        await createSystemRole(payload);
      }
      ElMessage.success('保存成功');
      drawerApi.close();
      emit('success');
    } catch (error) {
      if (isEditConflict(error)) {
        stale.value = true;
        drawerApi.setState({ showConfirmButton: false });
      }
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
        {{ fieldText(field.name, record?.[field.name]) }}
      </ElDescriptionsItem>
      <ElDescriptionsItem label="已授权菜单">
        {{ grantedMenus.length }} 项
      </ElDescriptionsItem>
      <ElDescriptionsItem label="可委派权限">
        {{ delegatedNames.join('、') || '无' }}
      </ElDescriptionsItem>
    </ElDescriptions>
    <template v-else>
      <ElAlert
        v-if="stale"
        class="mb-4"
        title="角色信息已更新。当前输入已保留，请核对后关闭并重新打开编辑。"
        type="warning"
        :closable="false"
      />
      <ElAlert
        v-else
        class="mb-4"
        title="勾选页面只选中查询权限。「全选本页」同时选中可授权的按钮。变更授权或启停状态后，关联用户需重新登录。"
        type="info"
        :closable="false"
      />
      <Form />
      <ElTabs v-model="grantTab" class="mt-3">
        <ElTabPane :label="`执行权限 (${executionCount})`" name="execute">
          <PermissionTree
            v-model="selectedMenus"
            :nodes="treeData"
            label="执行权限"
          />
        </ElTabPane>
        <ElTabPane
          :label="`可委派权限 (${selectedDelegations.length})`"
          name="delegate"
        >
          <p class="mb-2 text-sm text-muted-foreground">
            允许该角色把选中的权限授给其管理范围内的账号。
          </p>
          <PermissionTree
            v-model="selectedDelegations"
            :nodes="delegationData"
            label="可委派权限"
          />
        </ElTabPane>
      </ElTabs>
    </template>
    <ElTree
      v-if="mode === 'detail' && !loadError"
      class="mt-4"
      :data="detailTree"
      node-key="id"
      default-expand-all
      :props="{ label: 'name', children: 'children' }"
    />
  </Drawer>
</template>
