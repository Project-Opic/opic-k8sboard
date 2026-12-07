// Package k8s —— Kuboard V4 兼容 HTTP 面。
//
// 两类接口：
//  1. `/api/<domain>.kuboard.cn/v4/...`：逐字对齐参照实现的路径与响应包封（code/data/timestamp），
//     供差分语料与浏览器对标使用；认证仍由 opic-techbase 的 JWT 承担（差异 C101）。
//  2. `/api/v1/kuboard/resources/:resource`：工作台前端使用的统一包封接口，
//     走 http 拦截器的 returnInfo/SUC0000 契约。
package k8s

import (
	"bytes"
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"gitcode.com/opic-ontology/opic-techbase/internal/api/common"
	svc "gitcode.com/opic-ontology/opic-techbase/internal/service/k8s"
)

// kuboardOK 复刻参照实现的响应包封。Swagger 要求 message/exception/warnings 也存在。
func kuboardOK(c *gin.Context, data any) {
	c.JSON(200, gin.H{
		"code": 200, "data": data,
		"timestamp": time.Now().Format("2006-01-02T15:04:05.000Z07:00"),
	})
}

func kuboardStr(v any) string {
	if v == nil {
		return ""
	}
	if s, ok := v.(string); ok {
		return s
	}
	return fmt.Sprint(v)
}

func kuboardFail(c *gin.Context, err error) {
	c.JSON(500, gin.H{
		"code": 500, "data": nil,
		"timestamp": time.Now().Format("2006-01-02T15:04:05.000Z07:00"), "message": err.Error(),
	})
}

// KuboardClusterList GET /api/cluster.kuboard.cn/v4/cluster
func KuboardClusterList(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("pageNum", "1"))
	size, _ := strconv.Atoi(c.DefaultQuery("pageSize", "10"))
	out, err := svc.ClusterList(svc.ClusterQuery{Page: page, Size: size, Q: strings.TrimSpace(c.Query("q"))})
	if err != nil {
		kuboardFail(c, err)
		return
	}
	list := make([]any, 0, len(out.List))
	for _, row := range out.List {
		uid := strconv.FormatInt(int64Of(row["id"]), 10)
		statusName := "unknown"
		if row["status"] == "available" || row["status"] == "configured" {
			statusName = "ready"
		}
		importStatus := "success"
		version := kuboardStr(row["kube_version"])
		list = append(list, gin.H{
			"apiVersion": "cluster.kuboard.cn/v4", "kind": "KuboardCluster",
			"metadata": gin.H{
				"name": kuboardStr(row["name"]), "uid": uid, "createTime": row["created_at"],
				"updateTime": row["updated_at"], "resourceVersion": int64Of(row["id"]),
			},
			"spec": gin.H{
				"description": kuboardStr(row["remark"]), "importType": "kubeconfig",
				"apiServerUrl": kuboardStr(row["api_server"]), "apiServerSkipVerifyHostname": true,
			},
			"status": gin.H{
				"status": statusName, "importStatus": importStatus,
				"k8sVersion":      gin.H{"gitVersion": version},
				"cachedRowsTotal": int64Of(row["node_count"]),
			},
		})
	}
	kuboardOK(c, gin.H{"list": list, "pageNum": out.PageV, "pageSize": out.Size, "total": out.Total})
}

