// 由 Lambo 生成，可按业务修改；再次生成遇到差异会停止。
package repository

import (
	"context"
	"errors"
	"strconv"
	"strings"

	"github.com/Edward-Jackie/lambo/backend/internal/system/model"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

const maxSystemDepts = 1000

type SystemDeptRepository interface {
	ListSystemDept(ctx context.Context, query model.SystemDeptQuery) (*model.SystemDeptList, error)
	TreeSystemDept(ctx context.Context) ([]model.SystemDeptNode, error)
	GetSystemDept(ctx context.Context, id uint64) (*model.SystemDept, error)
	CreateSystemDept(ctx context.Context, item *model.SystemDept) error
	UpdateSystemDept(ctx context.Context, id uint64, payload model.SystemDeptPayload) (*model.SystemDept, error)
	DeleteSystemDept(ctx context.Context, id uint64) error
}

type systemDeptRepository struct{ *Repository }

func NewSystemDeptRepository(repository *Repository) SystemDeptRepository {
	return &systemDeptRepository{Repository: repository}
}

func allDepts(tx *gorm.DB) ([]model.SystemDept, error) {
	items := make([]model.SystemDept, 0)
	if err := tx.Order("id").Limit(maxSystemDepts + 1).Find(&items).Error; err != nil {
		return nil, err
	}
	if len(items) > maxSystemDepts {
		return nil, iamConflict("部门超过当前支持的 1000 项上限")
	}
	return items, nil
}

// validateDeptParent 校验上级存在且不构成循环：从新父节点沿父链上溯，
// 遇到自身 id 或重复节点即判定为把部门挂到自身/后代，拒绝写入。
func validateDeptParent(all []model.SystemDept, id, parentID uint64) error {
	if parentID == 0 {
		return nil
	}
	byID := make(map[uint64]model.SystemDept, len(all))
	for _, d := range all {
		byID[d.ID] = d
	}
	seen := map[uint64]bool{}
	if id != 0 {
		seen[id] = true
	}
	for cur := parentID; cur != 0; {
		if seen[cur] {
			return iamInvalid("上级部门不能指向自身或后代")
		}
		seen[cur] = true
		parent, ok := byID[cur]
		if !ok {
			return iamInvalid("上级部门不存在")
		}
		cur = parent.ParentID
	}
	return nil
}

// checkDeptNameUnique 保证同一父部门下名称唯一（数据库另有复合唯一索引兜底）。
func checkDeptNameUnique(all []model.SystemDept, selfID, parentID uint64, name string) error {
	for _, d := range all {
		if d.ID != selfID && d.ParentID == parentID && d.Name == name {
			return iamInvalid("同级部门名称已存在")
		}
	}
	return nil
}

// ancestorsFor 按父链递归计算部门路径，不依赖数据库中已有的 ancestors 值，
// 因此改父后可一次性重算整棵树。seen 防御意外环路，正常数据已由父子校验排除。
func ancestorsFor(item model.SystemDept, byID map[uint64]model.SystemDept, seen map[uint64]bool) string {
	if item.ParentID == 0 {
		return "0"
	}
	parent, ok := byID[item.ParentID]
	if !ok || seen[item.ParentID] {
		return "0"
	}
	seen[item.ParentID] = true
	return ancestorsFor(parent, byID, seen) + "," + strconv.FormatUint(parent.ID, 10)
}

// recalcAncestors 在父关系变更后重算全部部门路径，只更新发生变化的行。
func recalcAncestors(tx *gorm.DB) error {
	all, err := allDepts(tx)
	if err != nil {
		return err
	}
	byID := make(map[uint64]model.SystemDept, len(all))
	for _, d := range all {
		byID[d.ID] = d
	}
	for _, d := range all {
		want := ancestorsFor(d, byID, map[uint64]bool{d.ID: true})
		if want != d.Ancestors {
			if err := tx.Model(&model.SystemDept{}).Where("id=?", d.ID).Update("ancestors", want).Error; err != nil {
				return err
			}
		}
	}
	return nil
}

func (r *systemDeptRepository) ListSystemDept(ctx context.Context, query model.SystemDeptQuery) (*model.SystemDeptList, error) {
	db := r.db.WithContext(ctx).Model(&model.SystemDept{})
	if query.Name != nil {
		// 固定转义符使用户输入中的通配符按字面匹配，条件值始终参数化。
		value := strings.NewReplacer("!", "!!", "%", "!%", "_", "!_").Replace(*query.Name)
		db = db.Where(clause.Expr{SQL: "? LIKE ? ESCAPE '!'", Vars: []interface{}{clause.Column{Name: "name"}, "%" + value + "%"}})
	}
	if query.Enabled != nil {
		db = db.Where(clause.Eq{Column: "enabled", Value: *query.Enabled})
	}
	if query.ParentID != nil {
		db = db.Where(clause.Eq{Column: "parent_id", Value: *query.ParentID})
	}
	items := make([]model.SystemDept, 0)
	err := db.Order(clause.OrderByColumn{Column: clause.Column{Name: "parent_id"}}).
		Order(clause.OrderByColumn{Column: clause.Column{Name: "sort"}}).
		Order(clause.OrderByColumn{Column: clause.Column{Name: "id"}}).Find(&items).Error
	return &model.SystemDeptList{Items: items}, err
}

func (r *systemDeptRepository) TreeSystemDept(ctx context.Context) ([]model.SystemDeptNode, error) {
	list, err := r.ListSystemDept(ctx, model.SystemDeptQuery{})
	if err != nil {
		return nil, err
	}
	return model.BuildDeptTree(list.Items), nil
}

func (r *systemDeptRepository) GetSystemDept(ctx context.Context, id uint64) (*model.SystemDept, error) {
	var item model.SystemDept
	err := r.db.WithContext(ctx).Where(clause.Eq{Column: "id", Value: id}).First(&item).Error
	return &item, systemDeptRepositoryError(err)
}

func (r *systemDeptRepository) CreateSystemDept(ctx context.Context, item *model.SystemDept) error {
	return r.iamWrite(ctx, func(tx *gorm.DB) error {
		all, err := allDepts(tx)
		if err != nil {
			return err
		}
		if len(all) >= maxSystemDepts {
			return iamConflict("部门最多 1000 项")
		}
		if err := validateDeptParent(all, 0, item.ParentID); err != nil {
			return err
		}
		if err := checkDeptNameUnique(all, 0, item.ParentID, item.Name); err != nil {
			return err
		}
		byID := make(map[uint64]model.SystemDept, len(all))
		for _, d := range all {
			byID[d.ID] = d
		}
		item.Ancestors = ancestorsFor(model.SystemDept{ParentID: item.ParentID}, byID, map[uint64]bool{})
		if err := tx.Create(item).Error; err != nil {
			return err
		}
		if err := model.ValidateSystemDeptID(item.ID); err != nil {
			return err
		}
		return recalcAncestors(tx)
	})
}

func (r *systemDeptRepository) UpdateSystemDept(ctx context.Context, id uint64, payload model.SystemDeptPayload) (*model.SystemDept, error) {
	var item model.SystemDept
	err := r.iamWrite(ctx, func(tx *gorm.DB) error {
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where(clause.Eq{Column: "id", Value: id}).First(&item).Error; err != nil {
			return err
		}
		all, err := allDepts(tx)
		if err != nil {
			return err
		}
		parentID := item.ParentID
		if payload.ParentID != nil {
			parentID = *payload.ParentID
		}
		if err := validateDeptParent(all, id, parentID); err != nil {
			return err
		}
		name := item.Name
		if payload.Name != nil {
			name = *payload.Name
		}
		if err := checkDeptNameUnique(all, id, parentID, name); err != nil {
			return err
		}
		// 使用字段白名单和 map 保留零值；ancestors 由 recalcAncestors 统一重算，不接受前端写入。
		values := map[string]interface{}{
			"parent_id": parentID,
			"name":      name,
			"sort":      payload.Sort,
			"leader":    payload.Leader,
			"enabled":   payload.Enabled,
			"remark":    payload.Remark,
		}
		if err := tx.Model(&item).Updates(values).Error; err != nil {
			return err
		}
		if err := recalcAncestors(tx); err != nil {
			return err
		}
		return tx.Where(clause.Eq{Column: "id", Value: id}).First(&item).Error
	})
	return &item, systemDeptRepositoryError(err)
}

func (r *systemDeptRepository) DeleteSystemDept(ctx context.Context, id uint64) error {
	return r.iamWrite(ctx, func(tx *gorm.DB) error {
		var item model.SystemDept
		if err := tx.First(&item, id).Error; err != nil {
			return systemDeptRepositoryError(err)
		}
		var children int64
		if err := tx.Model(&model.SystemDept{}).Where("parent_id=?", id).Count(&children).Error; err != nil {
			return err
		}
		if children > 0 {
			return iamConflict("部门仍有子部门，请先删除子部门")
		}
		var members int64
		if err := tx.Table("lambo_accounts").Where("dept_id=?", id).Count(&members).Error; err != nil {
			return err
		}
		if members > 0 {
			return iamConflict("部门仍有成员，请先调整成员归属")
		}
		var scopeRefs int64
		if err := tx.Model(&model.RoleDept{}).Where("dept_id=?", id).Count(&scopeRefs).Error; err != nil {
			return err
		}
		if scopeRefs > 0 {
			return iamConflict("部门仍被角色数据范围引用，请先调整配置")
		}
		return tx.Delete(&item).Error
	})
}

func systemDeptRepositoryError(err error) error {
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return model.ErrSystemDeptNotFound
	}
	return err
}
