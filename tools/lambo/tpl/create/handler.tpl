// 由 Lambo 生成，可按业务修改；再次生成遇到差异会停止。
package handler

import (
 "encoding/json"
 "errors"
 "fmt"
 "net/http"
 "net/url"

 "{{.Module}}/pkg/excel"
 "{{.Module}}/pkg/helper/request"
 "github.com/gin-gonic/gin"
 "go.uber.org/zap"
 "{{.Module}}/internal/{{.Domain}}/model"
 {{if eq .Domain "business"}}sysmodel "{{.Module}}/internal/system/model"{{end}}
 "{{ .Module }}/internal/{{.Domain}}/service"
 "{{ .Module }}/pkg/helper/resp"
)

// {{.StructName}}MenuRegistration 提供 IAM 校验和后台管理所需的模块元数据。
func {{.StructName}}MenuRegistration() {{if eq .Domain "business"}}sysmodel{{else}}model{{end}}.MenuRegistration {
 return {{if eq .Domain "business"}}sysmodel{{else}}model{{end}}.MenuRegistration{
  Component: {{json .MenuPage.Component}},
  Title: {{json .Title}},
  Permissions: map[string]string{
   {{.StructName}}PermissionQuery: {{json (printf "查询%s" .Title)}},
   {{.StructName}}PermissionCreate: {{json (printf "新增%s" .Title)}},
   {{.StructName}}PermissionUpdate: {{json (printf "编辑%s" .Title)}},
   {{.StructName}}PermissionImport: {{json (printf "导入%s" .Title)}},
   {{.StructName}}PermissionExport: {{json (printf "导出%s" .Title)}},
   {{.StructName}}PermissionDelete: {{json (printf "删除%s" .Title)}},
  },
 }
}

const (
 {{.StructName}}APIPath = {{json .API}}
 {{.StructName}}PermissionQuery = {{json (printf "%s:query" .Permission)}}
 {{.StructName}}PermissionCreate = {{json (printf "%s:create" .Permission)}}
 {{.StructName}}PermissionUpdate = {{json (printf "%s:update" .Permission)}}
 {{.StructName}}PermissionImport = {{json (printf "%s:import" .Permission)}}
 {{.StructName}}PermissionExport = {{json (printf "%s:export" .Permission)}}
 {{.StructName}}PermissionDelete = {{json (printf "%s:delete" .Permission)}}
 {{.LowerName}}MaxBodyBytes = 1 << 20
)

type {{ .StructName }}Handler struct {
 *Handler
 {{ .LowerName }}Service service.{{ .StructName }}Service
}

func New{{ .StructName }}Handler(handler *Handler, svc service.{{ .StructName }}Service) *{{ .StructName }}Handler {
 return &{{ .StructName }}Handler{Handler: handler, {{ .LowerName }}Service: svc}
}

// RegisterRoutes 显式接入应用权限判断；未配置时拒绝注册，避免产生公开写接口。
func (h *{{.StructName}}Handler) RegisterRoutes(router gin.IRouter, authorize func(*gin.Context, string) bool) error {
 if router == nil || authorize == nil { return errors.New("注册业务路由需要路由器和权限判断函数") }
 require := func(permission string) gin.HandlerFunc {
  return func(ctx *gin.Context) {
   if !authorize(ctx, permission) {
    ctx.Abort()
    resp.HandleError(ctx, http.StatusForbidden, 1, "无操作权限", nil)
    return
   }
   ctx.Next()
  }
 }
 router.GET({{.StructName}}APIPath, require({{.StructName}}PermissionQuery), h.List{{.StructName}})
 router.GET({{.StructName}}APIPath+"/export", require({{.StructName}}PermissionExport), h.Export{{.StructName}})
 router.GET({{.StructName}}APIPath+"/import-template", require({{.StructName}}PermissionImport), h.{{.StructName}}ImportTemplate)
 router.POST({{.StructName}}APIPath+"/import", require({{.StructName}}PermissionImport), h.Import{{.StructName}})
 router.POST({{.StructName}}APIPath+"/batch-delete", require({{.StructName}}PermissionDelete), h.BatchDelete{{.StructName}})
 router.GET({{.StructName}}APIPath+"/:id", require({{.StructName}}PermissionQuery), h.Get{{.StructName}})
 router.POST({{.StructName}}APIPath, require({{.StructName}}PermissionCreate), h.Create{{.StructName}})
 router.PUT({{.StructName}}APIPath+"/:id", require({{.StructName}}PermissionUpdate), h.Update{{.StructName}})
 router.DELETE({{.StructName}}APIPath+"/:id", require({{.StructName}}PermissionDelete), h.Delete{{.StructName}})
 return nil
}

