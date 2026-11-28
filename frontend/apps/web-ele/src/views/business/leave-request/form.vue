<script lang="ts" setup>
import type { LeaveRequestApi } from '#/api/business/leave-request';

import { computed, ref } from 'vue';

import { useVbenModal } from '@vben/common-ui';

import {
  ElAlert,
  ElDescriptions,
  ElDescriptionsItem,
  ElMessage,
  ElTag,
} from 'element-plus';

import { useVbenForm } from '#/adapter/form';
import {
  createLeaveRequest,
  getLeaveRequest,
  updateLeaveRequest,
} from '#/api/business/leave-request';

import {
  editableStatuses,
  fieldText,
  fields,
  getFormSchema,
  title,
} from './data';
import { leaveRequestStatusLabel, leaveRequestStatusTone } from './dict';

// 只读字段不进入提交体：状态、申请人、部门、审核人、版本号由后端维护。
interface ModalData {
  id?: LeaveRequestApi.ID;
  mode: 'create' | 'detail' | 'edit';
}

type TagType = 'danger' | 'info' | 'primary' | 'success' | 'warning';

function tagType(status: string): TagType {
  const tone = leaveRequestStatusTone(status);
  return (
    ['info', 'success', 'warning', 'danger', 'primary'].includes(tone)
      ? tone
      : 'info'
  ) as TagType;
}

// 状态单独用标签渲染，不重复出现在通用字段列表中。
const detailFields = fields.filter((item) => item.name !== 'status');

const emit = defineEmits<{ success: [] }>();
const record = ref<LeaveRequestApi.Row>();
const mode = ref<ModalData['mode']>('create');
const loadError = ref(false);
const readonlyReason = ref('');
const recordID = ref<LeaveRequestApi.ID>();
const modalTitle = computed(
  () =>
    `${mode.value === 'create' ? '新增' : mode.value === 'edit' ? '编辑' : '详情'} · ${title}`,
);
let requestSequence = 0;
let saving = false;

const [Form, formApi] = useVbenForm<LeaveRequestApi.Payload>({
  schema: getFormSchema(),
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
    readonlyReason.value = '';
    modalApi.setState({ loading: true, confirmDisabled: true });
    try {
      if (mode.value !== 'detail') await formApi.reset();
      if (sequence !== requestSequence) return;
      if (mode.value !== 'create') {
        if (recordID.value === undefined) throw new Error('缺少记录 ID');
        const result = await getLeaveRequest(recordID.value);
        if (sequence !== requestSequence) return;
        record.value = result;
        if (mode.value === 'edit') {
          await formApi.setValues({
            title: result.title,
            days: result.days,
            reason: result.reason,
          });
          // 终态记录不允许普通编辑，状态变更只能走动作接口。
          if (!editableStatuses.includes(result.status)) {
            readonlyReason.value = `当前状态为「${leaveRequestStatusLabel(result.status)}」，不能普通编辑；请先通过动作接口处理。`;
          }
        }
      }
      if (sequence === requestSequence) {
        modalApi.setState({ confirmDisabled: Boolean(readonlyReason.value) });
      }
    } catch {
      if (sequence === requestSequence) loadError.value = true;
    } finally {
      if (sequence === requestSequence) modalApi.setState({ loading: false });
    }
  },
  onConfirm: async () => {
    if (loadError.value || mode.value === 'detail' || saving || readonlyReason.value) {
      return;
    }
    saving = true;
    modalApi.lock();
    try {
      const { valid } = await formApi.validate();
      if (!valid) return;
      const values = await formApi.getValues();
      // 提交体严格只包含三个可编辑字段，避免把 status 等只读字段送进 PUT。
      const payload: LeaveRequestApi.Payload = {
        title: values.title,
        days: values.days,
        reason: values.reason === '' ? undefined : values.reason ?? undefined,
      };
      if (mode.value === 'edit') {
        if (recordID.value === undefined) throw new Error('缺少记录 ID');
        await updateLeaveRequest(recordID.value, payload);
      } else {
        await createLeaveRequest(payload);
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
    <template v-else>
      <ElAlert
        v-if="readonlyReason"
        :title="readonlyReason"
        type="warning"
        :closable="false"
        class="mb-3"
      />
      <ElDescriptions v-if="mode === 'detail'" :column="1" border>
        <ElDescriptionsItem label="状态">
          <ElTag v-if="record" :type="tagType(record.status)">
            {{ leaveRequestStatusLabel(record.status) }}
          </ElTag>
        </ElDescriptionsItem>
        <ElDescriptionsItem
          v-for="field in detailFields"
          :key="field.name"
          :label="field.label"
        >
          {{ fieldText(field.name, record?.[field.name]) }}
        </ElDescriptionsItem>
      </ElDescriptions>
      <Form v-else />
    </template>
  </Modal>
</template>
