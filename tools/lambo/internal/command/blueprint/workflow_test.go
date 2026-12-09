package blueprint

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Edward-Jackie/lambo/tools/lambo/internal/contract"
)

func bookingContract(t *testing.T) *contract.Contract {
	t.Helper()
	c, err := contract.Load(filepath.Join("..", "..", "..", "examples", "seat-booking.json"))
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func TestConditionalWorkflowLifecycle(t *testing.T) {
	root := setupProject(t)
	c := bookingContract(t)
	writeContract(t, root, c)
	// 有手写文件路径也不能推断构建或测试曾成功运行。
	for _, path := range []string{"model/seat_booking.go", "repository/seat_booking.go", "service/seat_booking.go", "service/seat_booking_test.go", "handler/seat_booking.go"} {
		writeTestFile(t, root, "backend/internal/business/"+path)
	}
	t.Cleanup(func() { generateDryRun = false; generateCheck = false })
	for _, args := range [][]string{{"draft", c.Name}, {"review", c.Name}, {"freeze", c.Name}, {"generate", c.Name, "--dry-run"}, {"generate", c.Name}, {"generate", c.Name, "--check"}} {
		generateDryRun = false
		generateCheck = false
		if out, err := run(t, args...); err != nil {
			t.Fatalf("%v 失败：%v\n%s", args, err, out)
		}
	}
	for name, parts := range map[string][]string{
		"docs/blueprints/seat-booking/schema.json":                      {"concurrencyScenarios", "last-seat", "@create", "reopens"},
		"docs/blueprints/seat-booking/draft.md":                         {"首约", "存在余量 → Confirmed", "并行执行", "提交后观察"},
		"docs/blueprints/seat-booking/codemap.md":                       {"待执行并发验收", "@create、@create"},
		"backend/internal/business/model/seat_booking_enum.go":          {"SeatBookingStateOutcome", "Outcomes:", "Reopens: true"},
		"backend/internal/business/model/seat_booking_contract.go":      {"SeatBookingInitialStates", "SeatBookingTerminalStates", "存在余量", "余量为零且可候补"},
		"frontend/apps/web-ele/src/views/business/seat-booking/dict.ts": {"outcomes:", "reopens: true", "余量为零且可候补"},
	} {
		data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(name)))
		if err != nil {
			t.Fatal(err)
		}
		for _, part := range parts {
			if !strings.Contains(string(data), part) {
				t.Errorf("%s 未保留 %q", name, part)
			}
		}
	}
	codemap, err := os.ReadFile(filepath.Join(root, "docs", "blueprints", c.Name, "codemap.md"))
	if err != nil {
		t.Fatal(err)
	}
	for _, claim := range []string{"单测通过", "已通过：CLI", "缺口已由手写四层实现补齐"} {
		if strings.Contains(string(codemap), claim) {
			t.Errorf("仅有文件锚点却声称 %s", claim)
		}
	}

}

func TestWorkflowRejectsInvalidDeclarations(t *testing.T) {
	cases := []struct {
		name   string
		change func(*contract.Contract)
		want   string
	}{
		{"未知初态", func(c *contract.Contract) { c.Workflow.Initial[0].To = "Unknown" }, "分支目标"},
		{"条件重复", func(c *contract.Contract) { c.Actions[1].Outcomes[0].When = c.Actions[1].Outcomes[1].When }, "分支条件"},
		{"默认去向和分支冲突", func(c *contract.Contract) { c.Actions[1].To = "Waiting" }, "不能同时"},
		{"隐式重入", func(c *contract.Contract) { c.Actions[1].Reopens = false }, "reopens"},
		{"非终态声明重入", func(c *contract.Contract) { c.Actions[0].Reopens = true }, "重入"},
		{"初态与默认值矛盾", func(c *contract.Contract) { c.Fields[1].Default = "cancelled" }, "默认值"},
		{"单记录代替跨记录", func(c *contract.Contract) { c.TransactionRules[0].Participants = []string{"pool"} }, "参与对象"},
		{"错误的事务动作", func(c *contract.Contract) { c.TransactionRules[0].Actions = []string{"lost"} }, "动作"},
		{"条件未说明", func(c *contract.Contract) { c.Scenarios[4].Concurrent.Setup = " " }, "前置条件"},
		{"单请求冒充并发", func(c *contract.Contract) { c.Scenarios[4].Concurrent.Actions = []string{"@create"} }, "两个并行"},
		{"错误的并发事务", func(c *contract.Contract) { c.Scenarios[4].Concurrent.Transaction = "unknown" }, "未知事务"},
		{"并行动作遗漏于事务", func(c *contract.Contract) { c.TransactionRules[0].Actions = []string{"cancel"} }, "不属于"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c := bookingContract(t)
			tc.change(c)
			if err := c.Validate(); err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("期望 %s，得到 %v", tc.want, err)
			}
		})
	}
}

