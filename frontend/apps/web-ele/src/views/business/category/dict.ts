// #region lambo:generated
// 由 Lambo 契约生成；选项、查询筛选与详情回显复用同一份定义。生成区外可追加手写逻辑。
// 契约：docs/contracts/category.json（v1.0.0）

export type CategoryStatus = 1 | 0;

export interface CategoryStatusOption {
  value: number;
  label: string;
  description?: string;
  tone?: string;
  disabled?: boolean;
  sort?: number;
}

export const CategoryStatusOptions: CategoryStatusOption[] = [
  { value: 1, label: "启用", description: "正常展示与使用", tone: "success", disabled: false, sort: 1 },
  { value: 0, label: "停用", description: "不再参与新增可选范围", tone: "info", disabled: false, sort: 2 },
];

export const activeCategoryStatusOptions = CategoryStatusOptions.filter((item) => !item.disabled);

export function categoryStatusLabel(
  value: number | null | undefined,
): string {
  if (value === null || value === undefined) return '—';
  const found = CategoryStatusOptions.find((item) => item.value === value);
  if (!found) return '未知（' + String(value) + '）';
  return found.disabled ? found.label + '（已停用）' : found.label;
}

export function categoryStatusTone(
  value: number | null | undefined,
): string {
  if (value === null || value === undefined) return 'info';
  const found = CategoryStatusOptions.find((item) => item.value === value);
  return found?.tone ?? 'danger';
}

export function isKnownCategoryStatus(value: number): boolean {
  return CategoryStatusOptions.some((item) => item.value === value);
}

// #endregion lambo:generated
