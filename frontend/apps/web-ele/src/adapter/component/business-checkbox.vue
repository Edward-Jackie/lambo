<script setup lang="ts">
import type { FieldOption } from './business-fields';

import { computed } from 'vue';

import { ElCheckbox, ElCheckboxGroup } from 'element-plus';

const props = defineProps<{ disabled?: boolean; options: FieldOption[] }>();
const model = defineModel<string>();

// 保存唯一的字段值，按配置顺序序列化，勾选先后不改变查询条件。
const selected = computed({
  get: () => (model.value ? model.value.split(',') : []),
  set: (values: (number | string)[]) => {
    const checked = new Set(values);
    model.value = props.options
      .filter((item) => checked.has(String(item.value)) && !item.disabled)
      .map((item) => item.value)
      .join(',');
  },
});
</script>

<template>
  <ElCheckboxGroup v-model="selected" :disabled="disabled">
    <ElCheckbox
      v-for="option in options"
      :key="String(option.value)"
      :disabled="option.disabled"
      :value="String(option.value)"
    >
      {{ option.label }}
    </ElCheckbox>
  </ElCheckboxGroup>
</template>
