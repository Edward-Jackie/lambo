<script lang="ts" setup>
import type { CategoryApi } from '#/api/business/category';

import { ref, watch } from 'vue';

import { useAccess } from '@vben/access';
import { Page, useVbenModal } from '@vben/common-ui';
import { Plus } from '@vben/icons';

import { useMediaQuery } from '@vueuse/core';
import { ElButton, ElMessage, ElMessageBox } from 'element-plus';

import { useBusinessGrid } from '#/adapter/vxe-table';
import BusinessActions from '#/components/business-actions.vue';
import {
  batchDeleteCategory,
  deleteCategory,
  downloadCategoryTemplate,
  exportCategory,
  getCategoryList,
  importCategory,
} from '#/api/business/category';

import { columns, getSearchSchema, permissions, title } from './data';
import RecordForm from './form.vue';

defineOptions({ name: 'BusinessCategory' });

const { hasAccessByCodes } = useAccess();
const canSelect = hasAccessByCodes([permissions.delete]) || hasAccessByCodes([permissions.export]);
const compact = useMediaQuery('(max-width: 767px)');

// 手机端取消右侧操作列固定，保留勾选列与业务字段的可见宽度。
function visibleColumns() {
  return columns?.filter((column) => canSelect || column.type !== 'checkbox')
    .map((column) => compact.value && column.fixed === 'right' ? { ...column, fixed: undefined } : column);
}

const selected = ref<CategoryApi.ID[]>([]);
const ready = ref(false);
let appliedFilters: Omit<CategoryApi.Query, 'page' | 'pageSize'> = {};
interface SearchValues {
  name?: string;
  status?: number;
}

function selectionChanged() {
  selected.value = gridApi.grid.getCheckboxRecords().map((row) => row.id);
}

const deleting = ref(new Set<CategoryApi.ID>());
const [Modal, modalApi] = useVbenModal({ connectedComponent: RecordForm });
const [Grid, gridApi] = useBusinessGrid<CategoryApi.Row>({
  formOptions: { schema: getSearchSchema(), submitOnChange: false, submitOnEnter: true },

  gridEvents: { checkboxChange: selectionChanged, checkboxAll: selectionChanged },
  gridOptions: {
    columns: visibleColumns(),
    checkboxConfig: { reserve: false },
    height: 'auto',
    pagerConfig: { pageSize: 20 },
    rowConfig: { keyField: 'id' },
    proxyConfig: {
      ajax: {
        query: async ({ page }: { page: { currentPage: number; pageSize: number } }, values: SearchValues = {}) => {
          ready.value = false;
          selected.value = [];
          await gridApi.grid?.clearCheckboxRow();
          const filters = {
            name: values.name === '' ? undefined : values.name ?? undefined,
            status: values.status ?? undefined,
          };
          const result = await getCategoryList({ page: page.currentPage, pageSize: page.pageSize, ...filters });
          // 导出只采用已经查询成功的筛选，避免把未提交的输入误当成列表条件。
          appliedFilters = filters;
          ready.value = true;
          return result;
        },
      },
    },
  },
});

watch(compact, () => gridApi.setGridOptions({ columns: visibleColumns() }));

function openForm(mode: 'create' | 'detail' | 'edit', row?: CategoryApi.Row) {
  modalApi.setData({ mode, id: row?.id }).open();
}

async function onDelete(row: CategoryApi.Row) {
  if (deleting.value.has(row.id)) return;
  deleting.value.add(row.id);
  try {
    await ElMessageBox.confirm('删除后无法恢复，确定删除这条记录吗？', '确认删除', {
      confirmButtonText: '删除', cancelButtonText: '取消', type: 'warning',
    });
    await deleteCategory(row.id);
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
    <Modal @success="gridApi.query()" />
    <Grid :table-title="title">
      <template #toolbar-tools>
        <BusinessActions
          :title="title"
          :compact="compact"
          :permissions="permissions"
          :ready="ready"
          :selected="selected.length"
          :remove="() => batchDeleteCategory(selected)"
          :upload="importCategory"
          :template-file="downloadCategoryTemplate"
          :export-file="() => exportCategory(appliedFilters, selected)"
          @changed="gridApi.reload()"
        />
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
  </Page>
</template>
