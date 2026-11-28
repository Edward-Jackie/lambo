import { requestClient } from '#/api/request';

export namespace AuditApi {
  export type ID = number;
  export type Category = 'login' | 'operation';
  export type Result = 'success' | 'failure';

  export interface Row {
    id: ID;
    requestId: string;
    category: Category;
    actorId: number;
    actorName: string;
    module: string;
    action: string;
    result: Result;
    durationMs: number;
    summary: string;
    ip: string;
    createdAt?: string;
  }

  // 登记日志的可编辑字段；操作者、请求 ID、IP、时间由服务端补全。
  export interface Payload {
    category: Category;
    module: string;
    action: string;
    result: Result;
    durationMs: number;
    summary: string;
    fields?: Record<string, unknown>;
  }

  export interface Query {
    page: number;
    pageSize: number;
    actorId?: number;
    category?: Category;
    module?: string;
    result?: Result;
    // RFC3339 或「YYYY-MM-DD HH:MM:SS」
    startTime?: string;
    endTime?: string;
  }

  export interface PageResult {
    items: Row[];
    total: number;
  }
}

const baseURL = '/api/system/audit-logs';

export function getAuditLogList(params: AuditApi.Query) {
  return requestClient.get<AuditApi.PageResult>(baseURL, { params });
}
export function getAuditLog(id: AuditApi.ID) {
  return requestClient.get<AuditApi.Row>(`${baseURL}/${encodeURIComponent(String(id))}`);
}
export function createAuditLog(data: AuditApi.Payload) {
  return requestClient.post<AuditApi.Row>(baseURL, data);
}
export function deleteAuditLog(id: AuditApi.ID) {
  return requestClient.delete(`${baseURL}/${encodeURIComponent(String(id))}`);
}
