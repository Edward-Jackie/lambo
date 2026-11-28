<script lang="ts" setup>
import type { UploadProps, UploadRequestOptions } from 'element-plus';
import type { FileApi } from '#/api/business/file';

import { computed, ref } from 'vue';

import { useVbenModal } from '@vben/common-ui';

import { ElAlert, ElDescriptions, ElDescriptionsItem, ElMessage, ElUpload } from 'element-plus';

import { getFile, uploadFile } from '#/api/business/file';

import { fields, fieldText, title } from './data';

interface ModalData {
  id?: FileApi.ID;
  mode: 'detail' | 'upload';
}

const emit = defineEmits<{ success: [] }>();
const record = ref<FileApi.Row>();
const mode = ref<ModalData['mode']>('upload');
const loadError = ref(false);
const recordID = ref<FileApi.ID>();
const uploading = ref(false);
const modalTitle = computed(
  () => `${mode.value === 'upload' ? '上传文件' : '文件详情'} · ${title}`,
);
const uploadRef = ref<InstanceType<typeof ElUpload>>();

let requestSequence = 0;

const [Modal, modalApi] = useVbenModal<ModalData>({
  onOpenChange: async (open) => {
    const sequence = ++requestSequence;
    if (!open) return;
    const data = modalApi.getData();
    mode.value = data?.mode ?? 'upload';
    recordID.value = data?.id;
    record.value = undefined;
    loadError.value = false;
    uploading.value = false;
    uploadRef.value?.clearFiles();
    modalApi.setState({ loading: true, confirmDisabled: true });
    try {
      if (mode.value === 'detail') {
        if (recordID.value === undefined) throw new Error('缺少记录 ID');
        const result = await getFile(recordID.value);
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
    // 上传由 ElUpload 的自定义请求完成；此处仅关闭弹窗。
    if (mode.value === 'detail' || loadError.value) return;
    if (uploading.value) {
      ElMessage.warning('文件正在上传，请稍候');
      return;
    }
    modalApi.close();
  },
});

// 自定义上传：走统一请求客户端，携带会话令牌。
const customRequest: UploadProps['httpRequest'] = async (
  options: UploadRequestOptions,
) => {
  uploading.value = true;
  modalApi.lock();
  try {
    await uploadFile(options.file as File);
    ElMessage.success('上传成功');
    options.onSuccess({});
    uploadRef.value?.clearFiles();
    emit('success');
    modalApi.close();
  } catch (error) {
    options.onError(error as never);
  } finally {
    uploading.value = false;
    modalApi.unlock();
  }
};

const beforeUpload: UploadProps['beforeUpload'] = (file) => {
  if (file.size <= 0 || file.size > 10 * 1024 * 1024) {
    ElMessage.error('文件大小需在 1B—10MiB 之间');
    return false;
  }
  return true;
};
</script>

<template>
  <Modal :title="modalTitle" :show-confirm-button="mode === 'upload'" class="w-full max-w-2xl">
    <ElAlert v-if="loadError" title="加载失败，请关闭后重试" type="error" :closable="false" />
    <ElDescriptions v-else-if="mode === 'detail'" :column="1" border>
      <ElDescriptionsItem v-for="field in fields" :key="field.name" :label="field.label">
        {{ fieldText(field.name, record?.[field.name]) }}
      </ElDescriptionsItem>
    </ElDescriptions>
    <template v-else>
      <ElAlert
        class="mb-4"
        title="仅允许白名单类型，单文件不超过 10MiB；文件名会规范化，磁盘路径由服务端生成。"
        type="info"
        :closable="false"
      />
      <ElUpload
        ref="uploadRef"
        drag
        :limit="1"
        :auto-upload="true"
        :http-request="customRequest"
        :before-upload="beforeUpload"
      >
        <div class="py-8 text-center">
          <div class="text-base">将文件拖到此处，或点击选择文件</div>
          <div class="mt-1 text-sm text-gray-400">如 .png .pdf .csv .zip 等白名单类型</div>
        </div>
      </ElUpload>
    </template>
  </Modal>
</template>
