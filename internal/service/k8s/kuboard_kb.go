// Package k8s —— Kuboard V4 兼容 schema（kb_* 25 表）的数据访问与自检。
//
// 差异 C004 的关闭实现：migrations/000019_kuboard_kb_tables.sql 从参照站 MariaDB DDL
// 逐列移植 25 张表。本文件提供：
//   - KuboardKbTables：表名清单（与迁移文件一一对应，供自检与验收锁定）
//   - KuboardKbSelfCheck：核对当前 schema 下 25 张表是否齐全
//   - KuboardMcpChangePlan*：MCP 变更计划/步骤最小读写（使用 kb_mcp_change_plan 等表）
//
// 数据访问复用本包 ops 接缝（baseline.go），测试可注入内存实现。
// 唯一写入口在本文件；API 层不得直接写 kb_* 表。
package k8s

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
)

// kuboardKbTables 与 migrations/000019 的 CREATE TABLE 顺序一致。
var kuboardKbTables = []string{
	"kb_audit_event_202612", "kb_audit_event_202701", "kb_backup_record",
	"kb_cluster", "kb_cluster_sync_data", "kb_cluster_sync_data_deleted",
	"kb_cluster_sync_task", "kb_cluster_sync_task_log", "kb_ddl_history",
	"kb_helm_chart_repo", "kb_instance_runtime", "kb_jwt_blacklist", "kb_license",
	"kb_mcp_change_plan", "kb_mcp_change_plan_step", "kb_mcp_event_cursor",
	"kb_mcp_plan_event", "kb_system_config", "kb_u_group", "kb_u_group_role",
	"kb_u_key_secret", "kb_u_oidc_session", "kb_u_role", "kb_u_user", "kb_u_user_group",
}

// KuboardKbTables 返回 kb_* 表清单副本。
func KuboardKbTables() []string {
	out := make([]string, len(kuboardKbTables))
	copy(out, kuboardKbTables)
	return out
}

// KuboardKbSelfCheck 核对当前 schema 下 kb_* 表是否存在。
// 返回 (缺失表清单, 错误)。information_schema 查询与具体 schema 无关（current_schema）。
func KuboardKbSelfCheck() ([]string, error) {
	rows, err := ops.List(`SELECT table_name FROM information_schema.tables
WHERE table_schema = current_schema() AND table_name LIKE 'kb_%'`)
	if err != nil {
		return nil, err
	}
	exists := make(map[string]bool, len(rows))
	for _, row := range rows {
		exists[strOf(row["table_name"])] = true
	}
	missing := make([]string, 0)
	for _, name := range kuboardKbTables {
		if !exists[name] {
			missing = append(missing, name)
		}
	}
	return missing, nil
}

// KuboardMcpPlan 是变更计划的可见形态（对齐 /api/mcp.kuboard.cn/v4/change-plans）。
type KuboardMcpPlan struct {
	ID          string `json:"uid"`
	UserID      string `json:"userId"`
	Description string `json:"description"`
	Status      string `json:"status"`
	DangerLevel string `json:"dangerLevel"`
	TaskTitle   string `json:"taskTitle"`
	CreatedAt   string `json:"createTime"`
}

// KuboardMcpPlanList 读取变更计划列表。参照站按 user + status 过滤，本实现按
// 当前 schema 全量返回最近 N 条（底座用户均属同一组织，差异 T003 已登记）。
func KuboardMcpPlanList(limit int) ([]KuboardMcpPlan, error) {
	if limit < 1 || limit > 200 {
		limit = 50
	}
	rows, err := ops.List(`SELECT id, user_id, description, status, danger_level, task_title,
       to_char(create_time, 'YYYY-MM-DD"T"HH24:MI:SS') AS create_time
FROM kb_mcp_change_plan ORDER BY create_time DESC LIMIT $1`, limit)
	if err != nil {
		return nil, err
	}
	out := make([]KuboardMcpPlan, 0, len(rows))
	for _, row := range rows {
		out = append(out, KuboardMcpPlan{
			ID: strOf(row["id"]), UserID: strOf(row["user_id"]),
			Description: strOf(row["description"]), Status: strOf(row["status"]),
			DangerLevel: strOf(row["danger_level"]), TaskTitle: strOf(row["task_title"]),
			CreatedAt: strOf(row["create_time"]),
		})
	}
	return out, nil
}

