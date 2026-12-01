<script lang="ts" setup>
import type { MenuNode } from '#/api/business/management';

import { ref, watch } from 'vue';
import { IconifyIcon } from '@vben/icons';
import { ElInput, ElTree } from 'element-plus';

defineProps<{ nodes: MenuNode[]; label: string }>();
const selected = defineModel<number[]>({ required: true });
const tree = ref<InstanceType<typeof ElTree>>();
const search = ref('');
watch(search, (value) => tree.value?.filter(value.trim()));
function matches(query: string, node: Record<string, unknown>) {
  return (
    !query ||
    (String(node.name ?? '') + ' ' + String(node.permission ?? ''))
      .toLowerCase()
      .includes(query.toLowerCase())
  );
}
function checked(_node: unknown, values: { checkedKeys: (number | string)[] }) {
  selected.value = values.checkedKeys.map(Number);
}
</script>

<template>
  <ElInput
    v-model="search"
    clearable
    :aria-label="'搜索' + label"
    placeholder="按菜单名称或权限码搜索"
    class="mb-2"
  />
  <ElTree
    ref="tree"
    :data="nodes"
    node-key="id"
    show-checkbox
    check-strictly
    :default-checked-keys="selected"
    :filter-node-method="matches"
    :props="{ label: 'name', children: 'children', disabled: 'disabled' }"
    :empty-text="'暂无' + label"
    @check="checked"
  >
    <template #default="{ data }">
      <span
        class="flex min-w-0 items-center gap-2"
        :title="data.permission || data.name"
      >
        <IconifyIcon
          :icon="
            data.icon ||
            (data.kind === 'button'
              ? 'lucide:key-round'
              : data.kind === 'directory'
                ? 'lucide:folder'
                : 'lucide:file-text')
          "
          class="size-4 shrink-0 text-muted-foreground"
        />
        <span class="truncate">{{ data.name }}</span>
        <span
          v-if="data.permission"
          class="truncate text-xs text-muted-foreground"
          >{{ data.permission }}</span
        >
      </span>
    </template>
  </ElTree>
</template>
