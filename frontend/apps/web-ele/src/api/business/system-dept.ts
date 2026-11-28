import { requestClient } from '#/api/request';

export namespace SystemDeptApi {
  export type ID = number;

  // 字段与 backend/internal/system/model/dept.go 的 SystemDept 对齐；
  // ancestors 由后端按父链维护，不接受前端写入。
  export interface Row {
    id: ID;
    parentId: number;
    ancestors: string;
    name: string;
    sort: number;
    leader?: string;
    enabled: boolean;
    remark?: string;
    createdAt?: string;
    updatedAt?: string;
  }

  // 与 decodeSystemDeptPayload 白名单一致：parentId/name/sort/enabled 必填，leader/remark 可选。
  export interface Payload {
    parentId: number;
    name: string;
    sort: number;
    leader?: string;
    enabled: boolean;
    remark?: string;
  }

  // SystemDeptQuery 无分页，返回全量扁平数据；三个条件都是可选指针。
  export interface Query {
    name?: string;
    enabled?: boolean;
    parentId?: number;
  }

  export interface ListResult {
    items: Row[];
  }

  // GET /api/system/dept-tree 返回 BuildDeptTree 组装的嵌套节点（裸数组）。
  export interface TreeNode extends Row {
    children: TreeNode[];
  }
}

const baseURL = '/api/system/depts';
const treeURL = '/api/system/dept-tree';

export function getSystemDeptList(params: SystemDeptApi.Query) {
  return requestClient.get<SystemDeptApi.ListResult>(baseURL, { params });
}
export function getSystemDeptTree() {
  return requestClient.get<SystemDeptApi.TreeNode[]>(treeURL);
}
export function getSystemDept(id: SystemDeptApi.ID) {
  return requestClient.get<SystemDeptApi.Row>(
    `${baseURL}/${encodeURIComponent(String(id))}`,
  );
}
export function createSystemDept(data: SystemDeptApi.Payload) {
  return requestClient.post<SystemDeptApi.Row>(baseURL, data);
}
export function updateSystemDept(
  id: SystemDeptApi.ID,
  data: SystemDeptApi.Payload,
) {
  return requestClient.put<SystemDeptApi.Row>(
    `${baseURL}/${encodeURIComponent(String(id))}`,
    data,
  );
}
export function deleteSystemDept(id: SystemDeptApi.ID) {
  return requestClient.delete(`${baseURL}/${encodeURIComponent(String(id))}`);
}
