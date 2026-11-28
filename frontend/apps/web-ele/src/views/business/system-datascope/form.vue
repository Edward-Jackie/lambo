<script lang="ts" setup>
import type { DataScopeApi } from '#/api/business/system-datascope';
import type { SelectOption } from './data';

import { computed, ref } from 'vue';

import { useVbenModal } from '@vben/common-ui';

import {
  ElAlert,
  ElDescriptions,
  ElDescriptionsItem,
  ElMessage,
} from 'element-plus';

import { useVbenForm } from '#/adapter/form';
import {
  createDataScopeConfig,
  getDataScopeConfig,
  getDataScopeOptions,
  updateDataScopeConfig,
} from '#/api/business/system-datascope';

import {
  CUSTOM_SCOPE_VALUE,
  fields,
  getFormSchema,
  title,
} from './data';

interface ModalData {
  // id 即角色 ID；配置是角色属性的 upsert 投影，不是独立实体。
  id?: DataScopeApi.ID;
  mode: 'create' | 'detail' | 'edit';
  roles?: DataScopeApi.Row[];
  deptOptions?: SelectOption[];
}

const emit = defineEmits<{ success: [] }>();
const record = ref<DataScopeApi.Row>();
const mode = ref<ModalData['mode']>('create');
const loadError = ref(false);
const emptyOptions = ref(false);
const recordID = ref<DataScopeApi.ID>();
const scopeOptions = ref<DataScopeApi.Option[]>([]);
const deptOptions = ref<SelectOption[]>([]);
const modalTitle = computed(
  () =>
    `${mode.value === 'create' ? '新增' : mode.value === 'edit' ? '设置' : '详情'} · ${title}`,
);
const detailScope = computed(() =>
  scopeOptions.value.find((option) => option.value === record.value?.dataScope),
);
const detailScopeLabel = computed(
  () => detailScope.value?.label ?? record.value?.dataScope ?? '—',
);
const detailScopeDesc = computed(() => detailScope.value?.description ?? '—');
const detailDeptNames = computed(() => {
  const ids = record.value?.deptIds ?? [];
  if (ids.length === 0) return '—';
  return ids
    .map(
      (id) =>
        deptOptions.value.find((option) => option.value === id)?.label ??
        `#${id}`,
    )
    .join('、');
});
// 档位中文名来自后端选项，避免前端硬编码五档标签。
const customLabel = computed(
  () =>
    scopeOptions.value.find((option) => option.value === CUSTOM_SCOPE_VALUE)
      ?.label ?? CUSTOM_SCOPE_VALUE,
);
let requestSequence = 0;
let saving = false;

const [Form, formApi] = useVbenForm({
  schema: getFormSchema('create', [], [], []),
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
    emptyOptions.value = false;
    modalApi.setState({ loading: true, confirmDisabled: true });
    try {
      // 五档选项走后端单一真源；角色/部门选项由页面复用列表数据传入，避免重复请求。
      const options = await getDataScopeOptions();
      if (sequence !== requestSequence) return;
      scopeOptions.value = options;
      deptOptions.value = data?.deptOptions ?? [];
      emptyOptions.value = options.length === 0;

      if (mode.value !== 'detail') {
        formApi.setState({
          schema: getFormSchema(
            mode.value,
            options,
            data?.roles ?? [],
            deptOptions.value,
          ),
        });
        await formApi.reset();
      }
      if (sequence !== requestSequence) return;
      if (mode.value !== 'create') {
        if (recordID.value === undefined) throw new Error('缺少角色 ID');
        const result = await getDataScopeConfig(recordID.value);
        if (sequence !== requestSequence) return;
        record.value = result;
        if (mode.value === 'edit') {
          await formApi.setValues({
            dataScope: result.dataScope,
            deptIds: result.deptIds,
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
    if (loadError.value || emptyOptions.value || mode.value === 'detail' || saving)
      return;
    saving = true;
    modalApi.lock();
    try {
      const { valid } = await formApi.validate();
      if (!valid) return;
      const values = (await formApi.getValues()) as Record<string, unknown>;
      const dataScope = values.dataScope as string;
      // deptIds 必须是数组（哪怕为空）；非自定义档位后端拒绝携带部门，故强制清空。
      const payload: DataScopeApi.Payload = {
        dataScope,
        deptIds:
          dataScope === CUSTOM_SCOPE_VALUE
            ? ((values.deptIds as number[] | undefined) ?? [])
            : [],
      };
      if (mode.value === 'create') {
        const roleId = values.roleId as number | undefined;
        if (roleId === undefined) throw new Error('请选择角色');
        await createDataScopeConfig({ roleId, ...payload });
      } else {
        if (recordID.value === undefined) throw new Error('缺少角色 ID');
        await updateDataScopeConfig(recordID.value, payload);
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
      v-else-if="emptyOptions"
      title="数据范围选项为空，请检查后端 /api/system/datascope-options 接口"
      type="warning"
      :closable="false"
    />
    <ElDescriptions v-else-if="mode === 'detail'" :column="1" border>
      <ElDescriptionsItem
        v-for="field in fields"
        :key="field.name"
        :label="field.label"
      >
        {{ record?.[field.name] ?? '—' }}
      </ElDescriptionsItem>
      <ElDescriptionsItem label="数据范围">{{
        detailScopeLabel
      }}</ElDescriptionsItem>
      <ElDescriptionsItem label="范围说明">{{
        detailScopeDesc
      }}</ElDescriptionsItem>
      <ElDescriptionsItem label="自定义部门">{{
        detailDeptNames
      }}</ElDescriptionsItem>
    </ElDescriptions>
    <template v-else>
      <ElAlert
        class="mb-4"
        :title="`档位由后端选项接口下发；选择「${customLabel}」时可配置部门，其它档位会清空部门清单。保存后相关角色需重新登录生效。`"
        type="info"
        :closable="false"
      />
      <Form />
    </template>
  </Modal>
</template>
