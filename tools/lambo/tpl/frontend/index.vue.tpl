<script lang="ts" setup>
import type { {{.StructName}}Api } from '#/api/business/{{.Name}}';

import { ref, watch } from 'vue';

import { useAccess } from '@vben/access';
import { Page, useVbenModal } from '@vben/common-ui';
import { Plus } from '@vben/icons';

import { useMediaQuery } from '@vueuse/core';
import { ElButton, ElMessage, ElMessageBox } from 'element-plus';

import { useBusinessGrid } from '#/adapter/vxe-table';
import BusinessActions from '#/components/business-actions.vue';
import {
  batchDelete{{.StructName}},
  delete{{.StructName}},
  download{{.StructName}}Template,
  export{{.StructName}},
  get{{.StructName}}List,
  import{{.StructName}},
} from '#/api/business/{{.Name}}';

import { columns, {{if .SearchFields}}getSearchSchema, {{end}}permissions, title } from './data';
import RecordForm from './form.vue';

defineOptions({ name: 'Business{{.StructName}}' });

const { hasAccessByCodes } = useAccess();
const canSelect = hasAccessByCodes([permissions.delete]) || hasAccessByCodes([permissions.export]);
const compact = useMediaQuery('(max-width: 767px)');

// 手机端取消右侧操作列固定，保留勾选列与业务字段的可见宽度。
function visibleColumns() {
  return columns?.filter((column) => canSelect || column.type !== 'checkbox')
    .map((column) => compact.value && column.fixed === 'right' ? { ...column, fixed: undefined } : column);
}

const selected = ref<{{.StructName}}Api.ID[]>([]);
const ready = ref(false);
let appliedFilters: Omit<{{.StructName}}Api.Query, 'page' | 'pageSize'> = {};
{{if .SearchFields}}interface SearchValues {
{{range .SearchFields}}  {{.Name}}?: {{if eq .Operator "between"}}[string, string]{{else}}{{.Type}}{{end}};
{{end}}}
{{end}}
function selectionChanged() {
  selected.value = gridApi.grid.getCheckboxRecords().map((row) => row.id);
}

const deleting = ref(new Set<{{.StructName}}Api.ID>());
const [Modal, modalApi] = useVbenModal({ connectedComponent: RecordForm });
const [Grid, gridApi] = useBusinessGrid<{{.StructName}}Api.Row>({
{{if .SearchFields}}  formOptions: { schema: getSearchSchema(), submitOnChange: false, submitOnEnter: true },
{{end}}
  gridEvents: { checkboxChange: selectionChanged, checkboxAll: selectionChanged },
  gridOptions: {
    columns: visibleColumns(),
    checkboxConfig: { reserve: false },
    height: 'auto',
    pagerConfig: { pageSize: 20 },
    rowConfig: { keyField: 'id' },
    proxyConfig: {
      ajax: {
        query: async ({ page }: { page: { currentPage: number; pageSize: number } }{{if .SearchFields}}, values: SearchValues = {}{{end}}) => {
          ready.value = false;
          selected.value = [];
          await gridApi.grid?.clearCheckboxRow();
          const filters = {
{{range .SearchFields}}{{if eq .Operator "between"}}            {{.Name}}Start: values.{{.Name}}?.[0] || undefined,
            {{.Name}}End: values.{{.Name}}?.[1] || undefined,
{{else}}            {{.Name}}: {{if eq .Type "string"}}values.{{.Name}} === '' ? undefined : {{end}}values.{{.Name}} ?? undefined,
{{end}}{{end}}          };
          const result = await get{{.StructName}}List({ page: page.currentPage, pageSize: page.pageSize, ...filters });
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

function openForm(mode: 'create' | 'detail' | 'edit', row?: {{.StructName}}Api.Row) {
  modalApi.setData({ mode, id: row?.id }).open();
}

async function onDelete(row: {{.StructName}}Api.Row) {
  if (deleting.value.has(row.id)) return;
  deleting.value.add(row.id);
  try {
    await ElMessageBox.confirm('删除后无法恢复，确定删除这条记录吗？', '确认删除', {
      confirmButtonText: '删除', cancelButtonText: '取消', type: 'warning',
    });
    await delete{{.StructName}}(row.id);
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
          :remove="() => batchDelete{{.StructName}}(selected)"
          :upload="import{{.StructName}}"
          :template-file="download{{.StructName}}Template"
          :export-file="() => export{{.StructName}}(appliedFilters, selected)"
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
