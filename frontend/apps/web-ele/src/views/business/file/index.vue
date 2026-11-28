<script lang="ts" setup>
import type { FileApi } from '#/api/business/file';

import { ref } from 'vue';

import { Page, useVbenModal } from '@vben/common-ui';
import { Plus } from '@vben/icons';

import { ElButton, ElMessage, ElMessageBox } from 'element-plus';

import { useVbenVxeGrid } from '#/adapter/vxe-table';
import { deleteFile, downloadFile, getFileList, saveBlob } from '#/api/business/file';

import { columns, getSearchSchema, permissions, title } from './data';
import RecordForm from './form.vue';

defineOptions({ name: 'BusinessFile' });

const deleting = ref(new Set<FileApi.ID>());
const downloading = ref(new Set<FileApi.ID>());
const [Modal, modalApi] = useVbenModal({ connectedComponent: RecordForm });
const [Grid, gridApi] = useVbenVxeGrid<FileApi.Row>({
  formOptions: { schema: getSearchSchema(), submitOnChange: false, submitOnEnter: true },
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
          values: Partial<FileApi.Query> = {},
        ) =>
          getFileList({
            page: page.currentPage,
            pageSize: page.pageSize,
            name: values.name === '' ? undefined : values.name || undefined,
            extension: values.extension === '' ? undefined : values.extension || undefined,
          }),
      },
    },
  },
});

function openForm(mode: 'detail' | 'upload', row?: FileApi.Row) {
  modalApi.setData({ mode, id: row?.id }).open();
}

async function onDownload(row: FileApi.Row) {
  if (downloading.value.has(row.id)) return;
  downloading.value.add(row.id);
  try {
    const blob = await downloadFile(row.id);
    saveBlob(blob, row.name);
  } catch {
    // 请求客户端已显示错误。
  } finally {
    downloading.value.delete(row.id);
  }
}

async function onDelete(row: FileApi.Row) {
  if (deleting.value.has(row.id)) return;
  deleting.value.add(row.id);
  try {
    await ElMessageBox.confirm('删除后无法恢复，确定删除这个文件吗？', '确认删除', {
      confirmButtonText: '删除',
      cancelButtonText: '取消',
      type: 'warning',
    });
    await deleteFile(row.id);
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
    <Modal @success="gridApi.query()" />
    <Grid :table-title="title">
      <template #toolbar-tools>
        <ElButton v-access:code="[permissions.upload]" type="primary" @click="openForm('upload')">
          <Plus class="mr-1 size-4" />上传文件
        </ElButton>
      </template>
      <template #actions="{ row }">
        <ElButton v-access:code="[permissions.query]" link type="primary" @click="openForm('detail', row)">详情</ElButton>
        <ElButton v-access:code="[permissions.download]" link type="primary" :loading="downloading.has(row.id)" @click="onDownload(row)">下载</ElButton>
        <ElButton v-access:code="[permissions.delete]" link type="danger" :loading="deleting.has(row.id)" @click="onDelete(row)">删除</ElButton>
      </template>
    </Grid>
  </Page>
</template>
