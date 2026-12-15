<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue';

import {
  ElAvatar,
  ElButton,
  ElForm,
  ElFormItem,
  ElInput,
  ElMessage,
} from 'element-plus';

import {
  getAccountFieldError,
  isEditConflict,
  saveProfileApi,
} from '#/api/core/user';
import { useAuthStore } from '#/store';

const form = reactive({
  version: 0,
  realName: '',
  email: '',
  introduction: '',
  avatar: '',
});
const account = ref('');
const nameError = ref('');
const roles = ref('');
const ready = ref(false);
const busy = ref(false);
const stale = ref(false);
const auth = useAuthStore();
async function load() {
  const info = await auth.fetchUserInfo();
  Object.assign(form, {
    version: info.version,
    realName: info.realName,
    email: info.email,
    introduction: info.introduction,
    avatar: info.avatar,
  });
  account.value = info.username;
  stale.value = false;
  nameError.value = '';
  roles.value = (info.roles ?? []).join('、');
  ready.value = true;
}
onMounted(load);
async function selectAvatar(event: Event) {
  const input = event.target as HTMLInputElement;
  const file = input.files?.[0];
  input.value = '';
  if (!file) return;
  if (
    !['image/jpeg', 'image/png', 'image/webp'].includes(file.type) ||
    file.size > 4 * 1024 * 1024
  ) {
    ElMessage.warning('请选择 4 MB 以内的 JPG、PNG 或 WebP 图片');
    return;
  }
  busy.value = true;
  try {
    const bitmap = await createImageBitmap(file);
    try {
      const canvas = document.createElement('canvas');
      canvas.width = canvas.height = 192;
      const ctx = canvas.getContext('2d');
      if (!ctx) throw new Error();
      const size = Math.min(bitmap.width, bitmap.height);
      ctx.fillStyle = '#fff';
      ctx.fillRect(0, 0, 192, 192);
      ctx.drawImage(
        bitmap,
        (bitmap.width - size) / 2,
        (bitmap.height - size) / 2,
        size,
        size,
        0,
        0,
        192,
        192,
      );
      form.avatar = canvas.toDataURL('image/jpeg', 0.8);
    } finally {
      bitmap.close();
    }
  } catch {
    ElMessage.error('图片读取失败');
  } finally {
    busy.value = false;
  }
}
async function save() {
  if (!ready.value || busy.value || stale.value) return;
  form.realName = form.realName.trim();
  if (!form.realName) {
    nameError.value = '请输入姓名';
    return;
  }
  nameError.value = '';
  busy.value = true;
  try {
    await saveProfileApi({ ...form });
    await load();
    ElMessage.success('个人资料已保存');
  } catch (error) {
    stale.value = isEditConflict(error);
    const conflict = getAccountFieldError(error);
    if (conflict?.field === 'realName') nameError.value = conflict.message;
  } finally {
    busy.value = false;
  }
}
</script>
<template>
  <ElForm
    label-position="top"
    class="max-w-lg"
    :disabled="busy || !ready"
    @submit.prevent="save"
  >
    <ElFormItem label="登录账号">
      <ElInput :model-value="account" disabled />
    </ElFormItem>
    <ElFormItem label="角色">
      <ElInput :model-value="roles" disabled />
    </ElFormItem>
    <ElFormItem label="头像">
      <div class="flex flex-wrap items-center gap-3">
        <ElAvatar :src="form.avatar" />
        <input
          aria-label="选择头像"
          type="file"
          :disabled="busy || !ready"
          accept="image/png,image/jpeg,image/webp"
          @change="selectAvatar"
        />
        <ElButton v-if="form.avatar" link @click="form.avatar = ''">
          移除
        </ElButton>
      </div>
    </ElFormItem>
    <ElFormItem label="姓名" required :error="nameError">
      <ElInput
        v-model="form.realName"
        maxlength="64"
        placeholder="请输入姓名，不能重复"
        @input="nameError = ''"
      />
    </ElFormItem>
    <ElFormItem label="邮箱">
      <ElInput v-model="form.email" type="email" maxlength="254" />
    </ElFormItem>
    <ElFormItem label="个人简介">
      <ElInput
        v-model="form.introduction"
        type="textarea"
        maxlength="500"
        show-word-limit
      />
    </ElFormItem>
    <ElFormItem v-if="stale">
      资料已更新，请先核对输入。重新加载将放弃当前修改。
      <ElButton type="primary" link @click="load">重新加载</ElButton>
    </ElFormItem>
    <ElButton
      type="primary"
      native-type="submit"
      :disabled="stale"
      :loading="busy"
    >
      保存资料
    </ElButton>
  </ElForm>
</template>
