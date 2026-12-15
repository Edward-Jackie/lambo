<script setup lang="ts">
import { VbenTiptap } from '@vben/plugins/tiptap';

import { editorText } from './business-fields';

defineProps<{ disabled?: boolean; readonly?: boolean }>();
const model = defineModel<string>();

function update(html: string) {
  model.value = editorText(html) || /<img\s/i.test(html) ? html : '';
}
</script>

<template>
  <!-- 编辑和详情都走编辑器的文档解析，关闭使用原始 HTML 的预览弹窗。 -->
  <VbenTiptap
    :editable="!readonly && !disabled"
    :toolbar="!readonly"
    :min-height="readonly ? 0 : 140"
    :model-value="model ?? ''"
    :previewable="false"
    :placeholder="readonly ? '' : '请输入内容'"
    @update:model-value="update"
  />
</template>
