<script lang="ts" setup>
import type { SystemDeptApi } from '#/api/business/system-dept';

import { computed, ref } from 'vue';

import { useVbenModal } from '@vben/common-ui';

import {
  ElAlert,
  ElDescriptions,
  ElDescriptionsItem,
  ElMessage,
} from 'element-plus';

import { useVbenForm } from '#/adapter/form';
import {
  createSystemDept,
  getSystemDept,
  getSystemDeptTree,
  updateSystemDept,
} from '#/api/business/system-dept';

import { fields, fieldText, getFormSchema, title } from './data';

interface ModalData {
  id?: SystemDeptApi.ID;
  mode: 'create' | 'detail' | 'edit';
}

const emit = defineEmits<{ success: [] }>();
const record = ref<SystemDeptApi.Row>();
const mode = ref<ModalData['mode']>('create');
const loadError = ref(false);
const recordID = ref<SystemDeptApi.ID>();
const deptNameMap = ref<Map<number, string>>(new Map());
const modalTitle = computed(
  () =>
    `${mode.value === 'create' ? '新增' : mode.value === 'edit' ? '编辑' : '详情'} · ${title}`,
);
const parentLabel = computed(() => {
  const id = record.value?.parentId;
  if (id === undefined) return '—';
  if (id === 0) return '顶级部门';
  return deptNameMap.value.get(id) ?? `#${id}`;
});
let requestSequence = 0;
let saving = false;

const [Form, formApi] = useVbenForm({
  schema: getFormSchema(),
  showDefaultActions: false,
  commonConfig: { componentProps: { class: 'w-full' } },
});

// 部门树接口是嵌套结构，先摊平便于计算「自身及子孙」并做名称回显。
function flatten(
  nodes: SystemDeptApi.TreeNode[],
  into: SystemDeptApi.TreeNode[] = [],
): SystemDeptApi.TreeNode[] {
  for (const node of nodes) {
    into.push(node);
    flatten(node.children ?? [], into);
  }
  return into;
}

// 编辑时剔除自身及所有子孙，避免把父级指向自己形成环。
function excludeSubtree(
  nodes: SystemDeptApi.TreeNode[],
  excluded: Set<number>,
): SystemDeptApi.TreeNode[] {
  return nodes
    .filter((node) => !excluded.has(node.id))
    .map((node) => ({
      ...node,
      children: excludeSubtree(node.children ?? [], excluded),
    }));
}

const [Modal, modalApi] = useVbenModal<ModalData>({
  onOpenChange: async (open) => {
    const sequence = ++requestSequence;
    if (!open) return;
    const data = modalApi.getData();
    mode.value = data?.mode ?? 'create';
    recordID.value = data?.id;
    record.value = undefined;
    loadError.value = false;
    modalApi.setState({ loading: true, confirmDisabled: true });
    try {
      // GET /api/system/dept-tree：上级部门下拉与详情名称回显共用同一份树。
      const tree = await getSystemDeptTree();
      if (sequence !== requestSequence) return;
      const flat = flatten(tree);
      deptNameMap.value = new Map(flat.map((node) => [node.id, node.name]));

      if (mode.value !== 'detail') {
        const excluded = new Set<number>();
        if (recordID.value !== undefined) {
          excluded.add(recordID.value);
          let changed = true;
          while (changed) {
            changed = false;
            for (const node of flat) {
              if (excluded.has(node.parentId) && !excluded.has(node.id)) {
                excluded.add(node.id);
                changed = true;
              }
            }
          }
        }
        const parentOptions = [
          {
            id: 0,
            name: '顶级部门',
            children: excludeSubtree(tree, excluded),
          },
        ];
        const schema = getFormSchema().map((field) =>
          field.fieldName === 'parentId'
            ? {
                ...field,
                component: 'TreeSelect' as const,
                componentProps: {
                  data: parentOptions,
                  defaultExpandedKeys: [0],
                  nodeKey: 'id',
                  valueKey: 'id',
                  checkStrictly: true,
                  props: { label: 'name', value: 'id', children: 'children' },
                  class: 'w-full',
                },
              }
            : field,
        );
        formApi.setState({ schema });
        await formApi.reset();
      }
      if (sequence !== requestSequence) return;
      if (mode.value !== 'create') {
        if (recordID.value === undefined) throw new Error('缺少记录 ID');
        const result = await getSystemDept(recordID.value);
        if (sequence !== requestSequence) return;
        record.value = result;
        if (mode.value === 'edit') {
          await formApi.setValues({
            parentId: result.parentId,
            name: result.name,
            sort: result.sort,
            leader: result.leader,
            enabled: result.enabled,
            remark: result.remark,
          });
        }
      }
      if (sequence === requestSequence)
        modalApi.setState({ confirmDisabled: false });
    } catch {
      if (sequence === requestSequence) loadError.value = true;
    } finally {
      if (sequence === requestSequence) modalApi.setState({ loading: false });
    }
  },
  onConfirm: async () => {
    if (loadError.value || mode.value === 'detail' || saving) return;
    saving = true;
    modalApi.lock();
    try {
      const { valid } = await formApi.validate();
      if (!valid) return;
      const values = (await formApi.getValues()) as Record<string, unknown>;
      const payload: SystemDeptApi.Payload = {
        parentId: (values.parentId as number | undefined) ?? 0,
        name: values.name as string,
        sort: values.sort as number,
        leader:
          values.leader === ''
            ? undefined
            : (values.leader as string | undefined),
        enabled: values.enabled as boolean,
        remark:
          values.remark === ''
            ? undefined
            : (values.remark as string | undefined),
      };
      if (mode.value === 'edit') {
        if (recordID.value === undefined) throw new Error('缺少记录 ID');
        await updateSystemDept(recordID.value, payload);
      } else {
        await createSystemDept(payload);
      }
      ElMessage.success('保存成功');
      modalApi.close();
      emit('success');
    } catch {
      // 请求客户端已显示错误，保留表单供用户修改或重试。
    } finally {
      saving = false;
      modalApi.unlock();
    }
  },
});
</script>

<template>
  <Modal
    :title="modalTitle"
    :show-confirm-button="mode !== 'detail'"
    class="w-full max-w-2xl"
  >
    <ElAlert
      v-if="loadError"
      title="加载失败，请关闭后重试"
      type="error"
      :closable="false"
    />
    <ElDescriptions v-else-if="mode === 'detail'" :column="1" border>
      <ElDescriptionsItem label="上级部门">{{ parentLabel }}</ElDescriptionsItem>
      <ElDescriptionsItem
        v-for="field in fields"
        :key="field.name"
        :label="field.label"
      >
        {{ fieldText(field.name, record?.[field.name]) }}
      </ElDescriptionsItem>
    </ElDescriptions>
    <template v-else>
      <ElAlert
        class="mb-4"
        title="上级部门决定部门树层级；祖级路径（ancestors）由后端按父链自动维护，不接受前端写入。停用部门不参与自定义数据范围配置。"
        type="info"
        :closable="false"
      />
      <Form />
    </template>
  </Modal>
</template>
