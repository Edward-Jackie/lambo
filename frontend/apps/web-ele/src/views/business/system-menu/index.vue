<script lang="ts" setup>
import type { SystemMenuApi } from '#/api/business/system-menu';

import { ref } from 'vue';

import { Page, useVbenDrawer } from '@vben/common-ui';
import { IconifyIcon, Plus } from '@vben/icons';

import { ElButton, ElMessage, ElMessageBox, ElTag } from 'element-plus';

import { useBusinessGrid } from '#/adapter/vxe-table';
import { deleteSystemMenu } from '#/api/business/system-menu';

import { getManagementOptions } from '#/api/business/management';
import {
  columns,
  getSearchSchema,
  fieldText,
  permissions,
  title,
} from './data';
import RecordForm from './form.vue';

defineOptions({ name: 'BusinessSystemMenu' });

const expanded = ref(false);
const parentIds = ref(new Set<number>());
const filtering = ref(false);
const deleting = ref(new Set<SystemMenuApi.ID>());
const [Drawer, drawerApi] = useVbenDrawer({
  connectedComponent: RecordForm,
  destroyOnClose: true,
});
const [Grid, gridApi] = useBusinessGrid<SystemMenuApi.Row>({
  formOptions: {
    schema: getSearchSchema(),
    submitOnChange: false,
    submitOnEnter: true,
  },

  gridEvents: {
    dataChange: async () => {
      if (filtering.value || expanded.value)
        await gridApi.grid?.setAllTreeExpand(true);
      updateExpansion();
    },
    toggleTreeExpand: updateExpansion,
  },
  gridOptions: {
    columns,
    height: 'auto',
    pagerConfig: { enabled: false },
    treeConfig: {
      transform: true,
      rowField: 'id',
      parentField: 'parentId',
      reserve: true,
    },
    rowConfig: { keyField: 'id' },
    proxyConfig: {
      ajax: {
        query: async (
          _params: unknown,
          values: Partial<SystemMenuApi.Query> = {},
        ) => {
          const { menus } = await getManagementOptions();
          const byId = new Map(menus.map((item) => [item.id, item]));
          filtering.value =
            !!values.name ||
            !!values.kind ||
            typeof values.enabled === 'boolean';
          const matches = menus.filter(
            (item) =>
              (!values.name || item.name.includes(values.name)) &&
              (!values.kind || item.kind === values.kind) &&
              (typeof values.enabled !== 'boolean' ||
                item.enabled === values.enabled),
          );
          const selected = new Set(matches.map((item) => item.id));
          for (const item of matches) {
            let parent = item.parentId;
            const seen = new Set<number>();
            while (parent && !seen.has(parent)) {
              seen.add(parent);
              selected.add(parent);
              parent = byId.get(parent)?.parentId ?? 0;
            }
          }
          const items = menus
            .filter((item) => selected.has(item.id))
            .sort((a, b) => a.sort - b.sort || a.id - b.id);
          parentIds.value = new Set(
            items.map((item) => item.parentId).filter(Boolean),
          );
          return { items, total: items.length };
        },
      },
    },
  },
});

function updateExpansion() {
  const open = new Set(
    gridApi.grid?.getTreeExpandRecords().map((row) => row.id),
  );
  expanded.value =
    parentIds.value.size > 0 &&
    [...parentIds.value].every((id) => open.has(id));
}
async function toggleTree() {
  await gridApi.grid?.setAllTreeExpand(!expanded.value);
  updateExpansion();
}
function openForm(mode: 'create' | 'detail' | 'edit', row?: SystemMenuApi.Row) {
  drawerApi
    .setData({
      mode,
      id: mode === 'create' ? undefined : row?.id,
      parent: mode === 'create' ? row : undefined,
    })
    .open();
}

async function onDelete(row: SystemMenuApi.Row) {
  if (deleting.value.has(row.id)) return;
  deleting.value.add(row.id);
  try {
    await ElMessageBox.confirm(`确定删除菜单「${row.name}」吗？`, '确认删除', {
      confirmButtonText: '删除',
      cancelButtonText: '取消',
      type: 'warning',
    });
    await deleteSystemMenu(row.id);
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
        <ElButton :disabled="!parentIds.size" @click="toggleTree">{{
          expanded ? '折叠全部' : '展开全部'
        }}</ElButton>
        <ElButton
          v-access:code="[permissions.create]"
          type="primary"
          @click="openForm('create')"
        >
          <Plus class="mr-1 size-4" />新增菜单
        </ElButton>
      </template>
      <template #menuName="{ row }">
        <span class="inline-flex items-center gap-2">
          <IconifyIcon
            :icon="
              row.icon ||
              (row.kind === 'button'
                ? 'lucide:key-round'
                : row.kind === 'directory'
                  ? 'lucide:folder'
                  : 'lucide:file-text')
            "
            class="size-4 shrink-0 text-muted-foreground"
          />
          <span>{{ row.name }}</span>
        </span>
      </template>
      <template #kind="{ row }">
        <ElTag
          size="small"
          effect="light"
          :type="
            row.kind === 'directory'
              ? 'primary'
              : row.kind === 'button'
                ? 'warning'
                : 'info'
          "
          >{{ fieldText('kind', row.kind) }}</ElTag
        >
      </template>
      <template #status="{ row }">
        <ElTag
          size="small"
          effect="light"
          :type="row.enabled ? 'success' : 'info'"
          >{{ row.enabled ? '启用' : '停用' }}</ElTag
        >
      </template>
      <template #actions="{ row }">
        <ElButton
          v-if="row.kind !== 'button'"
          v-access:code="[permissions.create]"
          link
          type="primary"
          @click="openForm('create', row)"
          >新增下级</ElButton
        >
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
