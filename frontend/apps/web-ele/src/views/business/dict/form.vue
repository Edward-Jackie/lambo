<script lang="ts" setup>
import type { DictKind } from './data';

import type { DictApi, DictSelectOption } from '#/api/business/dict';

import { computed, ref } from 'vue';

import { useVbenModal } from '@vben/common-ui';

import { ElAlert, ElDescriptions, ElDescriptionsItem, ElMessage } from 'element-plus';

import { useVbenForm } from '#/adapter/form';
import {
  createDictItem,
  createDictType,
  getDictItem,
  getDictType,
  getDictTypeList,
  loadDictSelectOptions,
  updateDictItem,
  updateDictType,
} from '#/api/business/dict';

import {
  fieldText,
  getItemFormSchema,
  getTypeFormSchema,
  itemFields,
  optionCodes,
  title,
  typeFields,
} from './data';

interface ModalData {
  id?: DictApi.ID;
  kind: DictKind;
  mode: 'create' | 'detail' | 'edit';
  // 从字典类型行「新增成员」带入的默认类型编码
  typeCode?: string;
}

const emit = defineEmits<{ success: [] }>();
const record = ref<Record<string, unknown>>();
const kind = ref<DictKind>('type');
const mode = ref<ModalData['mode']>('create');
const loadError = ref(false);
const emptyOptions = ref('');
const recordID = ref<DictApi.ID>();
const modalTitle = computed(
  () =>
    `${mode.value === 'create' ? '新增' : mode.value === 'edit' ? '编辑' : '详情'} · ${kind.value === 'type' ? '字典类型' : '字典项'} · ${title}`,
);
const detailFields = computed(() =>
  kind.value === 'type' ? typeFields : itemFields,
);

let requestSequence = 0;
let saving = false;

const [Form, formApi] = useVbenForm({
  schema: getTypeFormSchema(false),
  showDefaultActions: false,
  commonConfig: { componentProps: { class: 'w-full' } },
});

async function loadOptions(item?: DictApi.ItemRow): Promise<{
  valueTypes: DictSelectOption[];
  tones: DictSelectOption[];
  types: DictSelectOption[];
}> {
  // 一个批量接口取多个字典类型，同时读取字典类型列表作为「所属类型」下拉。
  const [batch, typePage] = await Promise.all([
    loadDictSelectOptions(
      [...optionCodes],
      item ? { 'sys.dict.value_type': item.valueType, 'sys.dict.tone': item.tone } : {},
    ),
    getDictTypeList({ page: 1, pageSize: 100 }),
  ]);
  return {
    valueTypes: batch['sys.dict.value_type'] ?? [],
    tones: batch['sys.dict.tone'] ?? [],
    types: typePage.items.map((item) => ({
      label: item.enabled ? item.name : `${item.name}（停用）`,
      value: item.code,
    })),
  };
}

const [Modal, modalApi] = useVbenModal<ModalData>({
  onOpenChange: async (open) => {
    const sequence = ++requestSequence;
    if (!open) return;
    const data = modalApi.getData();
    kind.value = data?.kind ?? 'type';
    mode.value = data?.mode ?? 'create';
    recordID.value = data?.id;
    record.value = undefined;
    loadError.value = false;
    emptyOptions.value = '';
    modalApi.setState({ loading: true, confirmDisabled: true });
    try {
      let result: DictApi.ItemRow | DictApi.TypeRow | undefined;
      if (mode.value !== 'create') {
        if (recordID.value === undefined) throw new Error('缺少记录 ID');
        result = kind.value === 'type'
          ? await getDictType(recordID.value)
          : await getDictItem(recordID.value);
        if (sequence !== requestSequence) return;
        record.value = { ...result };
        if (mode.value === 'detail') return;
      }

      // 类型维护不依赖任何成员。成员编辑保留当前值，即使已停用最后一个值类型。
      const isEdit = mode.value === 'edit';
      if (kind.value === 'type') {
        formApi.setState({ schema: getTypeFormSchema(isEdit) });
        await formApi.reset();
        if (sequence !== requestSequence) return;
        await formApi.setValues(result ?? { enabled: true });
      } else {
        const options = await loadOptions(result && 'itemKey' in result ? result : undefined);
        if (sequence !== requestSequence) return;
        if (!isEdit && options.valueTypes.length === 0) {
          emptyOptions.value = '请先在字典项中启用“字典值类型”的成员';
          return;
        }
        if (options.types.length === 0) {
          emptyOptions.value = '请先新增字典类型';
          return;
        }
        formApi.setState({
          schema: getItemFormSchema(isEdit, options.valueTypes, options.tones, options.types),
        });
        await formApi.reset();
        if (sequence !== requestSequence) return;
        await formApi.setValues(result ?? {
          enabled: true,
          sort: 0,
          typeCode: data?.typeCode,
          valueType: options.valueTypes[0]?.value,
        });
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
    if (loadError.value || emptyOptions.value || mode.value === 'detail' || saving) return;
    saving = true;
    modalApi.lock();
    try {
      const { valid } = await formApi.validate();
      if (!valid) return;
      const values = (await formApi.getValues()) as Record<string, unknown>;
      const remark =
        values.remark === '' ? undefined : (values.remark as string | undefined);
      if (kind.value === 'type') {
        const payload: DictApi.TypePayload = {
          code: values.code as string,
          name: values.name as string,
          enabled: values.enabled as boolean,
          remark,
        };
        if (mode.value === 'edit') {
          if (recordID.value === undefined) throw new Error('缺少记录 ID');
          await updateDictType(recordID.value, payload);
        } else {
          await createDictType(payload);
        }
      } else {
        const payload: DictApi.ItemPayload = {
          typeCode: values.typeCode as string,
          itemKey: values.itemKey as string,
          value: values.value as string,
          label: values.label as string,
          valueType: values.valueType as DictApi.ValueType,
          tone: (values.tone ?? '') as DictApi.Tone,
          sort: values.sort as number,
          enabled: values.enabled as boolean,
          remark,
        };
        if (mode.value === 'edit') {
          if (recordID.value === undefined) throw new Error('缺少记录 ID');
          await updateDictItem(recordID.value, payload);
        } else {
          await createDictItem(payload);
        }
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
  <Modal :title="modalTitle" :show-confirm-button="mode !== 'detail'" class="w-full max-w-2xl">
    <ElAlert v-if="loadError" title="加载失败，请关闭后重试" type="error" :closable="false" />
    <ElAlert
      v-else-if="emptyOptions"
      :title="emptyOptions"
      type="warning"
      :closable="false"
    />
    <ElDescriptions v-else-if="mode === 'detail'" :column="1" border>
      <ElDescriptionsItem v-for="field in detailFields" :key="field.name" :label="field.label">
        {{ fieldText(field.name, record?.[field.name]) }}
      </ElDescriptionsItem>
    </ElDescriptions>
    <template v-else>
      <ElAlert
        v-if="mode === 'edit' && kind === 'item'"
        class="mb-4"
        title="稳定标识创建后不可修改；已启用的存储值需先停用再新增完成迁移。"
        type="info"
        :closable="false"
      />
      <Form />
    </template>
  </Modal>
</template>
