<script lang="ts" setup>
import type { SystemUserApi } from '#/api/business/system-user';

import { computed, ref } from 'vue';

import { useVbenModal } from '@vben/common-ui';

import {
  ElAlert,
  ElDescriptions,
  ElDescriptionsItem,
  ElMessage,
} from 'element-plus';

import { useVbenForm } from '#/adapter/form';
import { getManagementOptions } from '#/api/business/management';
import {
  createSystemUser,
  getSystemUser,
  getUserOrgOptions,
  updateSystemUser,
} from '#/api/business/system-user';
import { getAccountFieldError, isEditConflict } from '#/api/core/user';

import { fields, fieldText, getFormSchema, title } from './data';

// 此组件与页面共用一份字段定义；只读字段不进入提交体。
interface ModalData {
  id?: SystemUserApi.ID;
  mode: 'create' | 'detail' | 'edit';
}

const emit = defineEmits<{ success: [] }>();
const record = ref<SystemUserApi.Row>();
const mode = ref<ModalData['mode']>('create');
const loadError = ref(false);
const noDepartment = ref(false);
const stale = ref(false);
const recordID = ref<SystemUserApi.ID>();
const titles = { create: '新增', detail: '详情', edit: '编辑' };
const modalTitle = computed(() => `${titles[mode.value]} · ${title}`);
let requestSequence = 0;
let saving = false;

const [Form, formApi] = useVbenForm<SystemUserApi.Payload>({
  schema: [],
  showDefaultActions: false,
  wrapperClass: 'gap-y-2',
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
    noDepartment.value = false;
    stale.value = false;
    modalApi.setState({ loading: true, confirmDisabled: true });
    try {
      // 详情模式不渲染编辑表单，不能等待它挂载后再加载记录。
      if (mode.value !== 'create') {
        if (recordID.value === undefined) throw new Error('缺少记录 ID');
        const result = await getSystemUser(recordID.value);
        if (sequence !== requestSequence) return;
        record.value = result;
      }
      if (mode.value !== 'detail') {
        const [options, org] = await Promise.all([
          getManagementOptions(),
          getUserOrgOptions(mode.value === 'create' ? 'create' : 'update'),
        ]);
        if (sequence !== requestSequence) return;
        if (mode.value === 'create' && org.depts.length === 0) {
          noDepartment.value = true;
          return;
        }
        const result = record.value;
        formApi.setState({ schema: getFormSchema(options, org, result) });
        await formApi.reset();
        if (sequence !== requestSequence) return;
        if (result) {
          await formApi.setValues({
            roleIds: result.roleIds,
            deptId: result.deptId,
            postIds: [...result.postIds],
            username: result.username,
            realName: result.realName,
            enabled: result.enabled,
            remark: result.remark,
          });
        } else {
          await formApi.setValues({
            enabled: true,
            roleIds: [],
            deptId: org.defaultDeptId,
            postIds: [],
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
    if (
      loadError.value ||
      noDepartment.value ||
      mode.value === 'detail' ||
      saving
    )
      return;
    saving = true;
    modalApi.lock();
    try {
      const { valid } = await formApi.validate();
      if (!valid) return;
      const values = await formApi.getValues();
      const original = record.value;
      const postIds = values.postIds ?? [];
      const payload: SystemUserApi.Payload = {
        roleIds: values.roleIds ?? [],
        ...(mode.value === 'create' ? { password: values.password } : {}),
        username: values.username.trim(),
        realName: values.realName.trim(),
        enabled: values.enabled,
        remark: values.remark === '' ? undefined : (values.remark ?? undefined),
      };
      if (values.deptId !== original?.deptId) payload.deptId = values.deptId;
      if (
        !original ||
        postIds.length !== original.postIds.length ||
        postIds.some((id) => !original.postIds.includes(id))
      ) {
        payload.postIds = postIds;
      }
      if (mode.value === 'edit') {
        if (!record.value) throw new Error('缺少用户详情');
        await updateSystemUser(record.value.id, {
          ...payload,
          version: record.value.version,
        });
      } else {
        await createSystemUser(payload);
      }
      ElMessage.success('保存成功');
      modalApi.close();
      emit('success');
    } catch (error) {
      if (isEditConflict(error)) {
        stale.value = true;
        modalApi.setState({ confirmDisabled: true });
        return;
      }
      const conflict = getAccountFieldError(error);
      if (conflict) {
        await formApi.setFieldError(conflict.field, conflict.message);
      }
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
    <ElAlert
      v-else-if="noDepartment"
      title="当前没有可分配的部门，请联系管理员核对所属部门和用户新增权限。"
      type="warning"
      :closable="false"
    />
    <ElDescriptions v-else-if="mode === 'detail'" :column="1" border>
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
        v-if="stale"
        class="mb-4"
        title="用户信息已更新。当前输入已保留，请核对后关闭并重新打开编辑。"
        type="warning"
        :closable="false"
      />
      <ElAlert
        v-else-if="mode === 'edit'"
        class="mb-4"
        title="修改用户信息或角色后，该用户需重新登录。停用将立即阻止访问。"
        type="info"
        :closable="false"
      />
      <Form />
    </template>
  </Modal>
</template>
