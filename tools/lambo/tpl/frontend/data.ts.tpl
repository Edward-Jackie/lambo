{{- $attachments := false -}}
{{- $choices := false -}}
{{- $tree := false -}}
{{- range .Fields -}}
  {{- if or (eq .Widget "file") (eq .Widget "image") }}{{ $attachments = true }}{{ end -}}
  {{- if and (not .ReadOnly) .Choices }}{{ $choices = true }}{{ end -}}
  {{- if and (eq .Widget "tree") (or .Search (not .ReadOnly)) }}{{ $tree = true }}{{ end -}}
{{- end -}}
import type { FieldOption } from '#/adapter/component/business-fields';
import type { VbenFormSchema } from '#/adapter/form';
import type { VxeTableGridOptions } from '#/adapter/vxe-table';
import type { {{.StructName}}Api } from '#/api/business/{{.Name}}';

{{if $attachments}}import { h } from 'vue';

{{end}}import { {{if $attachments}}BusinessAttachment, {{end}}displayField{{if $tree}}, treeProps{{end}}{{if $choices}}, validChoice{{end}} } from '#/adapter/component/business-fields';
import { z } from '#/adapter/form';

export const title = {{json .Title}};
export const permissions = {
  create: {{json (printf "%s:create" .Permission)}},
  update: {{json (printf "%s:update" .Permission)}},
  delete: {{json (printf "%s:delete" .Permission)}},
  query: {{json (printf "%s:query" .Permission)}},
  import: {{json (printf "%s:import" .Permission)}},
  export: {{json (printf "%s:export" .Permission)}},
};

export const fields: { name: keyof {{.StructName}}Api.Row; label: string; widget: string }[] = [
{{range .Fields}}  { name: {{json .Name}}, label: {{json .Label}}, widget: {{json .Widget}} },
{{end}}];

const options: Record<string, FieldOption[]> = {
{{range .Fields}}{{if .Choices}}  {{.Name}}: {{json .Choices}},
{{end}}{{end}}};

export function fieldText(name: string, value: unknown) {
  const widget = fields.find((field) => field.name === name)?.widget ?? '';
  return displayField(widget, Object.hasOwn(options, name) ? options[name] : undefined, value);
}

export function getFormSchema(): VbenFormSchema<{{.StructName}}Api.Payload>[] {
  return [
{{range .EditableFields}}    {
      fieldName: {{json .Name}},
      label: {{json .Label}},
      component: {{json .Component}},
      defaultValue: {{.DefaultJSON}},
      componentProps: {
{{if eq .Widget "tree"}}        ...treeProps(options.{{.Name}}),
        clearable: true,
{{else if .Choices}}        options: options.{{.Name}},
{{else if eq .Widget "textarea"}}        type: 'textarea',
        autosize: { minRows: 3, maxRows: 8 },
{{else if .DateLayout}}        type: {{json .Widget}},
        valueFormat: '{{if eq .Widget "date"}}YYYY-MM-DD{{else}}YYYY-MM-DD HH:mm:ss{{end}}',
{{else if eq .Widget "image"}}        image: true,
{{end}}{{if and .MaxLength (eq .Component "Input")}}        maxlength: {{.MaxLength}},
        showWordLimit: true,
{{end}}        class: 'w-full',
      },
      rules: {{if not .Required}}z.preprocess((value) => value === null || value === '' ? undefined : value, {{end}}z.{{if eq .Type "string"}}string(){{if .Required}}.trim().min(1, {{json (printf "请输入%s" .Label)}}){{end}}{{if .MaxLength}}.max({{.MaxLength}}){{end}}{{else if eq .Type "number"}}number().finite(){{else}}boolean(){{end}}{{if .Choices}}.refine((value) => validChoice({{json .Widget}}, options.{{.Name}}, value), {{json (printf "请选择有效的%s" .Label)}}){{end}}{{if not .Required}}.optional()){{end}},
    },
{{end}}  ];
}

export function getSearchSchema(): VbenFormSchema[] {
  return [
{{range .SearchFields}}    {
      fieldName: {{json .Name}},
      label: {{json .Label}}{{if eq .Operator "ne"}} + '（不等于）'{{else if eq .Operator "gt"}} + '（大于）'{{else if eq .Operator "gte"}} + '（大于等于）'{{else if eq .Operator "lt"}} + '（小于）'{{else if eq .Operator "lte"}} + '（小于等于）'{{end}},
      component: {{if or (eq .Widget "file") (eq .Widget "image") (eq .Widget "editor")}}'Input'{{else if eq .Widget "radio"}}'Select'{{else}}{{json .Component}}{{end}},
      componentProps: {
        clearable: true,
{{if .DateLayout}}        type: '{{.Widget}}{{if eq .Operator "between"}}range{{end}}',
        valueFormat: '{{if eq .Widget "date"}}YYYY-MM-DD{{else}}YYYY-MM-DD HH:mm:ss{{end}}',
{{if eq .Operator "between"}}{{if eq .Widget "datetime"}}        defaultTime: [new Date(2000, 0, 1, 0, 0, 0), new Date(2000, 0, 1, 23, 59, 59)],
{{end}}        startPlaceholder: '开始日期',
        endPlaceholder: '结束日期',
        rangeSeparator: '至',
{{end}}{{else if eq .Widget "tree"}}        ...treeProps(options.{{.Name}}?.map((option) => ({ ...option, disabled: false }))),
{{else if .Choices}}        options: options.{{.Name}}?.map((option) => ({ ...option, disabled: false })),
{{else if or (eq .Widget "image") (eq .Widget "file")}}        placeholder: '请输入附件编号',
{{end}}      },
    },
{{end}}  ];
}

export const columns: VxeTableGridOptions<{{.StructName}}Api.Row>['columns'] = [
  { type: 'checkbox', width: 52, fixed: 'left' },
  { field: 'id', title: 'ID', minWidth: 100 },
{{range .Fields}}{{if or (eq .Widget "file") (eq .Widget "image")}}  {
    field: {{json .Name}}, title: {{json .Label}}, minWidth: 140,
    slots: {
      default: ({ row }) => h(BusinessAttachment, {
        compact: true, readonly: true, image: {{eq .Widget "image"}}, modelValue: row.{{.Name}},
      }),
    },
  },
{{else}}  { field: {{json .Name}}, title: {{json .Label}}, minWidth: 140, formatter: ({ cellValue }) => fieldText({{json .Name}}, cellValue) },
{{end}}{{end}}  { title: '操作', width: 200, fixed: 'right', slots: { default: 'actions' } },
];
