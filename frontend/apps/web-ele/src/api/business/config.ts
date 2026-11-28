import { requestClient } from '#/api/request';

export namespace ConfigApi {
  export type ID = number;
  export type ValueType = 'string' | 'number' | 'boolean' | 'json';
  export type Kind = 'system' | 'public';

  export interface Row {
    id: ID;
    key: string;
    value: string;
    defaultValue: string;
    valueType: ValueType;
    kind: Kind;
    remark?: string;
    createdAt?: string;
    updatedAt?: string;
  }

  export interface Payload {
    key: string;
    value: string;
    defaultValue: string;
    valueType: ValueType;
    kind: Kind;
    remark?: string;
  }

  export interface Query {
    page: number;
    pageSize: number;
    key?: string;
    prefix?: string;
    kind?: Kind;
  }

  export interface PageResult {
    items: Row[];
    total: number;
  }

  // 可下发前端参数的最小视图，不含默认值、备注与任何密钥。
  export interface PublicItem {
    key: string;
    value: string;
    valueType: ValueType;
  }
}

const baseURL = '/api/system/configs';
const readBaseURL = '/api/system/config';

export function getConfigList(params: ConfigApi.Query) {
  return requestClient.get<ConfigApi.PageResult>(baseURL, { params });
}
export function getConfig(id: ConfigApi.ID) {
  return requestClient.get<ConfigApi.Row>(`${baseURL}/${encodeURIComponent(String(id))}`);
}
export function createConfig(data: ConfigApi.Payload) {
  return requestClient.post<ConfigApi.Row>(baseURL, data);
}
export function updateConfig(id: ConfigApi.ID, data: ConfigApi.Payload) {
  return requestClient.put<ConfigApi.Row>(`${baseURL}/${encodeURIComponent(String(id))}`, data);
}
export function deleteConfig(id: ConfigApi.ID) {
  return requestClient.delete(`${baseURL}/${encodeURIComponent(String(id))}`);
}

// 按 key 读取（后端维护用，返回完整记录）。
export function getConfigByKey(key: string) {
  return requestClient.get<ConfigApi.Row>(`${readBaseURL}/by-key`, { params: { key } });
}
// 按前缀批量读取（后端维护用，返回完整记录）。
export function getConfigByPrefix(prefix: string) {
  return requestClient.get<ConfigApi.Row[]>(`${readBaseURL}/prefix`, { params: { prefix } });
}
// 可下发前端参数（运行密钥已被后端强制剔除）。
export function getPublicConfig(prefix?: string) {
  return requestClient.get<ConfigApi.PublicItem[]>(`${readBaseURL}/public`, {
    params: { prefix: prefix || undefined },
  });
}
