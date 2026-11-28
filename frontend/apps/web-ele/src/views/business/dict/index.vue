<script lang="ts" setup>
import type { DictApi } from '#/api/business/dict';

import { ref } from 'vue';

import { Page, useVbenModal } from '@vben/common-ui';
import { Plus } from '@vben/icons';

import { ElButton, ElInput, ElMessage, ElMessageBox } from 'element-plus';

import { useVbenVxeGrid } from '#/adapter/vxe-table';
import {
  deleteDictItem,
  deleteDictType,
  getDictItemList,
  getDictOptions,
  getDictTypeList,
  resolveDictValues,
} from '#/api/business/dict';

import {
  getTypeSearchSchema,
  getItemSearchSchema,
  itemColumns,
  permissions,
  title,
  typeColumns,
} from './data';
import type { DictKind } from './data';
import RecordForm from './form.vue';

defineOptions({ name: 'BusinessDict' });

const activeKind = ref<DictKind>('type');
const deleting = ref(new Set<string>());
const echoLoading = ref(false);
const echoResult = ref<DictApi.ResolvedValue[]>([]);
const echoType = ref('');
const echoValues = ref('');

const [Modal, modalApi] = useVbenModal({ connectedComponent: RecordForm });

const [TypeGrid, typeGridApi] = useVbenVxeGrid<DictApi.TypeRow>({
  formOptions: { schema: getTypeSearchSchema(), submitOnChange: false, submitOnEnter: true },
  gridOptions: {
    columns: typeColumns,
    height: 'auto',
    pagerConfig: { pageSize: 20 },
    rowConfig: { keyField: 'id' },
    toolbarConfig: { refresh: true, custom: true, zoom: true },
    proxyConfig: {
      ajax: {
        query: async (
          { page }: { page: { currentPage: number; pageSize: number } },
          values: Partial<DictApi.TypeQuery> = {},
        ) =>
          getDictTypeList({
            page: page.currentPage,
            pageSize: page.pageSize,
            code: values.code === '' ? undefined : values.code || undefined,
            name: values.name === '' ? undefined : values.name || undefined,
          }),
      },
    },
  },
});

const [ItemGrid, itemGridApi] = useVbenVxeGrid<DictApi.ItemRow>({
  formOptions: { schema: getItemSearchSchema(), submitOnChange: false, submitOnEnter: true },
  gridOptions: {
    columns: itemColumns,
    height: 'auto',
    pagerConfig: { pageSize: 20 },
    rowConfig: { keyField: 'id' },
    toolbarConfig: { refresh: true, custom: true, zoom: true },
    proxyConfig: {
      ajax: {
        query: async (
          { page }: { page: { currentPage: number; pageSize: number } },
          values: Partial<DictApi.ItemQuery> = {},
        ) =>
          getDictItemList({
            page: page.currentPage,
            pageSize: page.pageSize,
            typeCode: values.typeCode === '' ? undefined : values.typeCode || undefined,
            keyword: values.keyword === '' ? undefined : values.keyword || undefined,
            valueType: values.valueType || undefined,
          }),
      },
    },
  },
});

function openForm(kind: DictKind, mode: 'create' | 'detail' | 'edit', row?: DictApi.TypeRow | DictApi.ItemRow, typeCode?: string) {
  modalApi.setData({ kind, mode, id: row?.id, typeCode }).open();
}

function onSuccess() {
  typeGridApi.query();
  itemGridApi.query();
}

async function confirmDelete(key: string, action: () => Promise<unknown>) {
  if (deleting.value.has(key)) return;
  deleting.value.add(key);
  try {
    await ElMessageBox.confirm('删除后无法恢复，确定删除这条记录吗？', '确认删除', {
      confirmButtonText: '删除',
      cancelButtonText: '取消',
      type: 'warning',
    });
    await action();
    ElMessage.success('删除成功');
    onSuccess();
  } catch {
    // 取消或接口错误由统一请求客户端显示。
  } finally {
    deleting.value.delete(key);
  }
}