func (h *{{.StructName}}Handler) List{{.StructName}}(ctx *gin.Context) {
 query := model.{{.StructName}}Query{Page: 1, PageSize: model.{{.StructName}}DefaultPageSize}
 if err := ctx.ShouldBindQuery(&query); err != nil {
  h.handle{{.StructName}}Error(ctx, fmt.Errorf("%w: 查询参数格式错误", model.Err{{.StructName}}Invalid))
  return
 }
 result, err := h.{{.LowerName}}Service.List{{.StructName}}(ctx.Request.Context(), query)
 if err != nil { h.handle{{.StructName}}Error(ctx, err); return }
 resp.HandleSuccess(ctx, result)
}

func (h *{{.StructName}}Handler) Get{{.StructName}}(ctx *gin.Context) {
 id, err := h.{{.LowerName}}ID(ctx)
 if err != nil { h.handle{{.StructName}}Error(ctx, err); return }
 item, err := h.{{.LowerName}}Service.Get{{.StructName}}(ctx.Request.Context(), id)
 if err != nil { h.handle{{.StructName}}Error(ctx, err); return }
 resp.HandleSuccess(ctx, item)
}

func (h *{{.StructName}}Handler) Create{{.StructName}}(ctx *gin.Context) {
 payload, err := h.decode{{.StructName}}Payload(ctx)
 if err != nil { h.handle{{.StructName}}Error(ctx, err); return }
 item, err := h.{{.LowerName}}Service.Create{{.StructName}}(ctx.Request.Context(), payload)
 if err != nil { h.handle{{.StructName}}Error(ctx, err); return }
 h.logger.WithContext(ctx).Info("新增业务记录", zap.String("resource", {{json .Name}}), zap.Any("id", item.ID))
 resp.HandleSuccess(ctx, item)
}

func (h *{{.StructName}}Handler) Update{{.StructName}}(ctx *gin.Context) {
 id, err := h.{{.LowerName}}ID(ctx)
 if err != nil { h.handle{{.StructName}}Error(ctx, err); return }
 payload, err := h.decode{{.StructName}}Payload(ctx)
 if err != nil { h.handle{{.StructName}}Error(ctx, err); return }
 item, err := h.{{.LowerName}}Service.Update{{.StructName}}(ctx.Request.Context(), id, payload)
 if err != nil { h.handle{{.StructName}}Error(ctx, err); return }
 h.logger.WithContext(ctx).Info("编辑业务记录", zap.String("resource", {{json .Name}}), zap.Any("id", id))
 resp.HandleSuccess(ctx, item)
}

func (h *{{.StructName}}Handler) Delete{{.StructName}}(ctx *gin.Context) {
 id, err := h.{{.LowerName}}ID(ctx)
 if err != nil { h.handle{{.StructName}}Error(ctx, err); return }
 if err := h.{{.LowerName}}Service.Delete{{.StructName}}(ctx.Request.Context(), id); err != nil { h.handle{{.StructName}}Error(ctx, err); return }
 h.logger.WithContext(ctx).Info("删除业务记录", zap.String("resource", {{json .Name}}), zap.Any("id", id))
 resp.HandleSuccess(ctx, nil)
}

func (h *{{.StructName}}Handler) BatchDelete{{.StructName}}(ctx *gin.Context) {
 invalid:=fmt.Errorf("%w: 请提供唯一的 ids 数组",model.Err{{.StructName}}Invalid)
 fields,err:=request.JSONFields(ctx,{{.LowerName}}MaxBodyBytes,invalid)
 if err!=nil{h.handle{{.StructName}}Error(ctx,err);return}
 var ids []{{.IDGoType}}
 if len(fields)!=1 || json.Unmarshal(fields["ids"],&ids)!=nil {
  h.handle{{.StructName}}Error(ctx,invalid)
  return
 }
 if err=h.{{.LowerName}}Service.BatchDelete{{.StructName}}(ctx.Request.Context(),ids);err!=nil{
  h.handle{{.StructName}}Error(ctx,err);return
 }
 h.logger.WithContext(ctx).Info("批量删除业务记录",zap.String("resource",{{json .Name}}),zap.Any("ids",ids))
 resp.HandleSuccess(ctx,gin.H{"count":len(ids)})
}

func (h *{{.StructName}}Handler) {{.StructName}}ImportTemplate(ctx *gin.Context) {
 data,err:=h.{{.LowerName}}Service.{{.StructName}}ImportTemplate()
 if err!=nil{h.handle{{.StructName}}Error(ctx,err);return}
 if err=excel.Download(ctx.Writer,{{json (printf "%s导入模板" .Title)}},data);err!=nil{
  h.logger.WithContext(ctx).Error("下载导入模板失败",zap.String("resource",{{json .Name}}),zap.Error(err))
  return
 }
 h.logger.WithContext(ctx).Info("下载导入模板",zap.String("resource",{{json .Name}}))
}

