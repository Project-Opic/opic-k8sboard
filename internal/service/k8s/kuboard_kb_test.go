package k8s

import (
	"strings"
	"testing"
)

// kb_* 表清单锁定：与 migrations/000019 一致，25 张，顺序与参照 dump 相同。
func TestKuboardKbTables(t *testing.T) {
	tables := KuboardKbTables()
	if len(tables) != 25 {
		t.Fatalf("kb_* tables = %d, want 25", len(tables))
	}
	want := []string{"kb_audit_event_202612", "kb_cluster_sync_data", "kb_cluster_sync_task",
		"kb_mcp_change_plan", "kb_system_config", "kb_u_user", "kb_u_user_group"}
	set := map[string]bool{}
	for _, x := range tables {
		set[x] = true
	}
	for _, x := range want {
		if !set[x] {
			t.Fatalf("missing table %s", x)
		}
	}
	//  Defense: 返回副本，调用方修改不应污染包级清单。
	tables[0] = "tampered"
	if KuboardKbTables()[0] == "tampered" {
		t.Fatal("KuboardKbTables leaked internal slice")
	}
}

// 自检：通过 ops 接缝注入 information_schema 结果，核对缺失表计算。
type kbFakeOps struct {
	exists map[string]bool
	execs  []string
}

func (f *kbFakeOps) List(sql string, args ...any) ([]map[string]any, error) {
	if strings.Contains(sql, "information_schema.tables") {
		rows := make([]map[string]any, 0, len(f.exists))
		for name := range f.exists {
			rows = append(rows, map[string]any{"table_name": name})
		}
		return rows, nil
	}
	if strings.Contains(sql, "kb_mcp_change_plan_step") {
		return []map[string]any{{"id": "s1", "plan_id": "p1", "seq": int64(1), "tool_name": "patch",
			"description": "修改 Deployment", "status": "done", "cluster_id": "1", "namespace": "default",
			"resource": "deployments/web"}}, nil
	}
	if strings.Contains(sql, "kb_mcp_change_plan") {
		return []map[string]any{{"id": "p1", "user_id": "u1", "description": "扩缩容",
			"status": "pending", "danger_level": "low", "task_title": "扩容",
			"create_time": "2026-12-07T10:00:00"}}, nil
	}
	return nil, nil
}

func (f *kbFakeOps) One(sql string, args ...any) (map[string]any, error) {
	if strings.Contains(sql, "kb_mcp_change_plan WHERE id") {
		return map[string]any{"id": "p1", "user_id": "u1", "description": "扩缩容",
			"status": "pending", "danger_level": "low", "task_title": "扩容",
			"approval_token": "tok", "approver_user_id": "", "create_time": "2026-12-07T10:00:00"}, nil
	}
	return nil, nil
}

func (f *kbFakeOps) Exec(sql string, args ...any) (int64, error) {
	f.execs = append(f.execs, sql)
	if strings.Contains(sql, "approval_token") {
		if len(args) < 3 || args[2] != "bad" {
			return 1, nil
		}
		return 0, nil
	}
	return 1, nil
}

func (f *kbFakeOps) Count(sql string, args ...any) (int64, error) { return 0, nil }

func useKbFake(f *kbFakeOps) func() {
	SetStoreOps(f)
	return func() { SetStoreOps(dbStoreOps{}) }
}

func TestKuboardKbSelfCheck(t *testing.T) {
	f := &kbFakeOps{exists: map[string]bool{}}
	for _, name := range KuboardKbTables() {
		f.exists[name] = true
	}
	restore := useKbFake(f)
	defer restore()

	missing, err := KuboardKbSelfCheck()
	if err != nil || len(missing) != 0 {
		t.Fatalf("self-check = %v, %v; want no missing", missing, err)
	}
	delete(f.exists, "kb_license")
	missing, err = KuboardKbSelfCheck()
	if err != nil || len(missing) != 1 || missing[0] != "kb_license" {
		t.Fatalf("self-check missing = %v, %v", missing, err)
	}
}

func TestKuboardMcpPlanFlow(t *testing.T) {
	f := &kbFakeOps{}
	restore := useKbFake(f)
	defer restore()

	plans, err := KuboardMcpPlanList(50)
	if err != nil || len(plans) != 1 || plans[0].ID != "p1" {
		t.Fatalf("plan list = %v, %v", plans, err)
	}
	plan, err := KuboardMcpPlanGet("p1")
	if err != nil || plan == nil {
		t.Fatalf("plan get = %v, %v", plan, err)
	}
	steps, ok := plan["steps"].([]KuboardMcpPlanStep)
	if !ok || len(steps) != 1 || steps[0].ToolName != "patch" {
		t.Fatalf("plan steps = %v", plan["steps"])
	}
	if err := KuboardMcpPlanDecide("p1", "bad", "approved"); err == nil {
		t.Fatal("bad approval token should fail")
	}
	if err := KuboardMcpPlanDecide("p1", "tok", "approved"); err != nil {
		t.Fatalf("approve = %v", err)
	}
	if err := KuboardMcpPlanDecide("p1", "", "unknown"); err == nil {
		t.Fatal("unknown action should fail")
	}
}
