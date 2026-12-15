// 由 Lambo 生成，可按业务修改；再次生成遇到差异会停止。
package service

import (
 "context"
 "fmt"
 "{{.Module}}/pkg/excel"
 {{if eq .IDType "string"}}"github.com/google/uuid"{{end}}
 "{{ .Module }}/internal/{{.Domain}}/model"
 "{{ .Module }}/internal/{{.Domain}}/repository"
)

type {{ .StructName }}Service interface {
 List{{.StructName}}(ctx context.Context, query model.{{.StructName}}Query) (*model.{{.StructName}}Page, error)
 Export{{.StructName}}(ctx context.Context, query model.{{.StructName}}Query, ids []{{.IDGoType}}) ([]byte, int, error)
 {{.StructName}}ImportTemplate() ([]byte, error)
 Import{{.StructName}}(ctx context.Context, data []byte) (int,error)
 BatchDelete{{.StructName}}(ctx context.Context, ids []{{.IDGoType}}) error
 Get{{.StructName}}(ctx context.Context, id {{.IDGoType}}) (*model.{{.StructName}}, error)
 Create{{.StructName}}(ctx context.Context, payload model.{{.StructName}}Payload) (*model.{{.StructName}}, error)
 Update{{.StructName}}(ctx context.Context, id {{.IDGoType}}, payload model.{{.StructName}}Payload) (*model.{{.StructName}}, error)
 Delete{{.StructName}}(ctx context.Context, id {{.IDGoType}}) error
}

type {{ .LowerName }}Service struct {
 *Service
 {{ .LowerName }}Repository repository.{{ .StructName }}Repository
}

func New{{ .StructName }}Service(service *Service, repo repository.{{ .StructName }}Repository) {{ .StructName }}Service {
 return &{{ .LowerName }}Service{Service: service, {{ .LowerName }}Repository: repo}
}

func (s *{{.LowerName}}Service) List{{.StructName}}(ctx context.Context, query model.{{.StructName}}Query) (*model.{{.StructName}}Page, error) {
 if err := query.Validate(); err != nil { return nil, err }
 return s.{{.LowerName}}Repository.List{{.StructName}}(ctx, query)
}

func (s *{{ .LowerName }}Service) Get{{ .StructName }}(ctx context.Context, id {{.IDGoType}}) (*model.{{ .StructName }}, error) {
 if err := model.Validate{{.StructName}}ID(id); err != nil { return nil, err }
 return s.{{ .LowerName }}Repository.Get{{ .StructName }}(ctx, id)
}

func (s *{{.LowerName}}Service) Create{{.StructName}}(ctx context.Context, payload model.{{.StructName}}Payload) (*model.{{.StructName}}, error) {
 item,err:=prepare{{.StructName}}(payload)
 if err!=nil{return nil,err}
 if err := s.{{.LowerName}}Repository.Create{{.StructName}}(ctx, item); err != nil { return nil, err }
 return item, nil
}

// 手动新增与整表导入采用同一套默认值、只读字段和校验规则。
func prepare{{.StructName}}(payload model.{{.StructName}}Payload) (*model.{{.StructName}},error){
 payload.ApplyDefaults()
 if err := payload.Validate(); err != nil { return nil, err }
 item := &model.{{.StructName}}{
 {{if eq .IDType "string"}}ID: uuid.NewString(),{{end}}
{{range .EditableFields}} {{.GoName}}: {{if .Required}}*{{end}}payload.{{.GoName}},
{{end}} }
{{range .Fields}}{{if and .ReadOnly .HasDefault}} {
  value := {{if eq .Type "number"}}float64({{json .Default}}){{else}}{{json .Default}}{{end}}
  item.{{.GoName}} = {{if not .Required}}&{{end}}value
 }
{{end}}{{end}} return item, nil
}