// KuboardCacheResources GET /api/cluster.kuboard.cn/v4/cluster-cache/cache-resources
// 资源清单逐字取自参照实例 v4.3.7.2 的实抓响应（reference/openapi.json 未给出枚举）。
var kuboardCacheResources = []gin.H{
	{"apiGroup": ":", "resource": "pods", "syncType": "watch"},
	{"apiGroup": "", "resource": "namespaces", "syncType": "polling"},
	{"apiGroup": "", "resource": "nodes", "syncType": "polling"},
	{"apiGroup": "", "resource": "events", "syncType": "watch"},
	{"apiGroup": "apps", "resource": "deployments", "syncType": "watch"},
	{"apiGroup": "apps", "resource": "daemonsets", "syncType": "watch"},
	{"apiGroup": "apps", "resource": "statefulsets", "syncType": "watch"},
	{"apiGroup": "apiextensions.k8s.io", "resource": "customresourcedefinitions", "syncType": "polling"},
	{"apiGroup": "", "resource": "services", "syncType": "watch"},
	{"apiGroup": "", "resource": "endpoints", "syncType": "watch"},
	{"apiGroup": "discovery.k8s.io", "resource": "endpointslices", "syncType": "watch"},
	{"apiGroup": "", "resource": "configmaps", "syncType": "polling"},
	{"apiGroup": "", "resource": "secrets", "syncType": "polling"},
	{"apiGroup": "", "resource": "persistentvolumeclaims", "syncType": "polling"},
	{"apiGroup": "networking.k8s.io", "resource": "ingresses", "syncType": "polling"},
	{"apiGroup": "networking.k8s.io", "resource": "networkpolicies", "syncType": "polling"},
	{"apiGroup": "autoscaling", "resource": "horizontalpodautoscalers", "syncType": "polling"},
	{"apiGroup": "batch", "resource": "jobs", "syncType": "polling"},
	{"apiGroup": "batch", "resource": "cronjobs", "syncType": "polling"},
	{"apiGroup": "rbac.authorization.k8s.io", "resource": "roles", "syncType": "polling"},
	{"apiGroup": "rbac.authorization.k8s.io", "resource": "rolebindings", "syncType": "polling"},
	{"apiGroup": "", "resource": "serviceaccounts", "syncType": "polling"},
	{"apiGroup": "admissionregistration.k8s.io", "resource": "mutatingwebhookconfigurations", "syncType": "polling"},
	{"apiGroup": "admissionregistration.k8s.io", "resource": "validatingwebhookconfigurations", "syncType": "polling"},
	{"apiGroup": "admissionregistration.k8s.io", "resource": "validatingadmissionpolicies", "syncType": "polling"},
	{"apiGroup": "admissionregistration.k8s.io", "resource": "validatingadmissionpolicybindings", "syncType": "polling"},
	{"apiGroup": "flowcontrol.apiserver.k8s.io", "resource": "flowschemas", "syncType": "polling"},
	{"apiGroup": "flowcontrol.apiserver.k8s.io", "resource": "prioritylevelconfigurations", "syncType": "polling"},
	{"apiGroup": "node.k8s.io", "resource": "runtimeclasses", "syncType": "polling"},
	{"apiGroup": "resource.k8s.io", "resource": "resourceclaims", "syncType": "watch"},
	{"apiGroup": "resource.k8s.io", "resource": "resourceclaimtemplates", "syncType": "watch"},
	{"apiGroup": "resource.k8s.io", "resource": "resourceslices", "syncType": "watch"},
	{"apiGroup": "resource.k8s.io", "resource": "podschedulingreadiness", "syncType": "watch"},
}

func KuboardCacheResources(c *gin.Context) { kuboardOK(c, kuboardCacheResources) }

// KuboardSelectCluster GET /api/cluster.kuboard.cn/v4/cluster-cache/select-cluster
func KuboardSelectCluster(c *gin.Context) {
	out, err := svc.ClusterList(svc.ClusterQuery{Page: 1, Size: 200})
	if err != nil {
		kuboardFail(c, err)
		return
	}
	list := make([]any, 0, len(out.List))
	for _, row := range out.List {
		statusName := "unknown"
		if row["status"] == "available" || row["status"] == "configured" {
			statusName = "ready"
		}
		list = append(list, gin.H{
			"id": strconv.FormatInt(int64Of(row["id"]), 10), "name": kuboardStr(row["name"]),
			"version": kuboardStr(row["kube_version"]), "importStatus": "success", "healthStatus": statusName,
		})
	}
	kuboardOK(c, list)
}

