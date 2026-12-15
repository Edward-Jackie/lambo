<script setup lang="ts">
import type { VbenFormSchema } from '#/adapter/form';

import { computed, ref } from 'vue';

import { ProfilePasswordSetting, z } from '@vben/common-ui';

import { ElMessage } from 'element-plus';

import { newPasswordProps, newPasswordRule } from '#/adapter/form';
import { changePasswordApi } from '#/api/core/user';
import { useAuthStore } from '#/store';

const busy = ref(false);
const auth = useAuthStore();
const formSchema = computed((): VbenFormSchema[] => {
  return [
    {
      fieldName: 'oldPassword',
      label: '旧密码',
      rules: 'required',
      component: 'VbenInputPassword',
      componentProps: {
        placeholder: '请输入旧密码',
      },
    },
    {
      fieldName: 'newPassword',
      label: '新密码',
      rules: newPasswordRule,
      component: 'VbenInputPassword',
      componentProps: newPasswordProps,
    },
    {
      fieldName: 'confirmPassword',
      label: '确认密码',
      component: 'VbenInputPassword',
      componentProps: {
        placeholder: '请再次输入新密码',
      },
      dependencies: {
        rules(values) {
          const { newPassword } = values;
          return z
            .string({ error: '请再次输入新密码' })
            .min(1, { message: '请再次输入新密码' })
            .refine((value) => value === newPassword, {
              message: '两次输入的密码不一致',
            });
        },
        triggerFields: ['newPassword'],
      },
    },
  ];
});

async function handleSubmit(values: Record<string, any>) {
  if (busy.value) return;
  busy.value = true;
  try {
    await changePasswordApi(values.oldPassword, values.newPassword);
    ElMessage.success('密码已修改，请重新登录');
    await auth.logout(false);
  } finally {
    busy.value = false;
  }
}
</script>
<template>
  <p class="text-muted-foreground mb-4 max-w-lg text-sm">
    改密后需重新登录。原密码设置者对该账号的转授权限制仍然保留。
  </p>
  <ProfilePasswordSetting
    class="w-full max-w-lg"
    :form-schema="formSchema"
    @submit="handleSubmit"
  />
</template>