func TestWorkflowReviewBlocksMissingCoverageAndDisconnectedCycle(t *testing.T) {
	root := setupProject(t)
	c := bookingContract(t)
	c.Scenarios = append(c.Scenarios[:4], c.Scenarios[5:]...)
	// 两个相互可达的状态仍可能与所有真实入口隔离。
	for _, name := range []string{"Lost", "Elsewhere"} {
		c.Enums[0].Members = append(c.Enums[0].Members, contract.EnumMember{Key: name, Value: name, Label: name})
	}
	for _, pair := range [][3]string{{"lose", "Lost", "Elsewhere"}, {"loop", "Elsewhere", "Lost"}} {
		a := c.Actions[0]
		a.Name = pair[0]
		a.From = []string{pair[1]}
		a.To = pair[2]
		c.Actions = append(c.Actions, a)
	}
	writeContract(t, root, c)
	if out, err := run(t, "review", c.Name); err == nil {
		t.Fatalf("带阻断项的审核不应通过：%s", out)
	}
	if _, err := run(t, "freeze", c.Name); err == nil {
		t.Fatal("不能冻结缺少并发验收或存在断开子图的契约")
	}
	data, err := os.ReadFile(filepath.Join(root, "docs", "blueprints", c.Name, "review.json"))
	if err != nil {
		t.Fatal(err)
	}
	for _, code := range []string{"TX_CONCURRENCY", "STATE_NO_ENTRY", "STATE_NO_EXIT"} {
		if !strings.Contains(string(data), code) {
			t.Errorf("审核遗漏阻断项 %s", code)
		}
	}
}

func TestTransactionOnlyContractWithholdsGenericWrites(t *testing.T) {
	root := setupProject(t)
	c := samplePlainContract()
	c.TransactionRules = []contract.TransactionRule{{Name: "capacity", Actions: []string{"@update"}, Participants: []string{"pool", "booking"}, Invariant: "名额不得少于已占席位数"}}
	c.Scenarios = append(c.Scenarios, contract.ScenarioDef{Name: "同时缩减容量", Kind: "concurrency", Expect: "不出现负余量", Concurrent: &contract.ConcurrentCase{Transaction: "capacity", Setup: "同一席位池两个连接并发更新", Actions: []string{"@update", "@update"}}})
	writeContract(t, root, c)
	generateDryRun = false
	generateCheck = false
	for _, cmd := range []string{"draft", "review", "freeze", "generate"} {
		if out, err := run(t, cmd, c.Name); err != nil {
			t.Fatalf("%s: %v\n%s", cmd, err, out)
		}
	}
	if _, err := os.Stat(filepath.Join(root, "backend/internal/business/handler/widget.go")); !os.IsNotExist(err) {
		t.Fatalf("有跨记录约束时发布了不检查不变量的通用写接口：%v", err)
	}
	for _, target := range c.Derive().Targets {
		if _, err := os.Stat(filepath.Join(root, filepath.FromSlash(target))); err != nil {
			t.Fatal(err)
		}
	}
}

func TestSingleRecordConcurrentScenario(t *testing.T) {
	c := samplePlainContract()
	c.Scenarios = append(c.Scenarios, contract.ScenarioDef{Name: "两个编辑提交相同版本", Kind: "concurrency", Expect: "只有一次提交成功", Concurrent: &contract.ConcurrentCase{Setup: "两个会话同时编辑同一记录", Actions: []string{"@update", "@update"}}})
	if err := c.Validate(); err != nil {
		t.Fatal(err)
	}
	if !c.Review().Passed {
		t.Fatal("单记录并发验收不需要声明跨记录事务")
	}
}
