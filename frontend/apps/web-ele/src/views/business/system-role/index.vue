<script lang="ts" setup>
import type { SystemRoleApi } from '#/api/business/system-role';

import { ref } from 'vue';

import { useAccess } from '@vben/access';
import { Page, useVbenDrawer } from '@vben/common-ui';
import { Plus } from '@vben/icons';

import {
  ElButton,
  ElMessage,
  ElMessageBox,
  ElSwitch,
  ElTag,
} from 'element-plus';

import { useBusinessGrid } from '#/adapter/vxe-table';
import {
  deleteSystemRole,
  getSystemRoleList,
  updateSystemRoleStatus,
} from '#/api/business/system-role';

import { columns, getSearchSchema, permissions, title } from './data';
import RecordForm from './form.vue';

defineOptions({ name: 'BusinessSystemRole' });

const { hasAccessByCodes } = useAccess();
const updating = ref(new Set<number>());
const deleting = ref(new Set<SystemRoleApi.ID>());
const [Drawer, drawerApi] = useVbenDrawer({
  connectedComponent: RecordForm,
  destroyOnClose: true,
});
const [Grid, gridApi] = useBusinessGrid<SystemRoleApi.Row>({
  formOptions: {
    schema: getSearchSchema(),
    submitOnChange: false,
    submitOnEnter: true,
  },

  gridOptions: {
    columns,
    height: 'auto',
    pagerConfig: { pageSize: 20 },
    rowConfig: { keyField: 'id' },
    proxyConfig: {
      ajax: {
        query: async (
          { page }: { page: { currentPage: number; pageSize: number } },
          values: Partial<SystemRoleApi.Query> = {},
        ) =>
          getSystemRoleList({
            page: page.currentPage,
            pageSize: page.pageSize,
            code: values.code === '' ? undefined : (values.code ?? undefined),
            name: values.name === '' ? undefined : (values.name ?? undefined),
            enabled: values.enabled ?? undefined,
          }),
      },
    },
  },
});

function openForm(mode: 'create' | 'detail' | 'edit', row?: SystemRoleApi.Row) {
  drawerApi.setData({ mode, id: row?.id }).open();
}

async function toggleRole(row: SystemRoleApi.Row) {
  if (updating.value.has(row.id)) return;
  const enabled = !row.enabled;
  const action = enabled ? '启用' : '停用';
  updating.value.add(row.id);
  try {
    await ElMessageBox.confirm(
      `确定${action}角色「${row.name}」吗？关联用户需要重新登录。`,
      '切换角色状态',
      { confirmButtonText: action, cancelButtonText: '取消', type: 'warning' },
    );
    await updateSystemRoleStatus(row.id, enabled);
    ElMessage.success(`角色已${action}`);
    await gridApi.query();
  } catch {
    // 取消和接口拒绝都保持原状态。
  } finally {
    updating.value.delete(row.id);
  }
}

async function onDelete(row: SystemRoleApi.Row) {
  if (deleting.value.has(row.id)) return;
  deleting.value.add(row.id);
  try {
    await ElMessageBox.confirm(`确定删除角色「${row.name}」吗？`, '确认删除', {
      confirmButtonText: '删除',
      cancelButtonText: '取消',
      type: 'warning',
    });
    await deleteSystemRole(row.id);
    ElMessage.success('删除成功');
    await gridApi.reload();
  } catch {
    // 取消无需提示；接口错误由统一请求客户端显示。
  } finally {
    deleting.value.delete(row.id);
  }
}
</script>

<template>
  <Page auto-content-height>
    <Drawer @success="gridApi.query()" />
    <Grid :table-title="title">
      <template #toolbar-tools>
        <ElButton
          v-access:code="[permissions.create]"
          type="primary"
          @click="openForm('create')"
        >
          <Plus class="mr-1 size-4" />新增角色
        </ElButton>
      </template>
      <template #status="{ row }">
        <ElSwitch
          v-if="hasAccessByCodes([permissions.update])"
          :model-value="row.enabled"
          :aria-label="row.name + '状态'"
          :loading="updating.has(row.id)"
          @change="toggleRole(row)"
        />
        <ElTag v-else size="small" :type="row.enabled ? 'success' : 'info'">{{
          row.enabled ? '启用' : '停用'
        }}</ElTag>
      </template>
      <template #actions="{ row }">
        <ElButton
          v-access:code="[permissions.query]"
          link
          type="primary"
          @click="openForm('detail', row)"
          >详情</ElButton
        >
        <ElButton
          v-access:code="[permissions.update]"
          link
          type="primary"
          @click="openForm('edit', row)"
          >编辑</ElButton
        >
        <ElButton
          v-access:code="[permissions.delete]"
          link
          type="danger"
          :loading="deleting.has(row.id)"
          @click="onDelete(row)"
          >删除</ElButton
        >
      </template>
    </Grid>
  </Page>
</template>
