import { requestClient } from '#/api/request';

export namespace SystemPostApi {
  export type ID = number;

  // 字段与 backend/internal/system/model/post.go 的 SystemPost 对齐。
  export interface Row {
    id: ID;
    code: string;
    name: string;
    sort: number;
    enabled: boolean;
    remark?: string;
    createdAt?: string;
    updatedAt?: string;
  }

  // 与 decodeSystemPostPayload 白名单一致：code/name/sort/enabled 必填，remark 可选。
  export interface Payload {
    code: string;
    name: string;
    sort: number;
    enabled: boolean;
    remark?: string;
  }

  // SystemPostQuery 为分页查询，默认 page=1、pageSize=20。
  export interface Query {
    page: number;
    pageSize: number;
    code?: string;
    name?: string;
    enabled?: boolean;
  }

  export interface PageResult {
    items: Row[];
    total: number;
  }
}

const baseURL = '/api/system/posts';

export function getSystemPostList(params: SystemPostApi.Query) {
  return requestClient.get<SystemPostApi.PageResult>(baseURL, { params });
}
export function getSystemPost(id: SystemPostApi.ID) {
  return requestClient.get<SystemPostApi.Row>(
    `${baseURL}/${encodeURIComponent(String(id))}`,
  );
}
export function createSystemPost(data: SystemPostApi.Payload) {
  return requestClient.post<SystemPostApi.Row>(baseURL, data);
}
export function updateSystemPost(
  id: SystemPostApi.ID,
  data: SystemPostApi.Payload,
) {
  return requestClient.put<SystemPostApi.Row>(
    `${baseURL}/${encodeURIComponent(String(id))}`,
    data,
  );
}
export function deleteSystemPost(id: SystemPostApi.ID) {
  return requestClient.delete(`${baseURL}/${encodeURIComponent(String(id))}`);
}