// KuboardSelectNamespace GET /api/cluster.kuboard.cn/v4/cluster-cache/select-namespace
func KuboardSelectNamespace(c *gin.Context) {
	id, _ := strconv.ParseInt(strings.TrimSpace(c.Query("clusterId")), 10, 64)
	rows, err := svc.NamespaceOptions(id)
	if err != nil {
		kuboardFail(c, err)
		return
	}
	list := make([]any, 0, len(rows))
	for _, ns := range rows {
		list = append(list, gin.H{"name": ns, "clusterId": strconv.FormatInt(id, 10)})
	}
	kuboardOK(c, list)
}

// KuboardResourceList GET /api/v1/kuboard/resources/:resource
func KuboardResourceList(c *gin.Context) {
	q := svc.ResourceQuery{
		ClusterID: clusterIDOf(c),
		Resource:  strings.ToLower(strings.TrimSpace(c.Param("resource"))),
		Namespace: strings.TrimSpace(c.Query("namespace")),
		Q:         strings.TrimSpace(c.Query("q")),
		Kind:      strings.TrimSpace(c.Query("kind")),
	}
	q.Page, _ = strconv.Atoi(c.DefaultQuery("page", "1"))
	q.Cached = strings.EqualFold(strings.TrimSpace(c.Query("cached")), "true")
	out, err := svc.KuboardResourceList(q)
	if err != nil {
		common.FailJSON(c, err)
		return
	}
	common.OKJSON(c, out, "")
}

// KuboardResourceItem GET /api/v1/kuboard/resources/:resource/item
func KuboardResourceItem(c *gin.Context) {
	obj, err := svc.KuboardResourceItem(clusterIDOf(c), c.Param("resource"),
		strings.TrimSpace(c.Query("namespace")), strings.TrimSpace(c.Query("name")))
	if err != nil {
		common.FailJSON(c, err)
		return
	}
	common.OKJSON(c, obj, "")
}

