<script lang="ts" setup>
import type { MenuNode } from '#/api/business/management';

import { computed, ref, watch } from 'vue';

import { IconifyIcon } from '@vben/icons';

import { ElButton, ElInput, ElMessage, ElTree } from 'element-plus';

const props = defineProps<{ label: string; nodes: MenuNode[] }>();
const selected = defineModel<number[]>({ required: true });
const tree = ref<InstanceType<typeof ElTree>>();
const search = ref('');
const query = computed(() => search.value.trim().toLowerCase());
const byId = computed(() => {
  const index = new Map<number, MenuNode>();
  function visit(nodes: MenuNode[]) {
    for (const node of nodes) {
      index.set(node.id, node);
      if (node.children) visit(node.children);
    }
  }
  visit(props.nodes);
  return index;
});

// 命中页面时展示整页按钮。仅命中单个按钮时隐藏整页操作，避免改动筛选外的授权。
function matches(node?: MenuNode) {
  return (
    !!node &&
    `${node.name} ${node.permission ?? ''}`.toLowerCase().includes(query.value)
  );
}

function filterNode(_query: string, data: Record<string, unknown>) {
  const node = byId.value.get(Number(data.id));
  return (
    matches(node) ||
    (node?.kind === 'button' && matches(byId.value.get(node.parentId)))
  );
}

watch(query, (value) => tree.value?.filter(value));
// 默认勾选键只会补选。回显和批量取消需要用完整的选择结果同步树。
watch(
  [tree, selected, () => props.nodes],
  () => {
    tree.value?.setCheckedKeys(selected.value);
  },
  { flush: 'post' },
);

const pages = computed(() => {
  const ids = new Set(selected.value);
  const result = new Map<
    number,
    { count: number; items: MenuNode[]; total: number }
  >();
  for (const page of byId.value.values()) {
    if (page.kind !== 'page' || page.disabled || !matches(page)) continue;
    const buttons = page.children?.filter(
      (item) => item.kind === 'button' && !item.disabled,
    );
    if (!buttons?.length) continue;
    const items = [page, ...buttons];
    result.set(page.id, {
      items,
      count: items.filter((item) => ids.has(item.id)).length,
      total: items.length,
    });
  }
  return result;
});

function change(node: MenuNode, checked: boolean, scope: 'node' | 'page') {
  const items = scope === 'page' ? pages.value.get(node.id)?.items : [node];
  if (!items || node.disabled) return;
  const ids = new Set(selected.value);
  for (const item of items) {
    if (checked) ids.add(item.id);
    else ids.delete(item.id);
  }
  // 后端保存时会补齐上级。保留仍有选中子项的页面，包括不可编辑的授权。
  if (!checked && node.children?.some((child) => ids.has(child.id))) {
    ids.add(node.id);
    if (scope === 'node') ElMessage.info('请先取消下级权限');
  }
  // 委派树的目录不可选。清空一页时只移除已无其他选中子项的上级目录。
  let parent = byId.value.get(node.parentId);
  while (parent && !parent.disabled) {
    if (checked) ids.add(parent.id);
    else if (
      parent.kind === 'directory' &&
      !parent.children?.some((child) => ids.has(child.id))
    ) {
      ids.delete(parent.id);
    }
    parent = byId.value.get(parent.parentId);
  }
  selected.value = [...ids];
}

function onCheck(node: MenuNode, values: { checkedKeys: (number | string)[] }) {
  change(node, values.checkedKeys.includes(node.id), 'node');
}
</script>

<template>
  <ElInput
    v-model="search"
    clearable
    :aria-label="`搜索${label}`"
    placeholder="按菜单名称或权限码搜索"
    class="mb-2"
  />
  <ElTree
    ref="tree"
    :data="nodes"
    node-key="id"
    show-checkbox
    check-strictly
    :filter-node-method="filterNode"
    :props="{ label: 'name', children: 'children', disabled: 'disabled' }"
    :empty-text="`暂无${label}`"
    @check="onCheck"
  >
    <template #default="{ data }">
      <span
        class="flex min-w-0 flex-1 items-center gap-2 pr-2"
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
          class="hidden truncate text-xs text-muted-foreground sm:block"
        >
          {{ data.permission }}
        </span>
        <span
          v-if="pages.has(data.id)"
          class="ml-auto flex shrink-0 items-center gap-2"
          @click.stop
          @keydown.stop
        >
          <span
            class="text-xs tabular-nums text-muted-foreground"
            title="已选权限 / 可选权限"
          >
            {{ pages.get(data.id)?.count }}/{{ pages.get(data.id)?.total }}
          </span>
          <ElButton
            link
            size="small"
            type="primary"
            :aria-label="`全选本页 · ${data.name}`"
            :disabled="pages.get(data.id)?.count === pages.get(data.id)?.total"
            @click="change(data, true, 'page')"
          >
            全选本页
          </ElButton>
          <ElButton
            class="!ml-0"
            link
            size="small"
            :aria-label="`清空本页 · ${data.name}`"
            :disabled="!pages.get(data.id)?.count"
            @click="change(data, false, 'page')"
          >
            清空本页
          </ElButton>
        </span>
      </span>
    </template>
  </ElTree>
</template>
