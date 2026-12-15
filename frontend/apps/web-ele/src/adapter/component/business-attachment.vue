<script setup lang="ts">
import type { UploadProps } from 'element-plus';

import { computed, inject, ref, watch } from 'vue';

import { useAccess } from '@vben/access';
import { Plus } from '@vben/icons';

import {
  ElButton,
  ElImage,
  ElImageViewer,
  ElMessage,
  ElUpload,
} from 'element-plus';

import {
  downloadFile,
  getFile,
  saveBlob,
  uploadFile,
} from '#/api/business/file';

import { pendingUploadsKey } from './business-fields';

const props = defineProps<{
  compact?: boolean;
  disabled?: boolean;
  image?: boolean;
  readonly?: boolean;
}>();
const model = defineModel<string>();
const { hasAccessByCodes } = useAccess();
const canDownload = computed(() => hasAccessByCodes(['system:file:download']));
const canQuery = computed(() => hasAccessByCodes(['system:file:query']));
const canUpload = computed(
  () => !props.readonly && hasAccessByCodes(['system:file:upload']),
);
const pending = inject(pendingUploadsKey, undefined);
const uploading = ref(false);
const loading = ref(false);
const preview = ref('');
const viewerOpen = ref(false);
const filename = ref('');
const fileId = computed(() => {
  const value = Number(model.value);
  return Number.isSafeInteger(value) &&
    value > 0 &&
    String(value) === model.value
    ? value
    : undefined;
});
let revision = 0;

function clearPreview() {
  viewerOpen.value = false;
  if (preview.value) URL.revokeObjectURL(preview.value);
  preview.value = '';
}

// 表格只在点击时下载。编辑和详情通过带会话的系统文件接口获取缩略图。
watch(
  [fileId, canDownload, canQuery],
  ([id, allowed, query], _, onCleanup) => {
    const request = ++revision;
    onCleanup(() => {
      revision++;
      clearPreview();
    });
    loading.value = false;
    filename.value = '';
    if (!id || props.compact) return;
    if (query) {
      getFile(id)
        .then((file) => {
          if (request === revision) filename.value = file.name;
        })
        .catch(() => {
          // 文件不存在时保留原引用，允许更换。
        });
    }
    if (props.image && allowed) void readFile('thumbnail');
  },
  { immediate: true },
);

async function readFile(action: 'download' | 'preview' | 'thumbnail') {
  const id = fileId.value;
  if (!id || !canDownload.value || loading.value) return;
  const request = revision;
  loading.value = true;
  try {
    const blob = await downloadFile(id);
    if (request !== revision) return;
    if (action === 'download') {
      let name = filename.value;
      if (!name && canQuery.value) {
        const file = await getFile(id);
        name = file.name;
      }
      if (request === revision) saveBlob(blob, name || `附件-${id}`);
    } else {
      if (!/^image\/(?:bmp|gif|jpeg|png|webp)$/i.test(blob.type)) {
        ElMessage.error('该附件不是可预览的图片');
        return;
      }
      clearPreview();
      preview.value = URL.createObjectURL(blob);
      viewerOpen.value = action === 'preview';
    }
  } catch {
    // 请求客户端已显示错误。
  } finally {
    if (request === revision) loading.value = false;
  }
}

const beforeUpload: UploadProps['beforeUpload'] = (file) => {
  if (!canUpload.value || props.disabled || uploading.value) return false;
  if (file.size <= 0 || file.size > 10 * 1024 * 1024) {
    ElMessage.error('文件大小需在 1B—10MiB 之间');
    return false;
  }
  if (props.image && !/\.(?:bmp|gif|jpe?g|png|webp)$/i.test(file.name)) {
    ElMessage.error('请选择 PNG、JPEG、GIF、WebP 或 BMP 图片');
    return false;
  }
  return true;
};

const upload: UploadProps['httpRequest'] = async ({ file }) => {
  uploading.value = true;
  if (pending) pending.value++;
  try {
    const result = await uploadFile(file);
    model.value = String(result.id);
    ElMessage.success('上传成功');
    return result;
  } finally {
    uploading.value = false;
    if (pending) pending.value--;
  }
};
</script>

<template>
  <div class="flex flex-wrap items-center gap-2">
    <template v-if="fileId">
      <ElImage
        v-if="preview && !compact"
        :src="preview"
        :preview-src-list="[preview]"
        class="size-16 rounded"
        fit="cover"
        preview-teleported
      />
      <span v-if="!compact" class="break-all">{{
        filename || `附件 #${fileId}`
      }}</span>
      <ElButton
        v-if="image && canDownload && (compact || !preview)"
        :loading="loading"
        link
        type="primary"
        @click="readFile('preview')"
        >预览</ElButton
      >
      <ElImageViewer
        v-if="viewerOpen"
        :url-list="[preview]"
        teleported
        @close="clearPreview"
      />
      <ElButton
        v-if="canDownload && !(image && compact)"
        :loading="loading"
        link
        type="primary"
        @click="readFile('download')"
        >下载</ElButton
      >
      <span v-if="compact && !canDownload">附件 #{{ fileId }}</span>
    </template>
    <span v-else-if="readonly">{{ model ? '附件编号无效' : '—' }}</span>
    <ElUpload
      v-if="canUpload"
      :accept="image ? '.jpg,.jpeg,.png,.webp,.bmp,.gif' : undefined"
      :disabled="disabled || uploading"
      :before-upload="beforeUpload"
      :http-request="upload"
      :show-file-list="false"
    >
      <ElButton :disabled="disabled" :loading="uploading">
        <Plus class="mr-1 size-4" />
        {{ fileId ? '更换' : '上传' }}{{ image ? '图片' : '文件' }}
      </ElButton>
    </ElUpload>
    <ElButton
      v-if="!readonly && model"
      link
      type="danger"
      :disabled="disabled || uploading"
      @click="model = ''"
      >移除关联</ElButton
    >
    <span v-if="!readonly && !canUpload && !model" class="text-muted-foreground"
      >暂无上传权限</span
    >
  </div>
</template>