// KuboardResourcePatch PUT /api/v1/kuboard/resources/:resource/item
func KuboardResourcePatch(c *gin.Context) {
	var body struct {
		Namespace string         `json:"namespace"`
		Name      string         `json:"name"`
		Patch     map[string]any `json:"patch"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		common.FailJSON(c, err)
		return
	}
	out, err := svc.KuboardResourcePatch(clusterIDOf(c), c.Param("resource"), body.Namespace, body.Name, body.Patch)
	if err != nil {
		common.FailJSON(c, err)
		return
	}
	common.OKJSON(c, out, "资源已更新")
}

// KuboardK8sAPIProxy 对齐参照站 GET/PUT/POST/DELETE/PATCH /k8s-api/{clusterId}/**
// 的透明代理行为：路径、query、body、Content-Type 逐字透传，状态码原样回传。
// 这是差异 C003 关闭后的主通道，YAML apply（application/yaml）经此进入 K8s API Server。
func KuboardK8sAPIProxy(c *gin.Context) {
	id, err := strconv.ParseInt(strings.TrimSpace(c.Param("clusterId")), 10, 64)
	if err != nil || id <= 0 {
		kuboardFail(c, fmt.Errorf("非法 clusterId：%s", c.Param("clusterId")))
		return
	}
	body, err := io.ReadAll(io.LimitReader(c.Request.Body, 33<<20))
	if err != nil {
		kuboardFail(c, err)
		return
	}
	out, err := svc.KuboardAPIProxy(id, c.Request.Method, c.Param("path"),
		c.Request.URL.RawQuery, c.ContentType(), body)
	if err != nil {
		kuboardFail(c, err)
		return
	}
	contentType := out.ContentType
	if contentType == "" {
		contentType = "application/json; charset=utf-8"
	}
	c.Data(out.Status, contentType, out.Body)
}

// kuboardFileTarget 解析 /k8s-upload|download/{clusterId}/api/v1/namespaces/{ns}/pods/{pod}/files。
func kuboardFileTarget(c *gin.Context) (int64, string, string, string, error) {
	id, err := strconv.ParseInt(strings.TrimSpace(c.Param("clusterId")), 10, 64)
	if err != nil || id <= 0 {
		return 0, "", "", "", fmt.Errorf("非法 clusterId：%s", c.Param("clusterId"))
	}
	ns, pod := strings.TrimSpace(c.Param("namespace")), strings.TrimSpace(c.Param("pod"))
	if ns == "" || pod == "" || strings.ContainsAny(ns+pod, "/?") {
		return 0, "", "", "", fmt.Errorf("namespace 或 pod 不合法")
	}
	return id, ns, pod, strings.TrimSpace(c.Query("container")), nil
}

// KuboardFileUpload 对应参照站 POST /k8s-upload/{clusterId}/.../files。
func KuboardFileUpload(c *gin.Context) {
	id, ns, pod, container, err := kuboardFileTarget(c)
	if err != nil {
		kuboardFail(c, err)
		return
	}
	remotePath := strings.TrimSpace(c.Query("path"))
	offset, _ := strconv.ParseInt(c.DefaultQuery("offset", "0"), 10, 64)
	msg, err := svc.PodFileUpload(id, ns, pod, container, remotePath, offset, c.Request.Body)
	if err != nil {
		kuboardFail(c, err)
		return
	}
	kuboardOK(c, gin.H{"path": remotePath, "message": msg})
}

// KuboardFileDownload 对应参照站 GET /k8s-download/{clusterId}/.../files，tar 流原样回传。
func KuboardFileDownload(c *gin.Context) {
	id, ns, pod, container, err := kuboardFileTarget(c)
	if err != nil {
		kuboardFail(c, err)
		return
	}
	remotePath := strings.TrimSpace(c.Query("path"))
	data, msg, err := svc.PodFileDownload(id, ns, pod, container, remotePath)
	if err != nil {
		kuboardFail(c, err)
		return
	}
	c.Header("X-Kuboard-Message", msg)
	c.Data(200, "application/x-tar", data)
}

// podFileProbe 对应参照站 HEAD /k8s-upload|download/.../files：只做参数与凭据预检。
func podFileProbe(c *gin.Context) {
	id, ns, pod, _, err := kuboardFileTarget(c)
	if err != nil {
		kuboardFail(c, err)
		return
	}
	if err := svc.ExecPreflight(id); err != nil {
		kuboardFail(c, err)
		return
	}
	_ = ns
	_ = pod
	c.Status(200)
}

// KuboardFileProbe 是 upload/download 共用 HEAD 处理器的导出包装。
func KuboardFileProbe(c *gin.Context) { podFileProbe(c) }

// kuboardNoBody 供单元测试复用，确认空 body 不会引入 nil panic。
func kuboardNoBody(b []byte) bool { return bytes.Equal(b, nil) || len(b) == 0 }

// KuboardKbSelfCheck GET /api/config.kuboard.cn/v4/kb-schema/self-check
// 返回 25 张 kb_* 表的落地自检结果（差异 C004）。
func KuboardKbSelfCheck(c *gin.Context) {
	missing, err := svc.KuboardKbSelfCheck()
	if err != nil {
		kuboardFail(c, err)
		return
	}
	kuboardOK(c, gin.H{
		"expected": len(svc.KuboardKbTables()), "present": len(svc.KuboardKbTables()) - len(missing),
		"missing": missing, "healthy": len(missing) == 0,
	})
}

// KuboardMcpChangePlanList GET /api/mcp.kuboard.cn/v4/change-plans
func KuboardMcpChangePlanList(c *gin.Context) {
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "50"))
	plans, err := svc.KuboardMcpPlanList(limit)
	if err != nil {
		kuboardFail(c, err)
		return
	}
	kuboardOK(c, gin.H{"list": plans, "total": len(plans)})
}

// KuboardMcpChangePlanGet GET /api/mcp.kuboard.cn/v4/change-plans/:planId
func KuboardMcpChangePlanGet(c *gin.Context) {
	plan, err := svc.KuboardMcpPlanGet(c.Param("planId"))
	if err != nil {
		kuboardFail(c, err)
		return
	}
	if plan == nil {
		kuboardFail(c, fmt.Errorf("变更计划不存在：%s", c.Param("planId")))
		return
	}
	kuboardOK(c, plan)
}

// KuboardMcpChangePlanDecide POST /api/mcp.kuboard.cn/v4/change-plans/:planId/{approve,reject,rollback}
func KuboardMcpChangePlanDecide(c *gin.Context) {
	action := strings.TrimSpace(c.Param("action"))
	statusMap := map[string]string{"approve": "approved", "reject": "rejected", "rollback": "rolled_back"}
	status, ok := statusMap[action]
	if !ok {
		kuboardFail(c, fmt.Errorf("不支持的审批动作：%s", action))
		return
	}
	var body struct {
		ApprovalToken string `json:"approvalToken"`
	}
	_ = c.ShouldBindJSON(&body)
	if err := svc.KuboardMcpPlanDecide(c.Param("planId"), body.ApprovalToken, status); err != nil {
		kuboardFail(c, err)
		return
	}
	kuboardOK(c, gin.H{"planId": c.Param("planId"), "status": status})
}


// KuboardCacheStatus GET /api/cluster.kuboard.cn/v4/cluster-cache/cache-status
func KuboardCacheStatus(c *gin.Context) {
	id, _ := strconv.ParseInt(strings.TrimSpace(c.Query("clusterId")), 10, 64)
	out, err := svc.KuboardCacheStatus(resolveCacheClusterID(c, id))
	if err != nil {
		kuboardFail(c, err)
		return
	}
	kuboardOK(c, out)
}

// KuboardCacheDataCount GET /api/cluster.kuboard.cn/v4/cluster-cache/cache-data-count
func KuboardCacheDataCount(c *gin.Context) {
	status, err := svc.KuboardCacheStatus(resolveCacheClusterID(c, 0))
	if err != nil {
		kuboardFail(c, err)
		return
	}
	kuboardOK(c, gin.H{"cachedRows": status["cachedRows"]})
}

// KuboardCacheSyncTaskLogs GET /api/cluster.kuboard.cn/v4/cluster/{uid}/sync-task-logs
func KuboardCacheSyncTaskLogs(c *gin.Context) {
	id, _ := strconv.ParseInt(strings.TrimSpace(c.Param("uid")), 10, 64)
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "50"))
	logs, err := svc.KuboardCacheSyncTaskLogs(resolveCacheClusterID(c, id), limit)
	if err != nil {
		kuboardFail(c, err)
		return
	}
	kuboardOK(c, logs)
}

// KuboardCacheRestartFullSync POST /api/cluster.kuboard.cn/v4/cluster/{uid}/restart-full-sync
func KuboardCacheRestartFullSync(c *gin.Context) {
	id, _ := strconv.ParseInt(strings.TrimSpace(c.Param("uid")), 10, 64)
	if id <= 0 {
		kuboardFail(c, fmt.Errorf("非法 clusterId：%s", c.Param("uid")))
		return
	}
	out, err := svc.KuboardCacheSyncOnce(id)
	if err != nil {
		kuboardFail(c, err)
		return
	}
	kuboardOK(c, out)
}

// resolveCacheClusterID 兼容 clusterId query / uid path；缺省取首个可用集群。
func resolveCacheClusterID(c *gin.Context, given int64) int64 {
	if given > 0 {
		return given
	}
	if id, _ := strconv.ParseInt(strings.TrimSpace(c.Query("clusterId")), 10, 64); id > 0 {
		return id
	}
	page, err := svc.ClusterList(svc.ClusterQuery{Page: 1, Size: 200})
	if err == nil && page != nil {
		for _, row := range page.List {
			if strOf2(row["status"]) != "disabled" {
				return int642(row["id"])
			}
		}
	}
	return 0
}

func strOf2(v any) string {
	if v == nil {
		return ""
	}
	if s, ok := v.(string); ok {
		return s
	}
	return fmt.Sprint(v)
}

func int642(v any) int64 {
	switch x := v.(type) {
	case int64:
		return x
	case int:
		return int64(x)
	case float64:
		return int64(x)
	}
	return 0
}
