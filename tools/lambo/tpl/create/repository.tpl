// 由 Lambo 生成，可按业务修改；再次生成遇到差异会停止。
package repository

import (
 "context"
 "errors"
 {{if .UsesSubstringSearch}}"strings"{{end}}

 "{{ .Module }}/internal/{{.Domain}}/model"{{if and .DataScope (eq .Domain "business")}}
 sysrepo "{{ .Module }}/internal/system/repository"{{end}}
 "{{.Module}}/pkg/excel"
 "{{.Module}}/pkg/pagination"
 "gorm.io/gorm"
 "gorm.io/gorm/clause"
)

type {{ .StructName }}Repository interface {
 List{{.StructName}}(ctx context.Context, query model.{{.StructName}}Query) (*model.{{.StructName}}Page, error)
 Export{{.StructName}}(ctx context.Context, query model.{{.StructName}}Query, ids []{{.IDGoType}}) ([]model.{{.StructName}}, error)
 Import{{.StructName}}(ctx context.Context, items []model.{{.StructName}}) error
 BatchDelete{{.StructName}}(ctx context.Context, ids []{{.IDGoType}}) error
 Get{{.StructName}}(ctx context.Context, id {{.IDGoType}}) (*model.{{.StructName}}, error)
 Create{{.StructName}}(ctx context.Context, item *model.{{.StructName}}) error
 Update{{.StructName}}(ctx context.Context, id {{.IDGoType}}, payload model.{{.StructName}}Payload) (*model.{{.StructName}}, error)
 Delete{{.StructName}}(ctx context.Context, id {{.IDGoType}}) error
}

type {{ .LowerName }}Repository struct { *Repository }

func New{{ .StructName }}Repository(repository *Repository) {{ .StructName }}Repository {
 return &{{ .LowerName }}Repository{Repository: repository}
}

// 列表与导出共享相同筛选条件，按各自的动作授权单独应用范围。
func (r *{{.LowerName}}Repository) filter{{.StructName}}(ctx context.Context, query model.{{.StructName}}Query, permission string) (*gorm.DB,error) {
 db := r.db.WithContext(ctx).Model(&model.{{.StructName}}{})
{{if .DataScope}} db, err := {{if eq .Domain "business"}}sysrepo.{{end}}ApplyCRUDScope(ctx, db, permission)
 if err != nil { return nil, err }
{{end}}{{range .SearchFields}}{{if eq .Operator "between"}} if query.{{.GoName}}Start != nil {
  db = db.Where(clause.Gte{Column:{{json .ColumnName}},Value:*query.{{.GoName}}Start})
 }
 if query.{{.GoName}}End != nil {
  db = db.Where(clause.Lte{Column:{{json .ColumnName}},Value:*query.{{.GoName}}End})
 }
{{else}} if query.{{.GoName}} != nil {
 {{if eq .Operator "like"}}
  // 固定转义符使用户输入中的通配符按字面匹配，条件值始终参数化。
  value := strings.NewReplacer("!", "!!", "%", "!%", "_", "!_").Replace(*query.{{.GoName}})
  db = db.Where(clause.Expr{SQL: "? LIKE ? ESCAPE '!'", Vars: []interface{}{clause.Column{Name: {{json .ColumnName}}}, "%" + value + "%"}})
 {{else}}db = db.Where(clause.{{if eq .Operator "gt"}}Gt{{else if eq .Operator "gte"}}Gte{{else if eq .Operator "lt"}}Lt{{else if eq .Operator "lte"}}Lte{{else if eq .Operator "ne"}}Neq{{else}}Eq{{end}}{Column: {{json .ColumnName}}, Value: *query.{{.GoName}}}){{end}}
 }
{{end}}{{end}} return db.Order(clause.OrderByColumn{Column:clause.Column{Name:"id"},Desc:true}),nil
}

func (r *{{.LowerName}}Repository) List{{.StructName}}(ctx context.Context, query model.{{.StructName}}Query) (*model.{{.StructName}}Page, error) {
 db,err:=r.filter{{.StructName}}(ctx,query,{{json (printf "%s:query" .Permission)}})
 if err!=nil{return nil,err}
 result := &model.{{.StructName}}Page{Items: make([]model.{{.StructName}}, 0)}
 if err := db.Count(&result.Total).Error; err != nil { return nil, err }
 err = db.Scopes(pagination.Scope(query.Page,query.PageSize)).Find(&result.Items).Error
 return result, err
}

func (r *{{.LowerName}}Repository) Export{{.StructName}}(ctx context.Context, query model.{{.StructName}}Query, ids []{{.IDGoType}}) ([]model.{{.StructName}},error) {
 db,err:=r.filter{{.StructName}}(ctx,query,{{json (printf "%s:export" .Permission)}})
 if err!=nil{return nil,err}
 // 多查一行以识别超限，敏感字段不读取。
 if ids!=nil {db=db.Where("id IN ?",ids)}
 var items []model.{{.StructName}}
 err=db.Select([]string{"id",{{range .Fields}}{{if not .Sensitive}}{{json .ColumnName}},{{end}}{{end}}}).Limit(excel.MaxExportRows+1).Find(&items).Error
 if err==nil && ids!=nil && len(items)!=len(ids){return nil,model.Err{{.StructName}}NotFound}
 return items,err
}

