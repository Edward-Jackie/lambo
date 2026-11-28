<script lang="ts" setup>
import type { SystemDeptApi } from '#/api/business/system-dept';

import { ref } from 'vue';

import { Page, useVbenModal } from '@vben/common-ui';
import { Plus } from '@vben/icons';

import { ElButton, ElMessage, ElMessageBox } from 'element-plus';

import { useVbenVxeGrid } from '#/adapter/vxe-table';
import {
  deleteSystemDept,
  getSystemDeptList,
} from '#/api/business/system-dept';

import { columns, getSearchSchema, permissions, title } from './data';
import RecordForm from './form.vue';

defineOptions({ name: 'BusinessSystemDept' });

const deleting = ref(new Set<SystemDeptApi.ID>());
const [Modal, modalApi] = useVbenModal({ connectedComponent: RecordForm });
const [Grid, gridApi] = useVbenVxeGrid<SystemDeptApi.Row>({
  formOptions: {
    schema: getSearchSchema(),
    submitOnChange: false,
    submitOnEnter: true,
  },
  gridOptions: {
    columns,
    height: 'auto',
    // GET /api/system/depts 返回全量扁平数据（{items}，无分页），用树形表格展示。
    pagerConfig: { enabled: false },
    treeConfig: {
      transform: true,
      rowField: 'id',
      parentField: 'parentId',
      expandAll: true,
    },
    rowConfig: { keyField: 'id' },
    toolbarConfig: { refresh: true, custom: true, zoom: true },
    proxyConfig: {
      ajax: {
        query: async (
          _params: unknown,
          values: Partial<SystemDeptApi.Query> = {},
        ) => {
          const { items } = await getSystemDeptList({});
          const matches = items.filter(
            (item) =>
              (!values.name || item.name.includes(values.name)) &&
              (values.enabled === undefined || item.enabled === values.enabled),
          );
          // 按条件过滤后补齐父链，避免父节点被筛掉导致树断裂（与菜单管理一致）。
          const selected = new Set(matches.map((item) => item.id));
          for (const item of matches) {
            let parent = item.parentId;
            const seen = new Set<number>();
            while (parent && !seen.has(parent)) {
              seen.add(parent);
              selected.add(parent);
              parent = items.find((dept) => dept.id === parent)?.parentId ?? 0;
            }
          }
          const result = items.filter((item) => selected.has(item.id));
          return { items: result, total: result.length };
        },
      },
    },
  },
});

function openForm(mode: 'create' | 'detail' | 'edit', row?: SystemDeptApi.Row) {
  modalApi.setData({ mode, id: row?.id }).open();
}

async function onDelete(row: SystemDeptApi.Row) {
  if (deleting.value.has(row.id)) return;
  deleting.value.add(row.id);
  try {
    await ElMessageBox.confirm('删除后无法恢复，确定删除这条记录吗？', '确认删除', {
      confirmButtonText: '删除',
      cancelButtonText: '取消',
      type: 'warning',
    });
    await deleteSystemDept(row.id);
    ElMessage.success('删除成功');
    await gridApi.reload();
  } catch {
    // 取消或接口错误由统一请求客户端显示。
  } finally {
    deleting.value.delete(row.id);
  }
}
</script>

<template>
  <Page auto-content-height>
    <Modal @success="gridApi.reload()" />
    <Grid :table-title="title">
      <template #toolbar-tools>
        <ElButton
          v-access:code="[permissions.create]"
          type="primary"
          @click="openForm('create')"
        >
          <Plus class="mr-1 size-4" />新增
        </ElButton>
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
