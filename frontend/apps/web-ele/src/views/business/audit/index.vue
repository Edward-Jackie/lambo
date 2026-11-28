<script lang="ts" setup>
import type { AuditApi } from '#/api/business/audit';

import { ref } from 'vue';

import { Page, useVbenModal } from '@vben/common-ui';
import { Plus } from '@vben/icons';

import { ElButton, ElMessage, ElMessageBox } from 'element-plus';

import { useVbenVxeGrid } from '#/adapter/vxe-table';
import { deleteAuditLog, getAuditLogList } from '#/api/business/audit';

import { columns, getSearchSchema, permissions, title } from './data';
import RecordForm from './form.vue';

defineOptions({ name: 'BusinessAudit' });

const deleting = ref(new Set<AuditApi.ID>());
const [Modal, modalApi] = useVbenModal({ connectedComponent: RecordForm });
const [Grid, gridApi] = useVbenVxeGrid<AuditApi.Row>({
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
          values: Partial<AuditApi.Query> = {},
        ) =>
          getAuditLogList({
            page: page.currentPage,
            pageSize: page.pageSize,
            actorId: values.actorId ?? undefined,
            module: values.module === '' ? undefined : values.module || undefined,
            category: values.category || undefined,
            result: values.result || undefined,
            startTime: values.startTime === '' ? undefined : values.startTime || undefined,
            endTime: values.endTime === '' ? undefined : values.endTime || undefined,
          }),
      },
    },
  },
});

function openForm(mode: 'create' | 'detail', row?: AuditApi.Row) {
  modalApi.setData({ mode, id: row?.id }).open();
}

async function onDelete(row: AuditApi.Row) {
  if (deleting.value.has(row.id)) return;
  deleting.value.add(row.id);
  try {
    await ElMessageBox.confirm('删除后无法恢复，确定清理这条日志吗？', '确认清理', {
      confirmButtonText: '删除',
      cancelButtonText: '取消',
      type: 'warning',
    });
    await deleteAuditLog(row.id);
    ElMessage.success('清理成功');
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
        <ElButton v-access:code="[permissions.create]" type="primary" @click="openForm('create')">
          <Plus class="mr-1 size-4" />登记日志
        </ElButton>
      </template>
      <template #actions="{ row }">
        <ElButton v-access:code="[permissions.query]" link type="primary" @click="openForm('detail', row)">详情</ElButton>
        <ElButton v-access:code="[permissions.delete]" link type="danger" :loading="deleting.has(row.id)" @click="onDelete(row)">清理</ElButton>
      </template>
    </Grid>
  </Page>
</template>
