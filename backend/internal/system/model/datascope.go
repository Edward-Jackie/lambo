package model

import (
	"context"
	"errors"
	"fmt"
	"sort"
)

// DataScope 是 RuoYi 风格的数据范围具名枚举。存储值为稳定的英文标识，
// 中文名称与业务说明由 dataScopeMeta 统一提供，不随展示文案变化。
type DataScope string

const (
	DataScopeAll          DataScope = "all"            // 全部数据：不做任何范围过滤
	DataScopeCustom       DataScope = "custom"         // 自定义：按 system_role_depts 配置的部门
	DataScopeDeptAndChild DataScope = "dept_and_child" // 本部门及以下：含所有子孙部门
	DataScopeDept         DataScope = "dept"           // 本部门：仅账号归属部门
	DataScopeSelf         DataScope = "self"           // 仅本人：仅自己负责或创建的数据
)

// dataScopeMeta 是枚举的单一真源：中文说明与宽松度排序（Rank 越大越宽松）。
// 合并优先级完全由 Rank 决定：All(5) > Custom(4) > DeptAndChild(3) > Dept(2) > Self(1)。
// 注意 DeptAndChild 比 Dept 更宽松，故 Rank 更高；顺序不依赖字典序或常量声明顺序。
var dataScopeMeta = map[DataScope]struct {
	Label string // 中文名称
	Desc  string // 中文业务说明
	Rank  int    // 宽松度
}{
	DataScopeSelf:         {"仅本人", "仅能访问自己负责或创建的数据", 1},
	DataScopeDept:         {"本部门", "仅能访问账号归属部门的数据", 2},
	DataScopeDeptAndChild: {"本部门及以下", "可访问账号归属部门及其所有子孙部门的数据", 3},
	DataScopeCustom:       {"自定义", "仅能访问 system_role_depts 为角色配置的部门数据", 4},
	DataScopeAll:          {"全部数据", "可访问所有部门的数据，不做范围过滤", 5},
}

var (
	// ErrDataScopeUnknown 表示遇到未登记的枚举值；禁止静默降级为其它档位。
	ErrDataScopeUnknown  = errors.New("未知的数据范围")
	ErrDataScopeInvalid  = errors.New("数据范围参数无效")
	ErrDataScopeNotFound = errors.New("数据范围配置不存在")
)

// Valid 判断枚举值是否已登记。
func (s DataScope) Valid() bool { _, ok := dataScopeMeta[s]; return ok }

func (s DataScope) Label() string       { return dataScopeMeta[s].Label }
func (s DataScope) Description() string { return dataScopeMeta[s].Desc }

// Rank 返回宽松度；未知值返回 ErrDataScopeUnknown，便于调用方诊断而不静默取值。
func (s DataScope) Rank() (int, error) {
	meta, ok := dataScopeMeta[s]
	if !ok {
		return 0, fmt.Errorf("%w: %q", ErrDataScopeUnknown, string(s))
	}
	return meta.Rank, nil
}

// ParseDataScope 把存储值解析为具名枚举。
// 空字符串表示历史数据未配置该列，明确按「默认拒绝」映射为 Self；
// 其它未登记的值一律返回错误，绝不静默降级。
func ParseDataScope(value string) (DataScope, error) {
	if value == "" {
		return DataScopeSelf, nil
	}
	s := DataScope(value)
	if !s.Valid() {
		return "", fmt.Errorf("%w: %q", ErrDataScopeUnknown, value)
	}
	return s, nil
}

// AllDataScopes 返回按宽松度从紧到松排序的枚举清单，供前端选项复用同一真源。
func AllDataScopes() []DataScope {
	out := make([]DataScope, 0, len(dataScopeMeta))
	for s := range dataScopeMeta {
		out = append(out, s)
	}
	sort.Slice(out, func(i, j int) bool {
		return dataScopeMeta[out[i]].Rank < dataScopeMeta[out[j]].Rank
	})
	return out
}

// MergeDataScopes 按「最宽松优先」合并多个启用角色的数据范围。
//
// 规则：取 Rank 最大的枚举，即 All > Custom > DeptAndChild > Dept > Self。
// 诊断：任一未知值立即返回错误，错误信息含来源下标与具体取值，绝不静默降级为
// 更宽松或更严格档位；空集合返回 Self，遵循「默认拒绝」——没有任何启用角色时
// 不得放行任何部门数据。自定义范围的部门 ID 列表由 loadAccess 另行聚合。
func MergeDataScopes(scopes []DataScope) (DataScope, error) {
	result := DataScopeSelf
	best := dataScopeMeta[result].Rank
	for i, s := range scopes {
		meta, ok := dataScopeMeta[s]
		if !ok {
			return "", fmt.Errorf("%w: 第 %d 个角色的范围值 %q 未登记", ErrDataScopeUnknown, i, string(s))
		}
		if meta.Rank > best {
			best = meta.Rank
			result = s
		}
	}
	return result, nil
}

