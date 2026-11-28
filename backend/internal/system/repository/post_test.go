package repository

import (
	"testing"

	"github.com/Edward-Jackie/lambo/backend/internal/system/model"
)

func TestCheckPostCodeUnique(t *testing.T) {
	all := []model.SystemPost{
		{ID: 1, Code: "dev"},
		{ID: 2, Code: "pm"},
	}
	if err := checkPostCodeUnique(all, 0, "dev"); err == nil {
		t.Fatal("新增重复编码应被拒绝")
	}
	if err := checkPostCodeUnique(all, 0, "pm"); err == nil {
		t.Fatal("新增重复编码应被拒绝")
	}
	if err := checkPostCodeUnique(all, 0, "qa"); err != nil {
		t.Fatalf("未占用编码应通过：%v", err)
	}
	if err := checkPostCodeUnique(all, 1, "dev"); err != nil {
		t.Fatalf("编辑自身保留原编码应通过：%v", err)
	}
	if err := checkPostCodeUnique(all, 1, "pm"); err == nil {
		t.Fatal("编辑时改成他人编码应被拒绝")
	}
	if err := checkPostCodeUnique(all, 2, "PM"); err != nil {
		t.Fatalf("编码区分大小写，PM 与 pm 不同：%v", err)
	}
}

func TestSystemPostPayloadValidate(t *testing.T) {
	code := "  dev  "
	name := "开发工程师"
	sort := 0
	enabled := true
	payload := &model.SystemPostPayload{Code: &code, Name: &name, Sort: &sort, Enabled: &enabled}
	if err := payload.Validate(); err != nil {
		t.Fatalf("合法岗位应通过：%v", err)
	}
	if *payload.Code != "dev" {
		t.Fatal("岗位编码应去除首尾空白")
	}
	empty := ""
	if err := (&model.SystemPostPayload{Code: &empty, Name: &name, Sort: &sort, Enabled: &enabled}).Validate(); err == nil {
		t.Fatal("空编码应被拒绝")
	}
	badSort := -1
	if err := (&model.SystemPostPayload{Code: &code, Name: &name, Sort: &badSort, Enabled: &enabled}).Validate(); err == nil {
		t.Fatal("负排序应被拒绝")
	}
}

func TestSystemUserPayloadDeptAndPosts(t *testing.T) {
	username := "alice"
	realName := "爱丽丝"
	enabled := true
	dept := uint64(3)
	payload := &model.SystemUserPayload{
		Username: &username, RealName: &realName, Enabled: &enabled,
		DeptID: &dept, PostIDs: []uint64{1, 2},
	}
	if err := payload.Validate(); err != nil {
		t.Fatalf("带部门与岗位的账号应通过：%v", err)
	}
	payload.PostIDs = []uint64{1, 1}
	if err := payload.Validate(); err == nil {
		t.Fatal("重复岗位 ID 应被拒绝")
	}
	big := uint64(9007199254740992)
	payload.PostIDs = nil
	payload.DeptID = &big
	if err := payload.Validate(); err == nil {
		t.Fatal("超出前端安全范围的部门 ID 应被拒绝")
	}
}
