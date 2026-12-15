import { requestClient } from '#/api/request';

export namespace DictApi {
  export type ID = number;

  // 语义色调只保存标识，前端自行映射到组件外观。
  export type Tone = '' | 'danger' | 'info' | 'success' | 'warning';
  export type ValueType = 'boolean' | 'number' | 'string';

  export interface TypeRow {
    id: ID;
    code: string;
    name: string;
    enabled: boolean;
    remark?: string;
    createdAt?: string;
    updatedAt?: string;
  }

  export interface TypePayload {
    code: string;
    name: string;
    enabled: boolean;
    remark?: string;
  }

  export interface TypeQuery {
    page: number;
    pageSize: number;
    code?: string;
    name?: string;
    enabled?: boolean;
  }

  export interface ItemRow {
    id: ID;
    typeCode: string;
    itemKey: string;
    value: string;
    label: string;
    valueType: ValueType;
    tone: Tone;
    sort: number;
    enabled: boolean;
    remark?: string;
    createdAt?: string;
    updatedAt?: string;
  }

  export interface ItemPayload {
    typeCode: string;
    itemKey: string;
    value: string;
    label: string;
    valueType: ValueType;
    tone: Tone;
    sort: number;
    enabled: boolean;
    remark?: string;
  }

  export interface ItemQuery {
    page: number;
    pageSize: number;
    typeCode?: string;
    keyword?: string;
    valueType?: ValueType;
    enabled?: boolean;
  }

  export interface PageResult<T> {
    items: T[];
    total: number;
  }

  // 下拉/回显选项，含停用项，enabled 供前端区分可用与历史值。
  export interface Option {
    itemKey: string;
    value: string;
    label: string;
    valueType: ValueType;
    tone: Tone;
    sort: number;
    enabled: boolean;
  }

  export interface OptionBatch {
    types: Record<string, Option[]>;
  }

  export interface ResolvedValue {
    value: string;
    label: string;
    tone: Tone;
    status: 'active' | 'disabled' | 'unknown';
  }
}

const typeBaseURL = '/api/system/dict/types';
const itemBaseURL = '/api/system/dict/items';

export function getDictTypeList(params: DictApi.TypeQuery) {
  return requestClient.get<DictApi.PageResult<DictApi.TypeRow>>(typeBaseURL, { params });
}
export function getDictType(id: DictApi.ID) {
  return requestClient.get<DictApi.TypeRow>(`${typeBaseURL}/${encodeURIComponent(String(id))}`);
}
export function createDictType(data: DictApi.TypePayload) {
  return requestClient.post<DictApi.TypeRow>(typeBaseURL, data);
}
export function updateDictType(id: DictApi.ID, data: DictApi.TypePayload) {
  return requestClient.put<DictApi.TypeRow>(`${typeBaseURL}/${encodeURIComponent(String(id))}`, data);
}
export function deleteDictType(id: DictApi.ID) {
  return requestClient.delete(`${typeBaseURL}/${encodeURIComponent(String(id))}`);
}

export function getDictItemList(params: DictApi.ItemQuery) {
  return requestClient.get<DictApi.PageResult<DictApi.ItemRow>>(itemBaseURL, { params });
}
export function getDictItem(id: DictApi.ID) {
  return requestClient.get<DictApi.ItemRow>(`${itemBaseURL}/${encodeURIComponent(String(id))}`);
}
export function createDictItem(data: DictApi.ItemPayload) {
  return requestClient.post<DictApi.ItemRow>(itemBaseURL, data);
}
export function updateDictItem(id: DictApi.ID, data: DictApi.ItemPayload) {
  return requestClient.put<DictApi.ItemRow>(`${itemBaseURL}/${encodeURIComponent(String(id))}`, data);
}
export function deleteDictItem(id: DictApi.ID) {
  return requestClient.delete(`${itemBaseURL}/${encodeURIComponent(String(id))}`);
}

// 批量读取多个类型的字典选项：所有下拉与回显都走这里，禁止前端写死静态选项。
export function getDictOptions(codes: string[]) {
  return requestClient.get<DictApi.OptionBatch>('/api/system/dict/options', {
    params: { codes: codes.join(',') },
  });
}

export interface DictSelectOption {
  disabled?: boolean;
  label: string;
  value: string;
}

// loadDictSelectOptions 一次批量取多个类型，转成 { label, value } 选项映射。
// 仅允许选择启用项。维护字典时，可传入原值以只读方式回显已停用的当前项。
export async function loadDictSelectOptions(
  codes: string[],
  current: Record<string, string> = {},
): Promise<Record<string, DictSelectOption[]>> {
  const batch = await getDictOptions(codes);
  const result: Record<string, DictSelectOption[]> = {};
  for (const code of codes) {
    result[code] = (batch.types[code] ?? [])
      .filter((item) => item.enabled || item.value === current[code])
      .map((item) => ({
        disabled: !item.enabled,
        label: item.enabled ? item.label : `${item.label}（已停用）`,
        value: item.value,
      }));
  }
  return result;
}

// dictOptionsApi 供 VbenForm 的 ApiSelect 直接消费，天然处理加载与空态。
export function dictOptionsApi(code: string) {
  return async (): Promise<DictSelectOption[]> => {
    const options = await loadDictSelectOptions([code]);
    return options[code] ?? [];
  };
}

// 历史值回显：保留原值，停用/未知返回中文标注。
export function resolveDictValues(typeCode: string, values: string[]) {
  return requestClient.post<DictApi.ResolvedValue[]>('/api/system/dict/resolve', {
    typeCode,
    values,
  });
}