func (s *{{.LowerName}}Service) Update{{.StructName}}(ctx context.Context, id {{.IDGoType}}, payload model.{{.StructName}}Payload) (*model.{{.StructName}}, error) {
 if err := model.Validate{{.StructName}}ID(id); err != nil { return nil, err }
 if err := payload.Validate(); err != nil { return nil, err }
 return s.{{.LowerName}}Repository.Update{{.StructName}}(ctx, id, payload)
}

func (s *{{.LowerName}}Service) Delete{{.StructName}}(ctx context.Context, id {{.IDGoType}}) error {
 if err := model.Validate{{.StructName}}ID(id); err != nil { return err }
 return s.{{.LowerName}}Repository.Delete{{.StructName}}(ctx, id)
}

func (s *{{.LowerName}}Service) BatchDelete{{.StructName}}(ctx context.Context, ids []{{.IDGoType}}) error {
 if err:=validate{{.StructName}}Selection(ids);err!=nil{return err}
 return s.{{.LowerName}}Repository.BatchDelete{{.StructName}}(ctx,ids)
}

func validate{{.StructName}}Selection(ids []{{.IDGoType}})error {
 if len(ids)==0 || len(ids)>model.{{.StructName}}MaxPageSize {
  return fmt.Errorf("%w: 请选择 1 至 %d 条记录", model.Err{{.StructName}}Invalid,model.{{.StructName}}MaxPageSize)
 }
 seen:=make(map[{{.IDGoType}}]bool,len(ids))
 for _,id:=range ids {
  if err:=model.Validate{{.StructName}}ID(id);err!=nil{return err}
  if seen[id]{return fmt.Errorf("%w: 选择的记录重复",model.Err{{.StructName}}Invalid)}
  seen[id]=true
 }
 return nil
}

{{define "excel-column"}}{Name:{{json .Name}},Label:{{json .Label}},Kind:{{json .Type}},Widget:{{json .Widget}}, Required:{{.Required}},
{{if .Choices}}Options:[]excel.Option{
{{range .Choices}} {Label:{{json .Label}}, Value:{{if eq $.Type "number"}}float64({{json .Value}}){{else}}{{json .Value}}{{end}}, Disabled:{{.Disabled}}},
{{end}}},{{end}}},{{end}}
var {{.LowerName}}ImportColumns=[]excel.Column{
{{range .EditableFields}} {{template "excel-column" .}}
{{end}}}

func (s *{{.LowerName}}Service) {{.StructName}}ImportTemplate() ([]byte,error){
 return excel.Template({{.LowerName}}ImportColumns)
}

func (s *{{.LowerName}}Service) Import{{.StructName}}(ctx context.Context, data []byte) (int,error) {
 items,err:=excel.Import(ctx,data,{{.LowerName}}ImportColumns,prepare{{.StructName}})
 if err!=nil{return 0,err}
 if err=s.{{.LowerName}}Repository.Import{{.StructName}}(ctx,items);err!=nil{return 0,err}
 return len(items),nil
}

func (s *{{.LowerName}}Service) Export{{.StructName}}(ctx context.Context, query model.{{.StructName}}Query, ids []{{.IDGoType}}) ([]byte,int,error) {
 query.Page,query.PageSize=1,model.{{.StructName}}DefaultPageSize
 if err:=query.Validate();err!=nil{return nil,0,err}
 if ids!=nil {
  if err:=validate{{.StructName}}Selection(ids);err!=nil{return nil,0,err}
 }
 items,err:=s.{{.LowerName}}Repository.Export{{.StructName}}(ctx,query,ids)
 if err!=nil{return nil,0,err}
 columns:=[]excel.Column{
  {Name:"id",Label:"ID"},
{{range .Fields}}{{if not .Sensitive}}  {{template "excel-column" .}}
{{end}}{{end}} }
 data,err:=excel.Export(ctx,columns,items,func(item *model.{{.StructName}})[]any{
  return []any{item.ID,{{range .Fields}}{{if not .Sensitive}}item.{{.GoName}},{{end}}{{end}}}
 })
 return data,len(items),err
}
