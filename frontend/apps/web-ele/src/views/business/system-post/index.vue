<script lang="ts" setup>
import type { SystemPostApi } from '#/api/business/system-post';

import { ref } from 'vue';

import { Page, useVbenModal } from '@vben/common-ui';
import { Plus } from '@vben/icons';

import { ElButton, ElMessage, ElMessageBox } from 'element-plus';

import { useVbenVxeGrid } from '#/adapter/vxe-table';
import {
  deleteSystemPost,
  getSystemPostList,
} from '#/api/business/system-post';

import { columns, getSearchSchema, permissions, title } from './data';
import RecordForm from './form.vue';

defineOptions({ name: 'BusinessSystemPost' });

const deleting = ref(new Set<SystemPostApi.ID>());
const [Modal, modalApi] = useVbenModal({ connectedComponent: RecordForm });
const [Grid, gridApi] = useVbenVxeGrid<SystemPostApi.Row>({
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
    toolbarConfig: { refresh: true, custom: true, zoom: true },
    proxyConfig: {
      ajax: {
        query: async (
          { page }: { page: { currentPage: number; pageSize: number } },
          values: Partial<SystemPostApi.Query> = {},
        ) =>
          getSystemPostList({
            page: page.currentPage,
            pageSize: page.pageSize,
            code: values.code === '' ? undefined : values.code || undefined,
            name: values.name === '' ? undefined : values.name || undefined,
            enabled: values.enabled ?? undefined,
          }),
      },
    },
  },
});

function openForm(mode: 'create' | 'detail' | 'edit', row?: SystemPostApi.Row) {
  modalApi.setData({ mode, id: row?.id }).open();
}

async function onDelete(row: SystemPostApi.Row) {
  if (deleting.value.has(row.id)) return;
  deleting.value.add(row.id);
  try {
    await ElMessageBox.confirm('删除后无法恢复，确定删除这条记录吗？', '确认删除', {
      confirmButtonText: '删除',
      cancelButtonText: '取消',
      type: 'warning',
    });
    await deleteSystemPost(row.id);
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