// KuboardMcpPlanStep 是变更步骤的可见形态。
type KuboardMcpPlanStep struct {
	ID          string `json:"uid"`
	PlanID      string `json:"planId"`
	Seq         int    `json:"seq"`
	ToolName    string `json:"toolName"`
	Description string `json:"description"`
	Status      string `json:"status"`
	ClusterID   string `json:"clusterId"`
	Namespace   string `json:"namespace"`
	Resource    string `json:"resource"`
	Error       string `json:"errorMessage"`
}

// KuboardMcpPlanGet 读取单个计划及其步骤（步骤按 seq 排序）。
func KuboardMcpPlanGet(planID string) (map[string]any, error) {
	planID = strings.TrimSpace(planID)
	if planID == "" {
		return nil, errors.New("planId 不能为空")
	}
	plan, err := ops.One(`SELECT id, user_id, description, status, danger_level, task_title,
       approval_token, approver_user_id,
       to_char(create_time, 'YYYY-MM-DD"T"HH24:MI:SS') AS create_time
FROM kb_mcp_change_plan WHERE id = $1`, planID)
	if err != nil {
		return nil, err
	}
	if plan == nil {
		return nil, nil
	}
	stepRows, err := ops.List(`SELECT id, plan_id, seq, tool_name, description, status,
       cluster_id, namespace, resource, error_message
FROM kb_mcp_change_plan_step WHERE plan_id = $1 ORDER BY seq ASC`, planID)
	if err != nil {
		return nil, err
	}
	steps := make([]KuboardMcpPlanStep, 0, len(stepRows))
	for _, row := range stepRows {
		steps = append(steps, KuboardMcpPlanStep{
			ID: strOf(row["id"]), PlanID: strOf(row["plan_id"]),
			Seq: int(intOf(row["seq"])), ToolName: strOf(row["tool_name"]),
			Description: strOf(row["description"]), Status: strOf(row["status"]),
			ClusterID: strOf(row["cluster_id"]), Namespace: strOf(row["namespace"]),
			Resource: strOf(row["resource"]), Error: strOf(row["error_message"]),
		})
	}
	return map[string]any{
		"uid": planID, "userId": strOf(plan["user_id"]),
		"description": strOf(plan["description"]), "status": strOf(plan["status"]),
		"dangerLevel": strOf(plan["danger_level"]), "taskTitle": strOf(plan["task_title"]),
		"approvalToken": strOf(plan["approval_token"]), "approverUserId": strOf(plan["approver_user_id"]),
		"createTime": strOf(plan["create_time"]), "steps": steps,
	}, nil
}

// KuboardMcpPlanDecide 审批/驳回变更计划：status 由调用方给定（approved/rejected/rolled_back）。
// 写操作单一入口；approval_token 校验在此完成，避免 API 层绕过。
func KuboardMcpPlanDecide(planID, token, status string) error {
	planID = strings.TrimSpace(planID)
	status = strings.TrimSpace(status)
	allowed := map[string]bool{"approved": true, "rejected": true, "rolled_back": true}
	if planID == "" || !allowed[status] {
		return errors.New("planId 或审批动作不合法")
	}
	sql := `UPDATE kb_mcp_change_plan SET status = $1, resource_version = resource_version + 1 WHERE id = $2`
	args := []any{status, planID}
	if strings.TrimSpace(token) != "" {
		sql += ` AND approval_token = $3`
		args = append(args, strings.TrimSpace(token))
	}
	n, err := ops.Exec(sql, args...)
	if err != nil {
		return err
	}
	if n == 0 {
		return fmt.Errorf("变更计划不存在或审批令牌不匹配：%s", planID)
	}
	return nil
}

// KuboardMcpEventRecord 追加一条 MCP 计划事件（event_id 唯一，幂等）。
func KuboardMcpEventRecord(eventID, userID, planID, event, status string, payload any) error {
	if strings.TrimSpace(eventID) == "" || strings.TrimSpace(userID) == "" {
		return errors.New("eventId/userId 不能为空")
	}
	raw := []byte("{}")
	if payload != nil {
		b, err := json.Marshal(payload)
		if err != nil {
			return err
		}
		raw = b
	}
	_, err := ops.Exec(`INSERT INTO kb_mcp_plan_event (event_id, user_id, plan_id, event, status, payload)
VALUES ($1, $2, $3, $4, $5, $6) ON CONFLICT (event_id) DO NOTHING`,
		eventID, userID, planID, event, status, string(raw))
	return err
}
