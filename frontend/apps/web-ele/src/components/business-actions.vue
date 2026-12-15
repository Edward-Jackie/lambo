<script setup lang="ts">
import { ref } from 'vue';

import { useAccess } from '@vben/access';
import { Download } from '@vben/icons';

import { ElButton, ElDialog, ElDropdown, ElDropdownItem, ElDropdownMenu, ElMessage, ElMessageBox, ElUpload } from 'element-plus';

import { saveBlob } from '#/api/business/file';

const props = defineProps<{
  title: string;
  compact: boolean;
  permissions: { delete: string; export: string; import: string };
  selected: number;
  ready: boolean;
  remove: () => Promise<{ count: number }>;
  upload: (file: File) => Promise<{ count: number }>;
  templateFile: () => Promise<Blob>;
  exportFile: () => Promise<Blob>;
}>();

const { hasAccessByCodes } = useAccess();
const emit = defineEmits<{ changed: [] }>();
const busy = ref('');
const visible = ref(false);
const file = ref<File>();
const errorText = ref('');

function chooseFile(entry: { raw?: File }) {
  file.value = undefined;
  errorText.value = '';
  if (!entry.raw || !/\.xlsx$/i.test(entry.raw.name) || entry.raw.size > 5 * 1024 * 1024) {
    errorText.value = '请选择不超过 5 MB 的 .xlsx 文件';
    return;
  }
  file.value = entry.raw;
}

async function download(template: boolean) {
  if (busy.value) return;
  busy.value = template ? 'template' : 'export';
  try {
    const data = template ? await props.templateFile() : await props.exportFile();
    saveBlob(data, props.title + (template ? '导入模板' : '') + '.xlsx');
  } catch {
    // 请求客户端显示服务端返回的拒绝原因。
  } finally {
    busy.value = '';
  }
}

async function submit() {
  if (!file.value || busy.value) return;
  busy.value = 'import';
  errorText.value = '';
  try {
    const { count } = await props.upload(file.value);
    ElMessage.success(`成功导入 ${count} 条记录`);
    visible.value = false;
    emit('changed');
  } catch (error) {
    const response = (error as { response?: { data?: { message?: string } } })?.response;
    errorText.value = response?.data?.message || '导入未确认，请核对列表和文件后重试';
  } finally {
    busy.value = '';
  }
}

async function removeRows() {
  if (busy.value || !props.selected || !props.ready) return;
  busy.value = 'delete';
  try {
    await ElMessageBox.confirm(`确定删除选中的 ${props.selected} 条记录吗？删除后无法恢复。`, '批量删除', {
      confirmButtonText: '删除', cancelButtonText: '取消', type: 'warning',
    });
    if (!props.ready || !props.selected) return;
    try {
      const { count } = await props.remove();
      ElMessage.success(`已删除 ${count} 条记录`);
    } finally {
      // 记录已失效或权限已改变时也要清除勾选并回读。
      emit('changed');
    }
  } catch {
    // 取消操作无需提示，接口错误已由请求客户端展示。
  } finally {
    busy.value = '';
  }
}
</script>

<template>
  <ElDropdown v-if="compact && hasAccessByCodes([permissions.delete, permissions.import, permissions.export])"
    trigger="click" class="mr-2">
    <ElButton :loading="!!busy">{{ selected ? `已选 ${selected} 条` : '更多' }}</ElButton>
    <template #dropdown>
      <ElDropdownMenu>
        <ElDropdownItem v-if="hasAccessByCodes([permissions.import])" @click="visible = true">导入</ElDropdownItem>
        <ElDropdownItem v-if="hasAccessByCodes([permissions.export])" :disabled="!ready" @click="download(false)">
          {{ selected ? '导出所选' : '导出' }}
        </ElDropdownItem>
        <ElDropdownItem v-if="hasAccessByCodes([permissions.delete])" :disabled="!ready || !selected" @click="removeRows">批量删除</ElDropdownItem>
      </ElDropdownMenu>
    </template>
  </ElDropdown>
  <template v-else-if="!compact">
    <ElButton v-access:code="[permissions.delete]" type="danger" plain :loading="busy === 'delete'"
      :disabled="!!busy || !ready || !selected" @click="removeRows">
      批量删除{{ selected ? ` (${selected})` : '' }}
    </ElButton>
    <ElButton v-access:code="[permissions.import]" :disabled="!!busy" @click="visible = true">导入</ElButton>
    <ElButton v-access:code="[permissions.export]" :loading="busy === 'export'" :disabled="!!busy || !ready" @click="download(false)">
      <Download class="mr-1 size-4" />{{ selected ? '导出所选' : '导出' }}
    </ElButton>
  </template>
  <ElDialog v-model="visible" :title="`导入 · ${title}`" append-to-body destroy-on-close
    width="min(480px, 92vw)" :close-on-click-modal="false" :show-close="!busy" :close-on-press-escape="!busy"
    @closed="file = undefined; errorText = ''">
    <div class="mb-4 leading-6">
      仅新增记录，任一行校验失败则整批取消。请按模板填写，最多 2000 行。
      <ElButton link type="primary" :loading="busy === 'template'" :disabled="!!busy" @click="download(true)">下载模板</ElButton>
    </div>
    <ElUpload drag accept=".xlsx" :auto-upload="false" :show-file-list="false" :disabled="!!busy" :on-change="chooseFile">
      <div class="break-all">{{ file?.name || '拖入或点击选择 .xlsx 文件，最大 5 MB' }}</div>
    </ElUpload>
    <p v-if="errorText" role="alert" class="text-destructive mt-3 break-words">{{ errorText }}</p>
    <template #footer>
      <ElButton :disabled="!!busy" @click="visible = false">取消</ElButton>
      <ElButton type="primary" :loading="busy === 'import'" :disabled="!file || !!busy" @click="submit">确认导入</ElButton>
    </template>
  </ElDialog>
</template>