function onDeleteType(row: DictApi.TypeRow) {
  return confirmDelete(`type:${row.id}`, () => deleteDictType(row.id));
}
function onDeleteItem(row: DictApi.ItemRow) {
  return confirmDelete(`item:${row.id}`, () => deleteDictItem(row.id));
}

// 批量选项预览 + 历史值回显：演示一个接口取多个类型，以及未知值的可诊断回显。
async function onEcho() {
  const codes = echoType.value.trim();
  const values = echoValues.value
    .split(',')
    .map((item) => item.trim())
    .filter(Boolean);
  if (!codes || values.length === 0) {
    ElMessage.warning('请填写类型编码与待回显值');
    return;
  }
  echoLoading.value = true;
  try {
    // 先验证批量接口可用；再调用回显接口。
    await getDictOptions([codes]);
    echoResult.value = await resolveDictValues(codes, values);
  } catch {
    echoResult.value = [];
  } finally {
    echoLoading.value = false;
  }
}
</script>

<template>
  <Page auto-content-height>
    <Modal @success="onSuccess" />
    <div class="mb-3 flex items-center gap-2">
      <ElButton :type="activeKind === 'type' ? 'primary' : 'default'" @click="activeKind = 'type'">字典类型</ElButton>
      <ElButton :type="activeKind === 'item' ? 'primary' : 'default'" @click="activeKind = 'item'">字典项</ElButton>
    </div>

    <div v-show="activeKind === 'type'" class="h-[62%]">
      <TypeGrid :table-title="`${title} · 字典类型`">
        <template #toolbar-tools>
          <ElButton v-access:code="[permissions.create]" type="primary" @click="openForm('type', 'create')">
            <Plus class="mr-1 size-4" />新增类型
          </ElButton>
        </template>
        <template #type-actions="{ row }">
          <ElButton v-access:code="[permissions.create]" link type="primary" @click="openForm('item', 'create', undefined, row.code)">新增成员</ElButton>
          <ElButton v-access:code="[permissions.query]" link type="primary" @click="openForm('type', 'detail', row)">详情</ElButton>
          <ElButton v-access:code="[permissions.update]" link type="primary" @click="openForm('type', 'edit', row)">编辑</ElButton>
          <ElButton v-access:code="[permissions.delete]" link type="danger" :loading="deleting.has(`type:${row.id}`)" @click="onDeleteType(row)">删除</ElButton>
        </template>
      </TypeGrid>
    </div>

    <div v-show="activeKind === 'item'" class="h-[62%]">
      <ItemGrid :table-title="`${title} · 字典项`">
        <template #toolbar-tools>
          <ElButton v-access:code="[permissions.create]" type="primary" @click="openForm('item', 'create')">
            <Plus class="mr-1 size-4" />新增成员
          </ElButton>
        </template>
        <template #item-actions="{ row }">
          <ElButton v-access:code="[permissions.query]" link type="primary" @click="openForm('item', 'detail', row)">详情</ElButton>
          <ElButton v-access:code="[permissions.update]" link type="primary" @click="openForm('item', 'edit', row)">编辑</ElButton>
          <ElButton v-access:code="[permissions.delete]" link type="danger" :loading="deleting.has(`item:${row.id}`)" @click="onDeleteItem(row)">删除</ElButton>
        </template>
      </ItemGrid>
    </div>

    <div class="mt-3 rounded border p-3">
      <div class="mb-2 font-medium">历史值回显诊断（保留原值，停用/未知给中文标注）</div>
      <div class="flex flex-wrap items-center gap-2">
        <ElInput v-model="echoType" class="w-56" placeholder="类型编码，如 order.status" />
        <ElInput v-model="echoValues" class="w-64" placeholder="待回显值，逗号分隔" />
        <ElButton :loading="echoLoading" @click="onEcho">回显</ElButton>
      </div>
      <div v-if="echoResult.length" class="mt-2 flex flex-wrap gap-2">
        <span v-for="item in echoResult" :key="item.value" class="rounded border px-2 py-1 text-sm">
          {{ item.value }} → {{ item.label }}（{{ item.status }}）
        </span>
      </div>
      <div v-else class="mt-2 text-sm text-gray-400">暂无回显结果，可输入历史值验证诊断输出</div>
    </div>
  </Page>
</template>
