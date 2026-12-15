import { requestClient } from '#/api/request';

export namespace DataScopeApi {
  // 数据范围配置沿用角色 ID。
  export type ID = number;

  // 五档值来自 Go 侧 AllDataScopes/DataScopeOptions 单一真源，由
  // GET /api/system/datascope-options 下发；前端不硬编码标签，故用 string 承载。
  export interface Option {
    value: string;
    label: string;
    description: string;
    rank: number;
  }

  // 与 model.DataScopeConfig 对齐；列表返回所有角色各一条（裸数组）。
  export interface Row {
    roleId: ID;
    roleCode: string;
    roleName: string;
    dataScope: string;
    deptIds: number[];
    unconfigured: boolean;
  }

  // decodeDataScopePayload 白名单：POST 额外需要 roleId；
  // deptIds 必须是数组（哪怕为空），不能省略，否则后端判定为非法请求体。
  export interface Payload {
    dataScope: string;
    deptIds: number[];
  }
  export interface CreatePayload extends Payload {
    roleId: ID;
  }

  // GET /api/system/datascope-current 的聚合快照，用于诊断当前账号范围。
  export interface Current {
    actorId: number;
    dataScope: string;
    dataScopeName: string;
    deptId: number;
    customDeptIds: number[];
  }
}

const baseURL = '/api/system/datascopes';
const optionsURL = '/api/system/datascope-options';
const currentURL = '/api/system/datascope-current';

export function getDataScopeConfigs() {
  return requestClient.get<DataScopeApi.Row[]>(baseURL);
}
export function getDataScopeConfig(roleId: DataScopeApi.ID) {
  return requestClient.get<DataScopeApi.Row>(
    `${baseURL}/${encodeURIComponent(String(roleId))}`,
  );
}
export function createDataScopeConfig(data: DataScopeApi.CreatePayload) {
  return requestClient.post<DataScopeApi.Row>(baseURL, data);
}
export function updateDataScopeConfig(
  roleId: DataScopeApi.ID,
  data: DataScopeApi.Payload,
) {
  return requestClient.put<DataScopeApi.Row>(
    `${baseURL}/${encodeURIComponent(String(roleId))}`,
    data,
  );
}
// DELETE 语义是「重置为默认拒绝（仅本人）」，不是删除角色。
export function resetDataScopeConfig(roleId: DataScopeApi.ID) {
  return requestClient.delete(
    `${baseURL}/${encodeURIComponent(String(roleId))}`,
  );
}
// 枚举选项走后端单一真源，禁止前端另维护一份档位定义。
export function getDataScopeOptions() {
  return requestClient.get<DataScopeApi.Option[]>(optionsURL);
}
export function getCurrentDataScope() {
  return requestClient.get<DataScopeApi.Current>(currentURL);
}
