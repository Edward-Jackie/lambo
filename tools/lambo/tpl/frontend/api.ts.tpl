// 由 Lambo 生成的起始代码，可按业务修改；再次生成遇到差异会停止。
import { requestClient } from '#/api/request';

export namespace {{.StructName}}Api {
  export type ID = {{.IDType}};

  export interface Row {
    id: ID;
{{range .Fields}}    // {{.Comment}}
    {{.Name}}{{if not .Required}}?{{end}}: {{.Type}};
{{end}}  }

  export interface Payload {
{{range .EditableFields}}    {{.Name}}{{if not .Required}}?{{end}}: {{.Type}};
{{end}}  }

  export interface Query {
    page: number;
    pageSize: number;
{{range .SearchFields}}{{if eq .Operator "between"}}    {{.Name}}Start?: string;
    {{.Name}}End?: string;
{{else}}    {{.Name}}?: {{.Type}};
{{end}}{{end}}  }

  export interface PageResult {
    items: Row[];
    total: number;
  }
}

const baseURL = {{json .API}};

export function get{{.StructName}}List(params: {{.StructName}}Api.Query) {
  return requestClient.get<{{.StructName}}Api.PageResult>(baseURL, { params });
}

export function get{{.StructName}}(id: {{.StructName}}Api.ID) {
  return requestClient.get<{{.StructName}}Api.Row>(`${baseURL}/${encodeURIComponent(String(id))}`);
}

export function create{{.StructName}}(data: {{.StructName}}Api.Payload) {
  return requestClient.post<{{.StructName}}Api.Row>(baseURL, data);
}

export function update{{.StructName}}(id: {{.StructName}}Api.ID, data: {{.StructName}}Api.Payload) {
  return requestClient.put<{{.StructName}}Api.Row>(`${baseURL}/${encodeURIComponent(String(id))}`, data);
}

export function delete{{.StructName}}(id: {{.StructName}}Api.ID) {
  return requestClient.delete(`${baseURL}/${encodeURIComponent(String(id))}`);
}

export function batchDelete{{.StructName}}(ids: {{.StructName}}Api.ID[]) {
  return requestClient.post<{ count: number }>(baseURL + '/batch-delete', { ids });
}

export function import{{.StructName}}(file: File) {
  return requestClient.upload<{ count: number }>(baseURL + '/import', { file }, { timeout: 60_000 });
}

export function download{{.StructName}}Template() {
  return requestClient.download<Blob>(baseURL + '/import-template');
}

export function export{{.StructName}}(filters: Omit<{{.StructName}}Api.Query, 'page' | 'pageSize'>, ids: {{.StructName}}Api.ID[] = []) {
  const selected = new URLSearchParams();
  for (const id of ids) selected.append('selectedId', String(id));
  const suffix = ids.length ? '?' + selected.toString() : '';
  return requestClient.download<Blob>(baseURL + '/export' + suffix, { params: filters, timeout: 60_000 });
}
