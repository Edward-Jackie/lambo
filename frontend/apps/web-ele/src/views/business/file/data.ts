import type { VbenFormSchema } from '#/adapter/form';
import type { VxeTableGridOptions } from '#/adapter/vxe-table';
import type { FileApi } from '#/api/business/file';

export const title = '文件管理';
export const permissions = {
  upload: 'system:file:upload',
  download: 'system:file:download',
  delete: 'system:file:delete',
  query: 'system:file:query',
};

export const fields = [
  { name: 'name', label: '文件名' },
  { name: 'extension', label: '类型' },
  { name: 'size', label: '大小' },
  { name: 'contentType', label: 'Content-Type' },
  { name: 'uploaderName', label: '上传者' },
  { name: 'createdAt', label: '上传时间' },
] as const;

export function fieldText(name: string, value: unknown): string {
  if (value === null || value === undefined || value === '') return '—';
  if (name === 'size' && typeof value === 'number') {
    if (value < 1024) return `${value} B`;
    if (value < 1024 * 1024) return `${(value / 1024).toFixed(1)} KB`;
    return `${(value / (1024 * 1024)).toFixed(1)} MB`;
  }
  return String(value);
}

export function getSearchSchema(): VbenFormSchema[] {
  return [
    {
      fieldName: 'name',
      label: '文件名',
      component: 'Input',
      componentProps: { clearable: true },
    },
    {
      fieldName: 'extension',
      label: '类型',
      component: 'Input',
      componentProps: { clearable: true, placeholder: '如 .png' },
    },
  ];
}

export const columns: VxeTableGridOptions<FileApi.Row>['columns'] = [
  { field: 'name', title: '文件名', minWidth: 200 },
  { field: 'extension', title: '类型', minWidth: 90 },
  {
    field: 'size',
    title: '大小',
    minWidth: 110,
    formatter: ({ cellValue }) => fieldText('size', cellValue),
  },
  { field: 'contentType', title: 'Content-Type', minWidth: 180 },
  { field: 'uploaderName', title: '上传者', minWidth: 120 },
  { field: 'createdAt', title: '上传时间', minWidth: 170 },
  { title: '操作', width: 180, fixed: 'right', slots: { default: 'actions' } },
];
