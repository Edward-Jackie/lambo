<script lang="ts" setup>
import type { ConfigApi } from '#/api/business/config';

import { computed, ref } from 'vue';

import { useVbenModal } from '@vben/common-ui';

import { ElAlert, ElDescriptions, ElDescriptionsItem, ElMessage } from 'element-plus';

import { useVbenForm } from '#/adapter/form';
import { createConfig, getConfig, updateConfig } from '#/api/business/config';
import { loadDictSelectOptions } from '#/api/business/dict';

import { fields, fieldText, getFormSchema, optionCodes, title } from './data';

interface ModalData {
  id?: ConfigApi.ID;
  mode: 'create' | 'detail' | 'edit';
}

const emit = defineEmits<{ success: [] }>();
const record = ref<ConfigApi.Row>();
const mode = ref<ModalData['mode']>('create');
const loadError = ref(false);
const emptyOptions = ref(false);
const recordID = ref<ConfigApi.ID>();
const modalTitle = computed(
  () => `${mode.value === 'create' ? '新增' : mode.value === 'edit' ? '编辑' : '详情'} · ${title}`,
);
let requestSequence = 0;
let saving = false;

const [Form, formApi] = useVbenForm({
  schema: getFormSchema(false, [], []),
  showDefaultActions: false,
  commonConfig: { componentProps: { class: 'w-full' } },
});

const [Modal, modalApi] = useVbenModal<ModalData>({
  onOpenChange: async (open) => {
    const sequence = ++requestSequence;
    if (!open) return;
    const data = modalApi.getData();
    mode.value = data?.mode ?? 'create';
    recordID.value = data?.id;
    record.value = undefined;
    loadError.value = false;
    emptyOptions.value = false;
    modalApi.setState({ loading: true, confirmDisabled: true });
    try {
      if (mode.value !== 'detail') {
        // 一次批量接口取 kind 与 valueType 两个字典类型。
        const batch = await loadDictSelectOptions([...optionCodes]);
        if (sequence !== requestSequence) return;
        const kindOptions = batch['sys.config.kind'] ?? [];
        const valueTypeOptions = batch['sys.config.value_type'] ?? [];
        emptyOptions.value = kindOptions.length === 0 || valueTypeOptions.length === 0;
        if (emptyOptions.value) return;
        formApi.setState({
          schema: getFormSchema(mode.value === 'edit', kindOptions, valueTypeOptions),
        });
        await formApi.reset();
        if (sequence !== requestSequence) return;
        if (mode.value === 'create') {
          await formApi.setValues({
            kind: kindOptions[0]?.value,
            valueType: valueTypeOptions[0]?.value,
          });
        }
      }
      if (sequence !== requestSequence) return;
      if (mode.value !== 'create') {
        if (recordID.value === undefined) throw new Error('缺少记录 ID');
        const result = await getConfig(recordID.value);
        if (sequence !== requestSequence) return;
        record.value = result;
        if (mode.value === 'edit') await formApi.setValues(result);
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
      const payload: ConfigApi.Payload = {
        key: values.key as string,
        value: (values.value as string) ?? '',
        defaultValue: (values.defaultValue as string) ?? '',
        valueType: values.valueType as ConfigApi.ValueType,
        kind: values.kind as ConfigApi.Kind,
        remark: values.remark === '' ? undefined : (values.remark as string | undefined),
      };
      if (mode.value === 'edit') {
        if (recordID.value === undefined) throw new Error('缺少记录 ID');
        await updateConfig(recordID.value, payload);
      } else {
        await createConfig(payload);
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
      title="参数字典选项为空，请先在字典管理中初始化系统字典"
      type="warning"
      :closable="false"
    />
    <ElDescriptions v-else-if="mode === 'detail'" :column="1" border>
      <ElDescriptionsItem v-for="field in fields" :key="field.name" :label="field.label">
        {{ fieldText(field.name, record?.[field.name]) }}
      </ElDescriptionsItem>
    </ElDescriptions>
    <template v-else>
      <ElAlert
        class="mb-4"
        title="运行密钥（DSN、密码、JWT 密钥等）不会被下发到前端；请勿将密钥标记为可下发。"
        type="info"
        :closable="false"
      />
      <Form />
    </template>
  </Modal>
</template>
