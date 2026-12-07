// Package k8s —— Kuboard V4 兼容 HTTP 面。
//
// 两类接口：
//  1. `/api/<domain>.kuboard.cn/v4/...`：逐字对齐参照实现的路径与响应包封（code/data/timestamp），
//     供差分语料与浏览器对标使用；认证仍由 opic-techbase 的 JWT 承担（差异 C101）。
//  2. `/api/v1/kuboard/resources/:resource`：工作台前端使用的统一包封接口，
//     走 http 拦截器的 returnInfo/SUC0000 契约。
package k8s

import (
	"fmt"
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