// ScopeContext 是注入请求 context 的数据范围快照。repository 层只信任它，
// 不接受前端传入的范围参数，保证过滤在后端执行、不依赖前端隐藏。
type ScopeContext struct {
	Alternatives  []ScopeContext `json:"-"` // 仅同一动作的多个角色范围参与并集
	ActorID       uint64         // 当前账号 ID
	Scope         DataScope      // 多角色合并后的范围
	DeptID        uint64         // 账号归属部门，0 表示未分配
	DeptAncestors string         // 归属部门的 ancestors，用于「本部门及以下」前缀匹配
	CustomDeptIDs []uint64       // 自定义范围的部门 ID 列表
}

type dataScopeKey struct{}

func WithDataScope(ctx context.Context, scope ScopeContext) context.Context {
	return context.WithValue(ctx, dataScopeKey{}, scope)
}

func DataScopeFromContext(ctx context.Context) (ScopeContext, bool) {
	scope, ok := ctx.Value(dataScopeKey{}).(ScopeContext)
	return scope, ok
}

// RoleDept 是角色自定义数据范围的部门关联表。
type RoleDept struct {
	RoleID uint64 `gorm:"primaryKey;not null"`
	DeptID uint64 `gorm:"primaryKey;not null;index"`
}

func (RoleDept) TableName() string { return "system_role_depts" }

// DataScopeConfig 是角色数据范围配置的读写投影，不是独立实体。
type DataScopeConfig struct {
	RoleID       uint64    `json:"roleId"`
	RoleCode     string    `json:"roleCode"`
	RoleName     string    `json:"roleName"`
	DataScope    DataScope `json:"dataScope"`
	DeptIDs      []uint64  `json:"deptIds"`
	Unconfigured bool      `json:"unconfigured"`
}

// 新角色和重置后的角色都使用仅本人，且不关联任何自定义部门。
func NewDataScopeConfig(role SystemRole, ids []uint64) DataScopeConfig {
	return DataScopeConfig{
		RoleID: role.ID, RoleCode: role.Code, RoleName: role.Name,
		DataScope: role.DataScope, DeptIDs: ids,
		Unconfigured: (role.DataScope == DataScopeSelf || role.DataScope == "") && len(ids) == 0,
	}
}

// DataScopeOption 是枚举选项，供前端下拉复用 Go 侧单一真源。
type DataScopeOption struct {
	Value       DataScope `json:"value"`
	Label       string    `json:"label"`
	Description string    `json:"description"`
	Rank        int       `json:"rank"`
}

func DataScopeOptions() []DataScopeOption {
	all := AllDataScopes()
	out := make([]DataScopeOption, 0, len(all))
	for _, s := range all {
		out = append(out, DataScopeOption{
			Value: s, Label: s.Label(), Description: s.Description(), Rank: dataScopeMeta[s].Rank,
		})
	}
	return out
}

// DataScopeConfigPayload 仅接收可编辑字段；指针区分缺省与合法零值。
type DataScopeConfigPayload struct {
	DataScope *DataScope `json:"dataScope"`
	DeptIDs   []uint64   `json:"deptIds"`
}

func (p *DataScopeConfigPayload) Validate() error {
	invalid := func(message string) error { return fmt.Errorf("%w: %s", ErrDataScopeInvalid, message) }
	if p == nil {
		return invalid("缺少请求体")
	}
	if p.DataScope == nil {
		return invalid("请提供数据范围")
	}
	if !p.DataScope.Valid() {
		return fmt.Errorf("%w: 未知的数据范围 %q；%w", ErrDataScopeUnknown, string(*p.DataScope), ErrDataScopeInvalid)
	}
	if len(p.DeptIDs) > 100 {
		return invalid("自定义部门最多 100 个")
	}
	seen := make(map[uint64]bool, len(p.DeptIDs))
	for _, id := range p.DeptIDs {
		if id == 0 || id > 9007199254740991 || seen[id] {
			return invalid("部门 ID 无效或重复")
		}
		seen[id] = true
	}
	if *p.DataScope != DataScopeCustom && len(p.DeptIDs) > 0 {
		return invalid("仅自定义范围可配置部门")
	}
	return nil
}

func ValidateDataScopeRoleID(id uint64) error {
	if id == 0 || id > 9007199254740991 {
		return fmt.Errorf("%w: 角色 ID 无效", ErrDataScopeInvalid)
	}
	return nil
}
