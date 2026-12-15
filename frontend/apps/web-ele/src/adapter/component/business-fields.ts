import type { InjectionKey, Ref } from 'vue';

import { defineAsyncComponent } from 'vue';

export type FieldOption = {
  disabled?: boolean;
  label: string;
  parent?: number | string;
  value: boolean | number | string;
};

interface TreeOption extends FieldOption {
  children: TreeOption[];
}

export const BusinessAttachment = defineAsyncComponent(
  () => import('./business-attachment.vue'),
);
export const BusinessCheckbox = defineAsyncComponent(
  () => import('./business-checkbox.vue'),
);
export const BusinessEditor = defineAsyncComponent(
  () => import('./business-editor.vue'),
);

// 每个弹窗独立计数，避免一个附件完成时提前允许提交另一个仍在上传的字段。
export const pendingUploadsKey: InjectionKey<Ref<number>> =
  Symbol('业务附件上传');

export function treeProps(options: FieldOption[] = []) {
  const nodes = new Map<FieldOption['value'], TreeOption>();
  for (const option of options) {
    nodes.set(option.value, { ...option, children: [] });
  }
  const data: TreeOption[] = [];
  for (const node of nodes.values()) {
    const parent =
      node.parent === undefined ? undefined : nodes.get(node.parent);
    (parent ? parent.children : data).push(node);
  }
  return {
    data,
    checkStrictly: true,
    filterable: true,
    nodeKey: 'value',
    valueKey: 'value',
    props: {
      label: 'label',
      value: 'value',
      children: 'children',
      disabled: 'disabled',
    },
  };
}

export function validChoice(
  widget: string,
  options: FieldOption[] = [],
  value: unknown,
) {
  const values =
    widget === 'checkbox' && typeof value === 'string'
      ? value.split(',')
      : [value];
  return (
    new Set(values).size === values.length &&
    values.every((v) =>
      options.some((option) => !option.disabled && option.value === v),
    )
  );
}

// 仅从离线模板读取纯文本，不将用户输入的标签直接插入页面。
export function editorText(html: string) {
  const template = document.createElement('template');
  template.innerHTML = html;
  return template.content.textContent?.trim() ?? '';
}

export function displayField(
  widget: string,
  options: FieldOption[] = [],
  value: unknown,
) {
  if (
    value === '' ||
    (typeof value !== 'string' &&
      typeof value !== 'number' &&
      typeof value !== 'boolean')
  )
    return '—';
  if (widget === 'editor') return editorText(String(value)) || '—';
  const values =
    widget === 'checkbox' && typeof value === 'string'
      ? value.split(',')
      : [value];
  return values
    .map((v) => {
      const option = options.find((item) => item.value === v);
      if (!option) return String(v);
      return option.disabled ? `${option.label}（已停用）` : option.label;
    })
    .join('、');
}
