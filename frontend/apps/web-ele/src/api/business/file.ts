import { requestClient } from '#/api/request';

export namespace FileApi {
  export type ID = number;

  export interface Row {
    id: ID;
    name: string;
    storedPath: string;
    extension: string;
    contentType: string;
    size: number;
    uploaderId: number;
    uploaderName: string;
    createdAt?: string;
  }

  export interface Query {
    page: number;
    pageSize: number;
    name?: string;
    extension?: string;
    uploaderId?: number;
  }

  export interface PageResult {
    items: Row[];
    total: number;
  }
}

const baseURL = '/api/system/files';

export function getFileList(params: FileApi.Query) {
  return requestClient.get<FileApi.PageResult>(baseURL, { params });
}
export function getFile(id: FileApi.ID) {
  return requestClient.get<FileApi.Row>(`${baseURL}/${encodeURIComponent(String(id))}`);
}
export function deleteFile(id: FileApi.ID) {
  return requestClient.delete(`${baseURL}/${encodeURIComponent(String(id))}`);
}

// multipart/form-data 上传，字段名 file。
export function uploadFile(file: Blob | File) {
  return requestClient.upload<FileApi.Row>(baseURL, { file });
}

// 以附件形式下载；需要会话与 system:file:download 权限码。
export function downloadFile(id: FileApi.ID) {
  return requestClient.download<Blob>(
    `${baseURL}/${encodeURIComponent(String(id))}/download`,
  );
}

// 把 Blob 保存为本地文件，展示名由调用方提供（使用后端规范化后的名称）。
export function saveBlob(blob: Blob, filename: string) {
  const url = URL.createObjectURL(blob);
  const link = document.createElement('a');
  link.href = url;
  link.download = filename;
  document.body.append(link);
  link.click();
  link.remove();
  URL.revokeObjectURL(url);
}
