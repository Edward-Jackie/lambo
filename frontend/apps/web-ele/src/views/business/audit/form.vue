<script lang="ts" setup>
import type { AuditApi } from '#/api/business/audit';

import { computed, ref } from 'vue';

import { useVbenModal } from '@vben/common-ui';

import { ElAlert, ElDescriptions, ElDescriptionsItem, ElMessage } from 'element-plus';

import { useVbenForm } from '#/adapter/form';
import { createAuditLog, getAuditLog } from '#/api/business/audit';
import { loadDictSelectOptions } from '#/api/business/dict';

import { fields, fieldText, getFormSchema, optionCodes, title } from './data';

interface ModalData {
  id?: AuditApi.ID;
  mode: 'create' | 'detail';
}

const emit = defineEmits<{ success: [] }>();
const record = ref<AuditApi.Row>();
const mode = ref<ModalData['mode']>('create');
const loadError = ref(false);
const emptyOptions = ref(false);
const recordID = ref<AuditApi.ID>();
const modalTitle = computed(
  () => `${mode.value === 'create' ? '登记日志' : '日志详情'} · ${title}`,
);
let requestSequence = 0;
let saving = false;

const [Form, formApi] = useVbenForm({
  schema: getFormSchema([], []),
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
      if (mode.value === 'create') {
        const batch = await loadDictSelectOptions([...optionCodes]);
        if (sequence !== requestSequence) return;
        const categoryOptions = batch['sys.audit.category'] ?? [];
        const resultOptions = batch['sys.audit.result'] ?? [];
        emptyOptions.value = categoryOptions.length === 0 || resultOptions.length === 0;
        if (emptyOptions.value) return;
        formApi.setState({ schema: getFormSchema(categoryOptions, resultOptions) });
        await formApi.reset();
        if (sequence !== requestSequence) return;
        await formApi.setValues({
          category: categoryOptions[0]?.value,
          durationMs: 0,
          result: resultOptions[0]?.value,
        });
      } else {
        if (recordID.value === undefined) throw new Error('缺少记录 ID');
        const result = await getAuditLog(recordID.value);
        if (sequence !== requestSequence) return;
        record.value = result;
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
      const payload: AuditApi.Payload = {
        category: values.category as AuditApi.Category,
        module: values.module as string,
        action: values.action as string,
        result: values.result as AuditApi.Result,
        durationMs: values.durationMs as number,
        summary: (values.summary as string) ?? '',
      };
      await createAuditLog(payload);
      ElMessage.success('登记成功');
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
      title="日志字典选项为空，请先在字典管理中初始化系统字典"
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
        title="请求 ID、操作者、来源 IP 与时间由服务端补全；敏感字段写入前自动脱敏。"
        type="info"
        :closable="false"
      />
      <Form />
    </template>
  </Modal>
</template>