func (r *{{.LowerName}}Repository) Import{{.StructName}}(ctx context.Context, items []model.{{.StructName}}) error {
 if len(items)==0 || len(items)>excel.MaxImportRows {return model.Err{{.StructName}}Invalid}
 return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
{{if .DataScope}}  owner,dept,err:={{if eq .Domain "business"}}sysrepo.{{end}}CRUDOwnership(ctx,tx,{{json (printf "%s:import" .Permission)}})
  if err!=nil{return err}
  for i:=range items {items[i].CreatedBy,items[i].DeptID=owner,dept}
{{end}}  // 按字段数约束每批绑定参数，任一批失败回滚全部新增。
  batchSize:=max(1,min(100,900/({{len .Fields}}+5)))
  if err:=tx.CreateInBatches(&items,batchSize).Error;err!=nil{return err}
  for i:=range items {
   if err:=model.Validate{{.StructName}}ID(items[i].ID);err!=nil{return err}
  }
  return nil
 })
}

func (r *{{.LowerName}}Repository) Get{{.StructName}}(ctx context.Context, id {{.IDGoType}}) (*model.{{.StructName}}, error) {
 var item model.{{.StructName}}
{{if .DataScope}} db, err := {{if eq .Domain "business"}}sysrepo.{{end}}ApplyCRUDScope(ctx, r.db.WithContext(ctx), {{json (printf "%s:query" .Permission)}})
 if err != nil { return nil, err }
 err = db{{else}} err := r.db.WithContext(ctx){{end}}.Where(clause.Eq{Column: "id", Value: id}).First(&item).Error
 return &item, {{.LowerName}}RepositoryError(err)
}

func (r *{{.LowerName}}Repository) Create{{.StructName}}(ctx context.Context, item *model.{{.StructName}}) error {
 return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
{{if .DataScope}}  owner, dept, err := {{if eq .Domain "business"}}sysrepo.{{end}}CRUDOwnership(ctx, tx, {{json (printf "%s:create" .Permission)}})
  if err != nil { return err }
  item.CreatedBy, item.DeptID = owner, dept
{{end}}  if err := tx.Create(item).Error; err != nil { return err }
  // 数字 ID 超出前端安全范围时回滚，避免保存后产生无法精确读取的记录。
  return model.Validate{{.StructName}}ID(item.ID)
 })
}

func (r *{{.LowerName}}Repository) Update{{.StructName}}(ctx context.Context, id {{.IDGoType}}, payload model.{{.StructName}}Payload) (*model.{{.StructName}}, error) {
 var item model.{{.StructName}}
 err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
{{if .DataScope}}  scoped, err := {{if eq .Domain "business"}}sysrepo.{{end}}ApplyCRUDScope(ctx, tx.Model(&model.{{.StructName}}{}), {{json (printf "%s:update" .Permission)}})
  if err != nil { return err }
  // 三次查询各自从同一个范围条件派生，避免写操作复用锁查询的语句状态。
  tx = scoped.Session(&gorm.Session{})
{{end}}  if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where(clause.Eq{Column: "id", Value: id}).First(&item).Error; err != nil { return err }
  // 使用字段白名单和 map 保留零值，缺省的可选字段写入 NULL；不修改只读字段。
  values := map[string]interface{}{
{{range .EditableFields}}   {{json .ColumnName}}: payload.{{.GoName}},
{{end}}  }
  if err := tx.Model(&item).Updates(values).Error; err != nil { return err }
  return tx.Where(clause.Eq{Column: "id", Value: id}).First(&item).Error
 })
 return &item, {{.LowerName}}RepositoryError(err)
}

func (r *{{.LowerName}}Repository) Delete{{.StructName}}(ctx context.Context, id {{.IDGoType}}) error {
 return r.BatchDelete{{.StructName}}(ctx,[]{{.IDGoType}}{id})
}

func (r *{{.LowerName}}Repository) BatchDelete{{.StructName}}(ctx context.Context, ids []{{.IDGoType}}) error {
 if len(ids)==0{return model.Err{{.StructName}}Invalid}
 return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
{{if .DataScope}}  tx, err := {{if eq .Domain "business"}}sysrepo.{{end}}ApplyCRUDScope(ctx, tx, {{json (printf "%s:delete" .Permission)}})
  if err != nil { return err }
{{end}}  result:=tx.Where("id IN ?",ids).Delete(&model.{{.StructName}}{})
  if result.Error!=nil{return result.Error}
  // 不区分记录缺失与范围外数据，命中不完整即回滚本次删除。
  if result.RowsAffected!=int64(len(ids)){return model.Err{{.StructName}}NotFound}
  return nil
 })
}

func {{.LowerName}}RepositoryError(err error) error {
 if errors.Is(err, gorm.ErrRecordNotFound) { return model.Err{{.StructName}}NotFound }
 return err
}
