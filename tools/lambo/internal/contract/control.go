package contract

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

// ValidateControl 在草图和生成阶段检查同一套控件、存储格式与查询规则。
func ValidateControl(name, kind, widget, query string, search bool, maxLength int, initial any, options []SchemaOption) error {
	text, numeric := kind == "string", kind == "number"
	date := widget == "date" || widget == "datetime"
	hasOptions := len(options) > 0
	valid := false
	switch widget {
	case "":
		valid = true
	case "input", "textarea", "editor", "image", "file", "date", "datetime":
		valid = text && !hasOptions
	case "number":
		valid = numeric && !hasOptions
	case "radio", "select":
		valid = hasOptions || kind == "boolean"
	case "checkbox":
		valid = text && hasOptions
	case "tree":
		valid = (text || numeric) && hasOptions
	}
	if !valid {
		return fmt.Errorf("字段 %s 的控件 %q 与类型或选项不匹配", name, widget)
	}
	if !search && query != "" {
		return fmt.Errorf("字段 %s 需开启查询才能配置查询方式", name)
	}
	switch query {
	case "", "eq", "ne":
	case "like":
		valid = text && !hasOptions && !date && widget != "image" && widget != "file"
	case "gt", "gte", "lt", "lte":
		valid = numeric || date
	case "between":
		valid = date
	default:
		valid = false
	}
	if !valid {
		return fmt.Errorf("字段 %s 不支持查询方式 %q", name, query)
	}
	if date {
		layout := time.DateOnly
		if widget == "datetime" {
			layout = time.DateTime
		}
		if maxLength > 0 && maxLength < len(layout) {
			return fmt.Errorf("字段 %s 的最大长度不足以存储日期", name)
		}
		if initial != nil {
			value, err := time.Parse(layout, fmt.Sprint(initial))
			if err != nil || value.Format(layout) != initial {
				return fmt.Errorf("字段 %s 的日期默认值无效", name)
			}
		}
	}
	if (widget == "file" || widget == "image") && initial != nil {
		id, err := strconv.ParseUint(fmt.Sprint(initial), 10, 64)
		if err != nil || id == 0 || id > 9007199254740991 || strconv.FormatUint(id, 10) != initial {
			return fmt.Errorf("字段 %s 的附件默认值应为有效文件编号", name)
		}
	}
	active := make(map[string]bool)
	parents := make(map[string]string)
	for _, o := range options {
		key := canonicalValue(o.Value)
		if widget == "checkbox" || widget == "tree" {
			if v, ok := o.Value.(string); ok && (v == "" || strings.TrimSpace(v) != v || widget == "checkbox" && strings.Contains(v, ",")) {
				return fmt.Errorf("字段 %s 的选项值不能为空、首尾含空格或含复选分隔符", name)
			}
		}
		active[key] = !o.Disabled
		if o.Parent != nil {
			if widget != "tree" || !acceptsValue(kind, o.Parent) {
				return fmt.Errorf("字段 %s 的上级只适用于同类型树节点", name)
			}
			parents[key] = canonicalValue(o.Parent)
		}
	}
	if initial != nil && hasOptions {
		if widget == "checkbox" {
			for _, part := range strings.Split(fmt.Sprint(initial), ",") {
				key := canonicalValue(part)
				if !active[key] {
					return fmt.Errorf("字段 %s 的复选默认值重复或不可用", name)
				}
				delete(active, key)
			}
		} else if !active[canonicalValue(initial)] {
			return fmt.Errorf("字段 %s 的默认选项不存在或已停用", name)
		}
	}
	// 路径内再次遇到节点才是环，兄弟节点可以共用已检查的祖先。
	complete := map[string]bool{}
	for key := range parents {
		path := map[string]bool{}
		for current := key; current != "" && !complete[current]; current = parents[current] {
			if _, ok := active[current]; !ok {
				return fmt.Errorf("字段 %s 的树节点缺少上级", name)
			}
			if path[current] {
				return fmt.Errorf("字段 %s 的树形选项存在循环", name)
			}
			path[current] = true
		}
		for node := range path {
			complete[node] = true
		}
	}
	return nil
}
