<script lang="ts" setup>
import type { ConfigApi } from '#/api/business/config';

import { ref } from 'vue';

import { Page, useVbenModal } from '@vben/common-ui';
import { Plus } from '@vben/icons';

import { ElButton, ElInput, ElMessage, ElMessageBox } from 'element-plus';

import { useBusinessGrid } from '#/adapter/vxe-table';
import {
  deleteConfig,
  getConfigByKey,
  getConfigByPrefix,
  getConfigList,
  getPublicConfig,
} from '#/api/business/config';

import { columns, getSearchSchema, permissions, title } from './data';
import RecordForm from './form.vue';

defineOptions({ name: 'BusinessConfig' });

const deleting = ref(new Set<ConfigApi.ID>());
const [Modal, modalApi] = useVbenModal({ connectedComponent: RecordForm });
const [Grid, gridApi] = useBusinessGrid<ConfigApi.Row>({
  formOptions: { schema: getSearchSchema(), submitOnChange: false, submitOnEnter: true },
  gridOptions: {
    columns,
    height: 'auto',
    pagerConfig: { pageSize: 20 },
    rowConfig: { keyField: 'id' },
    proxyConfig: {
      ajax: {
        query: async (
          { page }: { page: { currentPage: number; pageSize: number } },
          values: Partial<ConfigApi.Query> = {},
        ) =>
          getConfigList({
            page: page.currentPage,
            pageSize: page.pageSize,
            key: values.key === '' ? undefined : values.key || undefined,
            prefix: values.prefix === '' ? undefined : values.prefix || undefined,
            kind: values.kind || undefined,
          }),
      },
    },
  },
});

function openForm(mode: 'create' | 'detail' | 'edit', row?: ConfigApi.Row) {
  modalApi.setData({ mode, id: row?.id }).open();
}

async function onDelete(row: ConfigApi.Row) {
  if (deleting.value.has(row.id)) return;
  deleting.value.add(row.id);
  try {
    await ElMessageBox.confirm('删除后无法恢复，确定删除这条记录吗？', '确认删除', {
      confirmButtonText: '删除',
      cancelButtonText: '取消',
      type: 'warning',
    });
    await deleteConfig(row.id);
    ElMessage.success('删除成功');
    await gridApi.reload();
  } catch {
    // 取消或接口错误由统一请求客户端显示。
  } finally {
    deleting.value.delete(row.id);
  }
}

// 读取调试区：验证按 key、按前缀、可下发接口（密钥被后端强制剔除）。
const lookupKey = ref('');
const lookupPrefix = ref('');
const lookupResult = ref('');
const lookupLoading = ref(false);

async function runLookup(kind: 'key' | 'prefix' | 'public') {
  lookupLoading.value = true;
  try {
    if (kind === 'key') {
      lookupResult.value = JSON.stringify(await getConfigByKey(lookupKey.value.trim()), null, 2);
    } else if (kind === 'prefix') {
      lookupResult.value = JSON.stringify(await getConfigByPrefix(lookupPrefix.value.trim()), null, 2);
    } else {
      lookupResult.value = JSON.stringify(await getPublicConfig(lookupPrefix.value.trim() || undefined), null, 2);
    }
  } catch {
    lookupResult.value = '';
  } finally {
    lookupLoading.value = false;
  }
}
</script>

<template>
  <Page auto-content-height>
    <Modal @success="gridApi.query()" />
    <div class="h-[62%] min-h-72">
      <Grid :table-title="title">
        <template #toolbar-tools>
          <ElButton v-access:code="[permissions.create]" type="primary" @click="openForm('create')">
            <Plus class="mr-1 size-4" />新增
          </ElButton>
        </template>
        <template #actions="{ row }">
          <ElButton v-access:code="[permissions.query]" link type="primary" @click="openForm('detail', row)">详情</ElButton>
          <ElButton v-access:code="[permissions.update]" link type="primary" @click="openForm('edit', row)">编辑</ElButton>
          <ElButton v-access:code="[permissions.delete]" link type="danger" :loading="deleting.has(row.id)" @click="onDelete(row)">删除</ElButton>
        </template>
      </Grid>
    </div>

    <div class="mt-3 rounded-md bg-card p-4">
      <div class="mb-2 font-medium">读取验证（按 key / 按前缀 / 可下发参数）</div>
      <div class="flex flex-wrap items-center gap-2">
        <ElInput v-model="lookupKey" class="w-56" placeholder="参数键，精确读取" />
        <ElInput v-model="lookupPrefix" class="w-56" placeholder="前缀，批量读取" />
        <ElButton v-access:code="[permissions.query]" :loading="lookupLoading" @click="runLookup('key')">按 key</ElButton>
        <ElButton v-access:code="[permissions.query]" :loading="lookupLoading" @click="runLookup('prefix')">按前缀</ElButton>
        <ElButton v-access:code="[permissions.query]" :loading="lookupLoading" @click="runLookup('public')">可下发参数</ElButton>
      </div>
      <pre v-if="lookupResult" class="mt-2 max-h-40 overflow-auto rounded bg-muted p-2 text-xs">{{ lookupResult }}</pre>
      <div v-else class="mt-2 text-sm text-muted-foreground">可下发接口不会返回任何运行密钥</div>
    </div>
  </Page>
</template>
