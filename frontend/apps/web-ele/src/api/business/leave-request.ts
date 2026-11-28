// 手写业务 API：状态、动作与版本号均由后端返回，前端只传可编辑字段与动作参数。
import { requestClient } from '#/api/request';

export namespace LeaveRequestApi {
  export type ID = number;
  export type Status =
    | 'draft'
    | 'submitted'
    | 'approved'
    | 'rejected'
    | 'withdrawn';
  export type ActionName = 'submit' | 'withdraw' | 'approve' | 'reject';

  export interface Row {
    id: ID;
    title: string;
    days: number;
    reason?: string;
    status: Status;
    applicantId: ID;
    deptId: ID;
    approverId?: ID;
    approverComment?: string;
    submittedAt?: string;
    approvedAt?: string;
    version: number;
    createdAt: string;
    updatedAt: string;
  }

  // 普通编辑提交体只包含三个可编辑字段；状态等只读字段必须走动作接口。
  export interface Payload {
    title: string;
    days: number;
    reason?: string;
  }

  export interface Query {
    page: number;
    pageSize: number;
    title?: string;
    status?: Status;
    mine?: boolean;
  }

  export interface Stats {
    pending: number;
    mine: number;
    draft: number;
  }

  export interface PageResult {
    items: Row[];
    total: number;
    // 统计随列表一起返回，流转后刷新列表即可同步刷新统计与按钮。
    stats: Stats;
  }

  export interface ActionPayload {
    version: number;
    comment?: string;
  }
}

const baseURL = '/api/leave-requests';

export function getLeaveRequestList(params: LeaveRequestApi.Query) {
  return requestClient.get<LeaveRequestApi.PageResult>(baseURL, { params });
}

export function getLeaveRequest(id: LeaveRequestApi.ID) {
  return requestClient.get<LeaveRequestApi.Row>(
    `${baseURL}/${encodeURIComponent(String(id))}`,
  );
}

export function createLeaveRequest(data: LeaveRequestApi.Payload) {
  return requestClient.post<LeaveRequestApi.Row>(baseURL, data);
}

export function updateLeaveRequest(
  id: LeaveRequestApi.ID,
  data: LeaveRequestApi.Payload,
) {
  return requestClient.put<LeaveRequestApi.Row>(
    `${baseURL}/${encodeURIComponent(String(id))}`,
    data,
  );
}

export function runLeaveRequestAction(
  id: LeaveRequestApi.ID,
  action: LeaveRequestApi.ActionName,
  data: LeaveRequestApi.ActionPayload,
) {
  return requestClient.post<LeaveRequestApi.Row>(
    `${baseURL}/${encodeURIComponent(String(id))}/${action}`,
    data,
  );
}