func (h *{{.StructName}}Handler) Import{{.StructName}}(ctx *gin.Context) {
 data,err:=excel.Upload(ctx.Writer,ctx.Request)
 if err!=nil{h.handle{{.StructName}}Error(ctx,err);return}
 count,err:=h.{{.LowerName}}Service.Import{{.StructName}}(ctx.Request.Context(),data)
 if err!=nil{h.handle{{.StructName}}Error(ctx,err);return}
 h.logger.WithContext(ctx).Info("导入业务记录",zap.String("resource",{{json .Name}}),zap.Int("count",count))
 resp.HandleSuccess(ctx,gin.H{"count":count})
}

func (h *{{.StructName}}Handler) Export{{.StructName}}(ctx *gin.Context) {
 var query model.{{.StructName}}Query
 var selected struct {IDs []{{.IDGoType}} `form:"selectedId"`}
 // 严格拒绝错误的查询串，避免勾选参数被忽略后扩大导出范围。
 if _,err:=url.ParseQuery(ctx.Request.URL.RawQuery);err!=nil || ctx.ShouldBindQuery(&query)!=nil || ctx.ShouldBindQuery(&selected)!=nil {
  h.handle{{.StructName}}Error(ctx,fmt.Errorf("%w: 查询参数格式错误",model.Err{{.StructName}}Invalid))
  return
 }
 data,count,err:=h.{{.LowerName}}Service.Export{{.StructName}}(ctx.Request.Context(),query,selected.IDs)
 if err!=nil{h.handle{{.StructName}}Error(ctx,err);return}
 if err=excel.Download(ctx.Writer,{{json (printf "%s导出" .Title)}},data);err!=nil{
  h.logger.WithContext(ctx).Error("下载导出文件失败",zap.String("resource",{{json .Name}}),zap.Error(err))
  return
 }
 h.logger.WithContext(ctx).Info("导出业务记录",zap.String("resource",{{json .Name}}),zap.Int("count",count))
}

func (h *{{.StructName}}Handler) {{.LowerName}}ID(ctx *gin.Context) ({{.IDGoType}}, error) {
 {{if eq .IDType "string"}}id := ctx.Param("id")
 return id, model.Validate{{.StructName}}ID(id){{else}}return request.UintID(ctx.Param("id"),model.Err{{.StructName}}Invalid,model.Validate{{.StructName}}ID){{end}}
}

func (h *{{.StructName}}Handler) decode{{.StructName}}Payload(ctx *gin.Context) (model.{{.StructName}}Payload, error) {
 invalid := fmt.Errorf("%w: 请求体必须是合法的 JSON 对象，且只能包含可编辑字段", model.Err{{.StructName}}Invalid)
 fields, err := request.JSONFields(ctx, {{.LowerName}}MaxBodyBytes, invalid)
 if err != nil { return model.{{.StructName}}Payload{}, err }
 var payload model.{{.StructName}}Payload
 for name, value := range fields {
  switch name {
{{range .EditableFields}}  case {{json .Name}}:
   if err := json.Unmarshal(value, &payload.{{.GoName}}); err != nil { return model.{{$.StructName}}Payload{}, invalid }
   {{if .Required}}if payload.{{.GoName}} == nil { return model.{{$.StructName}}Payload{}, invalid }{{end}}
{{end}}  default: return model.{{.StructName}}Payload{}, invalid
  }
 }
 return payload, nil
}

func (h *{{.StructName}}Handler) handle{{.StructName}}Error(ctx *gin.Context, err error) {
 var limit *http.MaxBytesError
 switch {
 case errors.As(err, &limit): resp.HandleError(ctx, http.StatusRequestEntityTooLarge, 1, "请求体过大", nil)
{{if .DataScope}} case errors.Is(err, {{if eq .Domain "business"}}sysmodel{{else}}model{{end}}.ErrIAMForbidden): resp.HandleError(ctx, http.StatusForbidden, 1, "无权操作该数据", nil)
{{end}} case errors.Is(err, model.Err{{.StructName}}Invalid),errors.Is(err,excel.ErrInvalid): resp.HandleError(ctx, http.StatusBadRequest, 1, err.Error(), nil)
 case errors.Is(err, model.Err{{.StructName}}NotFound): resp.HandleError(ctx, http.StatusNotFound, 1, "记录不存在", nil)
 default:
  h.logger.WithContext(ctx).Error("业务接口失败", zap.String("resource", {{json .Name}}), zap.String("method", ctx.Request.Method), zap.Error(err))
  resp.HandleError(ctx, http.StatusInternalServerError, 1, "操作失败，请稍后重试", nil)
 }
}
