{{- $attachments := false -}}
{{- $editor := false -}}
{{- range .Fields -}}
  {{- if or (eq .Widget "file") (eq .Widget "image") }}{{ $attachments = true }}{{ end -}}
  {{- if eq .Widget "editor" }}{{ $editor = true }}{{ end -}}
{{- end -}}
<script lang="ts" setup>
import type { {{.StructName}}Api } from '#/api/business/{{.Name}}';

import { computed, {{if .UsesAttachment}}provide, {{end}}ref } from 'vue';

import { useVbenModal } from '@vben/common-ui';

import { ElAlert, ElDescriptions, ElDescriptionsItem, ElMessage } from 'element-plus';

{{if or $attachments $editor}}import { {{if $attachments}}BusinessAttachment, {{end}}{{if $editor}}BusinessEditor, {{end}}{{if .UsesAttachment}}pendingUploadsKey, {{end}}} from '#/adapter/component/business-fields';
{{end}}import { useVbenForm } from '#/adapter/form';
import { create{{.StructName}}, get{{.StructName}}, update{{.StructName}} } from '#/api/business/{{.Name}}';

import { fields, fieldText, getFormSchema, title } from './data';

// 此组件与页面共用一份字段定义；只读字段不进入提交体。
interface ModalData {
  id?: {{.StructName}}Api.ID;
  mode: 'create' | 'detail' | 'edit';
}

const emit = defineEmits<{ success: [] }>();
const record = ref<{{.StructName}}Api.Row>();
const mode = ref<ModalData['mode']>('create');
const loadError = ref(false);
const recordID = ref<{{.StructName}}Api.ID>();
const modalTitle = computed(() => `${mode.value === 'create' ? '新增' : mode.value === 'edit' ? '编辑' : '详情'} · ${title}`);
let requestSequence = 0;
let saving = false;
{{if .UsesAttachment}}
const pendingUploads = ref(0);
provide(pendingUploadsKey, pendingUploads);
function uploadsReady() {
  if (!pendingUploads.value) return true;
  ElMessage.warning('文件正在上传，请稍候');
  return false;
}
{{end}}

const [Form, formApi] = useVbenForm<{{.StructName}}Api.Payload>({
  schema: getFormSchema(),
  showDefaultActions: false,
  commonConfig: { componentProps: { class: 'w-full' } },
});

const [Modal, modalApi] = useVbenModal<ModalData>({
{{if $editor}}  // 富文本内部含预览弹窗，关闭后重建主表单，避免下一次打开仍指向子弹窗。
  destroyOnClose: true,
{{end}}{{if .UsesAttachment}}  onBeforeClose: uploadsReady,
{{end}}  onOpenChange: async (open) => {
    const sequence = ++requestSequence;
    if (!open) return;
    const data = modalApi.getData();
    mode.value = data?.mode ?? 'create';
    recordID.value = data?.id;
    record.value = undefined;
    loadError.value = false;
    modalApi.setState({ loading: true, confirmDisabled: true });
    try {
      // 详情模式不渲染编辑表单，不能等待它挂载后再加载记录。
      if (mode.value !== 'detail') await formApi.reset();
      if (sequence !== requestSequence) return;
      if (mode.value !== 'create') {
        if (recordID.value === undefined) throw new Error('缺少记录 ID');
        const result = await get{{.StructName}}(recordID.value);
        if (sequence !== requestSequence) return;
        record.value = result;
        if (mode.value === 'edit') {
          await formApi.setValues({
{{range .EditableFields}}            {{.Name}}: result.{{.Name}},
{{end}}          });
        }
      }
      if (sequence === requestSequence) modalApi.setState({ confirmDisabled: false });
    } catch {
      if (sequence === requestSequence) loadError.value = true;
    } finally {
      if (sequence === requestSequence) modalApi.setState({ loading: false });
    }
  },
  onConfirm: async () => {
    if (loadError.value || mode.value === 'detail' || saving{{if .UsesAttachment}} || !uploadsReady(){{end}}) return;
    saving = true;
    modalApi.lock();
    try {
      const { valid } = await formApi.validate();
      if (!valid) return;
      const values = await formApi.getValues();
      const payload: {{.StructName}}Api.Payload = {
{{range .EditableFields}}        {{.Name}}: {{if and (not .Required) (eq .Type "string")}}values.{{.Name}} === '' ? undefined : {{end}}values.{{.Name}}{{if not .Required}} ?? undefined{{end}},
{{end}}      };
      if (mode.value === 'edit') {
        if (recordID.value === undefined) throw new Error('缺少记录 ID');
        await update{{.StructName}}(recordID.value, payload);
      } else {
        await create{{.StructName}}(payload);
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
    <ElDescriptions v-else-if="mode === 'detail'" :column="1" border>
      <ElDescriptionsItem v-for="field in fields" :key="field.name" :label="field.label">
{{if $attachments}}        <BusinessAttachment
          v-if="field.widget === 'file' || field.widget === 'image'"
          :model-value="String(record?.[field.name] ?? '')"
          :image="field.widget === 'image'"
          readonly
        />
{{end}}{{if $editor}}        <BusinessEditor
          v-{{if $attachments}}else-{{end}}if="field.widget === 'editor' && record?.[field.name]"
          :model-value="String(record?.[field.name] ?? '')"
          readonly
        />
{{end}}        <span{{if or $attachments $editor}} v-else{{end}} class="whitespace-pre-wrap break-words">{{`{{ fieldText(field.name, record?.[field.name]) }}`}}</span>
      </ElDescriptionsItem>
    </ElDescriptions>
    <Form v-else />
  </Modal>
</template>
