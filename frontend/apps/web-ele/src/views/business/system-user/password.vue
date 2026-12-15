<script setup lang="ts">
import { ref } from 'vue';

import { useVbenModal } from '@vben/common-ui';

import { ElAlert, ElMessage } from 'element-plus';

import { newPasswordProps, newPasswordRule, useVbenForm } from '#/adapter/form';
import { resetUserPassword } from '#/api/business/management';

const accountLabel = ref('');
const [Form, formApi] = useVbenForm<{ password: string }>({
  showDefaultActions: false,
  schema: [
    {
      fieldName: 'password',
      label: '新密码',
      component: 'VbenInputPassword',
      componentProps: newPasswordProps,
      rules: newPasswordRule,
    },
  ],
});
const [Modal, modalApi] = useVbenModal<{ id: number; label: string }>({
  onOpenChange: async (open) => {
    if (open) {
      accountLabel.value = modalApi.getData()?.label ?? '';
      await formApi.reset();
    }
  },
  onConfirm: async () => {
    modalApi.lock();
    try {
      const { valid } = await formApi.validate();
      const target = modalApi.getData();
      if (!valid || !target) return;
      const values = await formApi.getValues();
      await resetUserPassword(target.id, values.password);
      ElMessage.success('密码已重置，该用户需重新登录');
      modalApi.close();
    } catch {
      // 统一请求客户端显示错误，保留输入以便修改或重试。
    } finally {
      modalApi.unlock();
    }
  },
});
</script>
<template>
  <Modal :title="`重置密码 · ${accountLabel}`">
    <ElAlert
      class="mb-4"
      title="新密码保存后，该用户的所有登录会话立即失效。"
      description="重置后，你只能给该账号分配自己可执行的权限。仅当独立于原管理关系的管理员设置不同密码时，才会解除原管理方的转授权限制。"
      type="warning"
      :closable="false"
    />
    <Form />
  </Modal>
</template>
