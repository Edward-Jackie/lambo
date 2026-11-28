<script lang="ts" setup>
import type { DataScopeApi } from '#/api/business/system-datascope';
import type { SelectOption } from './data';

import { computed, onMounted, ref } from 'vue';

import { Page, useVbenModal } from '@vben/common-ui';
import { Plus } from '@vben/icons';

import { ElButton, ElMessage, ElMessageBox } from 'element-plus';

import { useVbenVxeGrid } from '#/adapter/vxe-table';
import { getSystemDeptList } from '#/api/business/system-dept';
import {
  getDataScopeConfigs,
  getDataScopeOptions,
  getCurrentDataScope,
  resetDataScopeConfig,
} from '#/api/business/system-datascope';

import { columns, getSearchSchema, permissions, title } from './data';
import RecordForm from './form.vue';

defineOptions({ name: 'BusinessSystemDataScope' });

const roleRows = ref<DataScopeApi.Row[]>([]);
const scopeOptions = ref<DataScopeApi.Option[]>([]);
const deptOptions = ref<SelectOption[]>([]);
const current = ref<DataScopeApi.Current>();
const resetting = ref(new Set<DataScopeApi.ID>());

const [Modal, modalApi] = useVbenModal({ connectedComponent: RecordForm });
const [Grid, gridApi] = useVbenVxeGrid<DataScopeApi.Row>({
  formOptions: {
    schema: getSearchSchema(),
    submitOnChange: false,
    submitOnEnter: true,
  },
  gridOptions: {
    columns,
    height: 'auto',
    // GET /api/system/datascopes 返回所有角色的配置投影（裸数组，无分页）。
    pagerConfig: { enabled: false },
    rowConfig: { keyField: 'roleId' },
    toolbarConfig: { refresh: true, custom: true, zoom: true },
    proxyConfig: {
      ajax: {
        query: async (
          _params: unknown,
          values: Record<string, unknown> = {},
        ) => {
          const items = await getDataScopeConfigs();
          roleRows.value = items;
          const keyword =
            typeof values.keyword === 'string' ? values.keyword.trim() : '';
          const result = keyword
            ? items.filter(
                (item) =>
                  item.roleName.includes(keyword) ||
                  item.roleCode.includes(keyword),
              )
            : items;
          return { items: result, total: result.length };
        },
      },
    },
  },
});

onMounted(async () => {
  // 五档选项与当前账号快照都只需 system:datascope:query；部门列表来自
  // /api/system/depts（需要 system:dept:query），缺失时降级为显示部门 ID，
  // 不影响配置列表与其它档位的设置。
  const [scopes, depts, snapshot] = await Promise.allSettled([
    getDataScopeOptions(),
    getSystemDeptList({}),
    getCurrentDataScope(),
  ]);
  if (scopes.status === 'fulfilled') scopeOptions.value = scopes.value;
  if (depts.status === 'fulfilled') {
    deptOptions.value = depts.value.items.map((dept) => ({
      label: dept.name,
      value: dept.id,
    }));
  }
  if (snapshot.status === 'fulfilled') current.value = snapshot.value;
});

function scopeLabel(value: unknown): string {
  if (value === null || value === undefined || value === '') return '—';
  return (
    scopeOptions.value.find((option) => option.value === value)?.label ??
    String(value)
  );
}
function deptNames(value: unknown): string {
  const ids = Array.isArray(value) ? (value as number[]) : [];
  if (ids.length === 0) return '—';
  return ids
    .map(
      (id) =>
        deptOptions.value.find((option) => option.value === id)?.label ??
        `#${id}`,
    )
    .join('、');
}
const currentText = computed(() => {
  const snapshot = current.value;
  if (!snapshot) return '当前账号范围快照未加载（可能缺少查询权限）';
  return `${snapshot.dataScopeName}（${snapshot.dataScope}）· 归属部门 ${snapshot.deptId || '未分配'} · 自定义部门 ${snapshot.customDeptIds.length} 个`;
});

function openForm(mode: 'create' | 'detail' | 'edit', row?: DataScopeApi.Row) {
  modalApi
    .setData({
      mode,
      id: row?.roleId,
      roles: roleRows.value,
      deptOptions: deptOptions.value,
    })
    .open();
}

async function onReset(row: DataScopeApi.Row) {
  if (resetting.value.has(row.roleId)) return;
  resetting.value.add(row.roleId);
  try {
    await ElMessageBox.confirm(
      '重置后该角色的数据范围将恢复为默认拒绝（仅本人）并清空自定义部门，确定继续吗？',
      '确认重置',
      { confirmButtonText: '重置', cancelButtonText: '取消', type: 'warning' },
    );
    await resetDataScopeConfig(row.roleId);
    ElMessage.success('重置成功');
    await gridApi.reload();
  } catch {
    // 取消或接口错误由统一请求客户端显示。
  } finally {
    resetting.value.delete(row.roleId);
  }
}
</script>

<template>
  <Page auto-content-height>
    <Modal @success="gridApi.reload()" />
    <div class="mb-2 rounded border px-3 py-2 text-sm">
      <span class="font-medium">当前账号数据范围：</span>{{ currentText }}
    </div>
    <Grid :table-title="title">
      <template #toolbar-tools>
        <ElButton
          v-access:code="[permissions.create]"
          type="primary"
          @click="openForm('create')"
        >
          <Plus class="mr-1 size-4" />新增配置
        </ElButton>
      </template>
      <template #scope="{ row }">{{ scopeLabel(row.dataScope) }}</template>
      <template #depts="{ row }">{{ deptNames(row.deptIds) }}</template>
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
          >设置</ElButton
        >
        <ElButton
          v-access:code="[permissions.delete]"
          link
          type="danger"
          :loading="resetting.has(row.roleId)"
          @click="onReset(row)"
          >重置</ElButton
        >
      </template>
    </Grid>
  </Page>
</template>
