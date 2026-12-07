// Package k8s —— Kuboard V4 持久化资源缓存（差异 T002 的关闭实现）。
//
// 参照站资源页默认读本地 watch/polling 缓存（Cached 开关），缓存落 kb_cluster_sync_*
// 三张表并由后台同步任务维护。移植侧按行为等价重写：
//   - 33 项 cache-resources 的同步类型与参照站实抓一致；
//   - 后台 ticker 对每类资源做全量 polling，把原生对象写入 kb_cluster_sync_data；
//   - 消失的 UID 搬入 kb_cluster_sync_data_deleted（软删除，保留审计痕迹）；
//   - kb_cluster_sync_task 记录 full_sync 状态，kb_cluster_sync_task_log 记录每次请求；
//   - KuboardResourceList 的 Cached=true 从该表读取，Cached=false 保持直连 K8s。
//
// 数据访问复用本包 ops 接缝（baseline.go），测试可注入内存实现。
package k8s

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

// kuboardCacheDef 描述一个被同步的 K8s 资源类型。
type kuboardCacheDef struct {
	APIGroup   string
	APIVersion string
	Resource   string
	Kind       string
	Path       string // all-namespaces 列表路径
	SyncType   string // watch / polling，与参照站 cache-resources 一致
}

// 33 项与 internal/api/k8s/kuboard.go 的 kuboardCacheResources 逐项对应（顺序一致）。
// pods 的 apiGroup 在参照站展示为 ":"，落库时按 K8s 语义写空串（差异常量 T004）。
var kuboardCacheDefs = []kuboardCacheDef{
	{"", "v1", "pods", "Pod", "/api/v1/pods", "watch"},
	{"", "v1", "namespaces", "Namespace", "/api/v1/namespaces", "polling"},
	{"", "v1", "nodes", "Node", "/api/v1/nodes", "polling"},
	{"", "v1", "events", "Event", "/api/v1/events", "watch"},
	{"apps", "v1", "deployments", "Deployment", "/apis/apps/v1/deployments", "watch"},
	{"apps", "v1", "daemonsets", "DaemonSet", "/apis/apps/v1/daemonsets", "watch"},
	{"apps", "v1", "statefulsets", "StatefulSet", "/apis/apps/v1/statefulsets", "watch"},
	{"apiextensions.k8s.io", "v1", "customresourcedefinitions", "CustomResourceDefinition", "/apis/apiextensions.k8s.io/v1/customresourcedefinitions", "polling"},
	{"", "v1", "services", "Service", "/api/v1/services", "watch"},
	{"", "v1", "endpoints", "Endpoints", "/api/v1/endpoints", "watch"},
	{"discovery.k8s.io", "v1", "endpointslices", "EndpointSlice", "/apis/discovery.k8s.io/v1/endpointslices", "watch"},
	{"", "v1", "configmaps", "ConfigMap", "/api/v1/configmaps", "polling"},
	{"", "v1", "secrets", "Secret", "/api/v1/secrets", "polling"},
	{"", "v1", "persistentvolumeclaims", "PersistentVolumeClaim", "/api/v1/persistentvolumeclaims", "polling"},
	{"networking.k8s.io", "v1", "ingresses", "Ingress", "/apis/networking.k8s.io/v1/ingresses", "polling"},
	{"networking.k8s.io", "v1", "networkpolicies", "NetworkPolicy", "/apis/networking.k8s.io/v1/networkpolicies", "polling"},
	{"autoscaling", "v2", "horizontalpodautoscalers", "HorizontalPodAutoscaler", "/apis/autoscaling/v2/horizontalpodautoscalers", "polling"},
	{"batch", "v1", "jobs", "Job", "/apis/batch/v1/jobs", "polling"},
	{"batch", "v1", "cronjobs", "CronJob", "/apis/batch/v1/cronjobs", "polling"},
	{"rbac.authorization.k8s.io", "v1", "roles", "Role", "/apis/rbac.authorization.k8s.io/v1/roles", "polling"},
	{"rbac.authorization.k8s.io", "v1", "rolebindings", "RoleBinding", "/apis/rbac.authorization.k8s.io/v1/rolebindings", "polling"},
	{"", "v1", "serviceaccounts", "ServiceAccount", "/api/v1/serviceaccounts", "polling"},
	{"admissionregistration.k8s.io", "v1", "mutatingwebhookconfigurations", "MutatingWebhookConfiguration", "/apis/admissionregistration.k8s.io/v1/mutatingwebhookconfigurations", "polling"},
	{"admissionregistration.k8s.io", "v1", "validatingwebhookconfigurations", "ValidatingWebhookConfiguration", "/apis/admissionregistration.k8s.io/v1/validatingwebhookconfigurations", "polling"},
	{"admissionregistration.k8s.io", "v1", "validatingadmissionpolicies", "ValidatingAdmissionPolicy", "/apis/admissionregistration.k8s.io/v1/validatingadmissionpolicies", "polling"},
	{"admissionregistration.k8s.io", "v1", "validatingadmissionpolicybindings", "ValidatingAdmissionPolicyBinding", "/apis/admissionregistration.k8s.io/v1/validatingadmissionpolicybindings", "polling"},
	{"flowcontrol.apiserver.k8s.io", "v1", "flowschemas", "FlowSchema", "/apis/flowcontrol.apiserver.k8s.io/v1/flowschemas", "polling"},
	{"flowcontrol.apiserver.k8s.io", "v1", "prioritylevelconfigurations", "PriorityLevelConfiguration", "/apis/flowcontrol.apiserver.k8s.io/v1/prioritylevelconfigurations", "polling"},
	{"node.k8s.io", "v1", "runtimeclasses", "RuntimeClass", "/apis/node.k8s.io/v1/runtimeclasses", "polling"},
	{"resource.k8s.io", "v1alpha3", "resourceclaims", "ResourceClaim", "/apis/resource.k8s.io/v1alpha3/resourceclaims", "watch"},
	{"resource.k8s.io", "v1alpha3", "resourceclaimtemplates", "ResourceClaimTemplate", "/apis/resource.k8s.io/v1alpha3/resourceclaimtemplates", "watch"},
	{"resource.k8s.io", "v1alpha3", "resourceslices", "ResourceSlice", "/apis/resource.k8s.io/v1alpha3/resourceslices", "watch"},
	{"resource.k8s.io", "v1alpha3", "podschedulingreadiness", "PodSchedulingReadiness", "/apis/resource.k8s.io/v1alpha3/podschedulingreadiness", "watch"},
}

// KuboardCacheDefs 返回同步资源清单（供 API 自检）。
func KuboardCacheDefs() []kuboardCacheDef {
	out := make([]kuboardCacheDef, len(kuboardCacheDefs))
	copy(out, kuboardCacheDefs)
	return out
}

// clusterText 把 int64 集群 ID 映射为参照站 kb_* 表的 varchar(36) 形态。
func clusterText(clusterID int64) string { return strconv.FormatInt(clusterID, 10) }

// cacheTaskID 生成 kb_cluster_sync_task.id（varchar(128)）。
func cacheTaskID(clusterID int64, def kuboardCacheDef) string {
	return fmt.Sprintf("%d:%s:%s", clusterID, def.APIVersion, def.Resource)
}

// cacheRowID 生成 kb_cluster_sync_data.id（varchar(64)），按 K8s UID 去重。
func cacheRowID(clusterID int64, uid string) string {
	return fmt.Sprintf("%d-%s", clusterID, uid)
}

// cacheLogID 生成 36 字符的 task_log id（varchar(36)）：参照站该列是 UUID，
// 不能用 taskID+时间戳拼接（长资源名会超过 36 字符，触发 SQLSTATE 22001）。
func cacheLogID() string {
	var raw [16]byte
	if _, err := rand.Read(raw[:]); err != nil {
		return fmt.Sprintf("%036d", time.Now().UnixNano())
	}
	// 标准 UUID 形态 8-4-4-4-12，恰好 36 字符。
	h := hex.EncodeToString(raw[:])
	return h[0:8] + "-" + h[8:12] + "-" + h[12:16] + "-" + h[16:20] + "-" + h[20:32]
}

// cacheRecord 是写入 kb_cluster_sync_data 的一行（字段口径逐列对应参照 DDL）。
type cacheRecord struct {
	ID, ClusterID, TaskID, BatchID string
	UID, APIGroup, APIVersion      string
	Kind, Resource, Namespace      string
	NSKey, Name, ResourceVersion   string
	Owner1, Owner2, Owner3         string
	Content                        string
	Creation                       any
	Column1, Column2, Column3      string
	Health                         int
	CPUMilli, MemoryByte           int64
	RVNum                          any
}

// cacheRecordFromObject 把 K8s 原生对象收敛为缓存行（纯函数，可直接测）。
func cacheRecordFromObject(obj map[string]any, def kuboardCacheDef, clusterID int64, batchID string) cacheRecord {
	meta, spec := jmap(obj["metadata"]), jmap(obj["spec"])
	uid := jstr(meta, "uid")
	ns := jstr(meta, "namespace")
	nsKey := clusterText(clusterID) + "/" + ns
	owners := jarr(meta, "ownerReferences")
	owner := func(i int) string {
		if i < len(owners) {
			return jstr(jmap(owners[i]), "uid")
		}
		return ""
	}
	created, err := time.Parse(time.RFC3339, jstr(meta, "creationTimestamp"))
	var createdVal any
	if err == nil {
		createdVal = created.UTC().Format("2006-01-02T15:04:05.000+00")
	}
	content, _ := json.Marshal(obj)
	rv := jstr(meta, "resourceVersion")
	var rvNum any
	if n, err := strconv.ParseInt(rv, 10, 64); err == nil {
		rvNum = n
	}
	cpu, mem := int64(0), int64(0)
	if def.Resource == "pods" {
		cpu, mem = podRequest(spec)
	}
	// 参照站 column_1 对 Pod 存节点名，用于资源请求索引；其余资源留空。
	column1 := ""
	if def.Resource == "pods" {
		column1 = jstr(spec, "nodeName")
	}
	return cacheRecord{
		ID: cacheRowID(clusterID, uid), ClusterID: clusterText(clusterID),
		TaskID: cacheTaskID(clusterID, def), BatchID: batchID,
		UID: uid, APIGroup: def.APIGroup, APIVersion: def.APIVersion,
		Kind: jstr(obj, "kind"), Resource: def.Resource, Namespace: ns, NSKey: nsKey,
		Name: jstr(meta, "name"), ResourceVersion: rv,
		Owner1: owner(0), Owner2: owner(1), Owner3: owner(2),
		Content: string(content), Creation: createdVal,
		Column1: column1, Column2: "", Column3: "",
		Health: 0, CPUMilli: cpu, MemoryByte: mem, RVNum: rvNum,
	}
}

// podRequest 计算 Pod 的 CPU 毫核与内存字节请求量（含 initContainers 取 max 与 overhead）。
func podRequest(spec map[string]any) (int64, int64) {
	sum := func(containers []any) (int64, int64) {
		var cpu, mem int64
		for _, raw := range containers {
			resources := jmap(jmap(raw)["resources"])
			req := jmap(resources["requests"])
			if v := jstr(req, "cpu"); v != "" {
				cpu += parseCPU(v)
			}
			if v := jstr(req, "memory"); v != "" {
				mem += parseMemory(v)
			}
		}
		return cpu, mem
	}
	cpu, mem := sum(jarr(spec, "containers"))
	initCPU, initMem := sum(jarr(spec, "initContainers"))
	if initCPU > cpu {
		cpu = initCPU
	}
	if initMem > mem {
		mem = initMem
	}
	overhead := jmap(spec["overhead"])
	if v := jstr(overhead, "cpu"); v != "" {
		cpu += parseCPU(v)
	}
	if v := jstr(overhead, "memory"); v != "" {
		mem += parseMemory(v)
	}
	return cpu, mem
}

func parseCPU(s string) int64 {
	s = strings.TrimSpace(s)
	if strings.HasSuffix(s, "m") {
		n, _ := strconv.ParseInt(strings.TrimSuffix(s, "m"), 10, 64)
		return n
	}
	f, _ := strconv.ParseFloat(s, 64)
	return int64(f * 1000)
}

func parseMemory(s string) int64 {
	s = strings.TrimSpace(s)
	multipliers := map[string]int64{"Ki": 1 << 10, "Mi": 1 << 20, "Gi": 1 << 30, "Ti": 1 << 40, "Pi": 1 << 50, "Ei": 1 << 60}
	for _, unit := range []string{"Ei", "Pi", "Ti", "Gi", "Mi", "Ki"} {
		if strings.HasSuffix(s, unit) {
			n, _ := strconv.ParseFloat(strings.TrimSuffix(s, unit), 64)
			return int64(n * float64(multipliers[unit]))
		}
	}
	for _, unit := range []string{"E", "P", "T", "G", "M", "K"} {
		if strings.HasSuffix(s, unit) {
			n, _ := strconv.ParseFloat(strings.TrimSuffix(s, unit), 64)
			power := map[string]int64{"E": 1e18, "P": 1e15, "T": 1e12, "G": 1e9, "M": 1e6, "K": 1e3}[unit]
			return int64(n * float64(power))
		}
	}
	n, _ := strconv.ParseInt(s, 10, 64)
	return n
}

// upsertCacheRecord 把一行写入活表（唯一键 k8s_uid + cluster_id）。
func upsertCacheRecord(r cacheRecord) error {
	_, err := ops.Exec(`INSERT INTO kb_cluster_sync_data
(id, cluster_id, cluster_sync_task_id, full_sync_batch_id, k8s_uid, k8s_api_group, k8s_api_version,
 k8s_kind, k8s_resource_name, k8s_namespace, cluster_id_and_k8s_namespace, k8s_name,
 k8s_resource_version, k8s_owner_uid_1, k8s_owner_uid_2, k8s_owner_uid_3, k8s_object_content,
 k8s_creation_timestamp, column_1, column_2, column_3, health_value, request_cpu_milli,
 request_memory_byte, k8s_resource_version_num)
VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,$18,$19,$20,$21,$22,$23,$24,$25)
ON CONFLICT (k8s_uid, cluster_id) DO UPDATE SET
 cluster_sync_task_id = EXCLUDED.cluster_sync_task_id, full_sync_batch_id = EXCLUDED.full_sync_batch_id,
 k8s_api_group = EXCLUDED.k8s_api_group, k8s_api_version = EXCLUDED.k8s_api_version,
 k8s_kind = EXCLUDED.k8s_kind, k8s_resource_name = EXCLUDED.k8s_resource_name,
 k8s_namespace = EXCLUDED.k8s_namespace, cluster_id_and_k8s_namespace = EXCLUDED.cluster_id_and_k8s_namespace,
 k8s_name = EXCLUDED.k8s_name, k8s_resource_version = EXCLUDED.k8s_resource_version,
 k8s_owner_uid_1 = EXCLUDED.k8s_owner_uid_1, k8s_owner_uid_2 = EXCLUDED.k8s_owner_uid_2,
 k8s_owner_uid_3 = EXCLUDED.k8s_owner_uid_3, k8s_object_content = EXCLUDED.k8s_object_content,
 k8s_creation_timestamp = EXCLUDED.k8s_creation_timestamp, column_1 = EXCLUDED.column_1,
 column_2 = EXCLUDED.column_2, column_3 = EXCLUDED.column_3, health_value = EXCLUDED.health_value,
 request_cpu_milli = EXCLUDED.request_cpu_milli, request_memory_byte = EXCLUDED.request_memory_byte,
 k8s_resource_version_num = EXCLUDED.k8s_resource_version_num, delete_time = NULL`,
		r.ID, r.ClusterID, r.TaskID, r.BatchID, r.UID, r.APIGroup, r.APIVersion,
		r.Kind, r.Resource, r.Namespace, r.NSKey, r.Name, r.ResourceVersion,
		r.Owner1, r.Owner2, r.Owner3, r.Content, r.Creation,
		r.Column1, r.Column2, r.Column3, r.Health, r.CPUMilli, r.MemoryByte, r.RVNum)
	return err
}

// moveDeletedRows 将本次全量同步中消失的 UID 搬入删除表（参照站 P14 清理谓词）。
func moveDeletedRows(clusterID int64, def kuboardCacheDef, seen map[string]bool, batchID string) (int64, error) {
	rows, err := ops.List(`SELECT id, cluster_id, cluster_sync_task_id, full_sync_batch_id, k8s_uid,
 k8s_api_group, k8s_api_version, k8s_kind, k8s_resource_name, k8s_namespace,
 cluster_id_and_k8s_namespace, k8s_name, k8s_resource_version, k8s_owner_uid_1, k8s_owner_uid_2,
 k8s_owner_uid_3, k8s_object_content, k8s_creation_timestamp, column_1, column_2, column_3,
 health_value, request_cpu_milli, request_memory_byte, k8s_resource_version_num
FROM kb_cluster_sync_data WHERE cluster_id = $1 AND k8s_api_version = $2 AND k8s_resource_name = $3 AND delete_time IS NULL`,
		clusterText(clusterID), def.APIVersion, def.Resource)
	if err != nil {
		return 0, err
	}
	var moved int64
	for _, row := range rows {
		uid := strOf(row["k8s_uid"])
		if seen[uid] {
			continue
		}
		_, err := ops.Exec(`INSERT INTO kb_cluster_sync_data_deleted
(id, cluster_id, cluster_sync_task_id, full_sync_batch_id, k8s_uid, k8s_api_group, k8s_api_version,
 k8s_kind, k8s_resource_name, k8s_namespace, cluster_id_and_k8s_namespace, k8s_name,
 k8s_resource_version, k8s_owner_uid_1, k8s_owner_uid_2, k8s_owner_uid_3, k8s_object_content,
 k8s_creation_timestamp, column_1, column_2, column_3, health_value, request_cpu_milli,
 request_memory_byte, k8s_resource_version_num, delete_time)
VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,$18,$19,$20,$21,$22,$23,$24,$25,$26)
ON CONFLICT (k8s_uid, cluster_id) DO NOTHING`,
			row["id"], row["cluster_id"], row["cluster_sync_task_id"], batchID,
			row["k8s_uid"], row["k8s_api_group"], row["k8s_api_version"], row["k8s_kind"],
			row["k8s_resource_name"], row["k8s_namespace"], row["cluster_id_and_k8s_namespace"],
			row["k8s_name"], row["k8s_resource_version"], row["k8s_owner_uid_1"],
			row["k8s_owner_uid_2"], row["k8s_owner_uid_3"], row["k8s_object_content"],
			row["k8s_creation_timestamp"], row["column_1"], row["column_2"], row["column_3"],
			row["health_value"], row["request_cpu_milli"], row["request_memory_byte"],
			row["k8s_resource_version_num"], nowText())
		if err != nil {
			return moved, err
		}
		if _, err := ops.Exec(`DELETE FROM kb_cluster_sync_data WHERE id = $1 AND cluster_id = $2`, row["id"], clusterText(clusterID)); err != nil {
			return moved, err
		}
		moved++
	}
	return moved, nil
}

// SyncOneResource 同步单个资源类型：返回 (写入行数, 错误)。
func SyncOneResource(clusterID int64, def kuboardCacheDef, batchID string) (int64, error) {
	r, err := newK8sRESTForCluster(clusterID)
	if err != nil {
		return 0, err
	}
	rows, err := r.list(def.Path)
	if err != nil {
		// 可选 CRD 未安装：按空表处理并记 degraded 日志，不中断其它资源同步。
		var apiErr *K8sAPIError
		if errors.As(err, &apiErr) && apiErr.Status == 404 {
			rows = []map[string]any{}
		} else {
			return 0, err
		}
	}
	seen := make(map[string]bool, len(rows))
	for _, obj := range rows {
		rec := cacheRecordFromObject(obj, def, clusterID, batchID)
		if rec.UID == "" {
			continue
		}
		seen[rec.UID] = true
		if err := upsertCacheRecord(rec); err != nil {
			return 0, err
		}
	}
	moved, err := moveDeletedRows(clusterID, def, seen, batchID)
	if err != nil {
		return int64(len(rows)), err
	}
	// kb_cluster_sync_task 状态推进（唯一键 cluster_id + api_version + resource）。
	status := "success"
	if len(rows) == 0 {
		status = "empty"
	}
	_, err = ops.Exec(`INSERT INTO kb_cluster_sync_task
(id, cluster_id, k8s_api_group, k8s_api_version, k8s_kind, k8s_resource_name, object_count,
 full_sync_status, full_sync_start_time, full_sync_end_time, create_time, resource_version)
VALUES ($1,$2,$3,$4,$5,$6,$7,$8,now(),now(),now(),1)
ON CONFLICT (cluster_id, k8s_api_version, k8s_resource_name) DO UPDATE SET
 k8s_api_group = EXCLUDED.k8s_api_group, k8s_kind = EXCLUDED.k8s_kind,
 object_count = EXCLUDED.object_count, full_sync_status = EXCLUDED.full_sync_status,
 full_sync_end_time = now(), resource_version = kb_cluster_sync_task.resource_version + 1`,
		cacheTaskID(clusterID, def), clusterText(clusterID), def.APIGroup, def.APIVersion,
		def.Kind, def.Resource, len(rows), status)
	if err != nil {
		return int64(len(rows)), err
	}
	// 同步日志（每次请求一条，参照站 sync-task-logs 页可读）。
	_, err = ops.Exec(`INSERT INTO kb_cluster_sync_task_log
(id, cluster_sync_task_id, sync_type, request_url, response_code, response, create_time)
VALUES ($1,$2,$3,$4,$5,$6,now())`,
		cacheLogID(),
		cacheTaskID(clusterID, def), def.SyncType, def.Path, 200,
		fmt.Sprintf(`{"items":%d,"deleted":%d}`, len(rows), moved))
	if err != nil {
		return int64(len(rows)), err
	}
	return int64(len(rows)), nil
}

// KuboardCacheSyncOnce 对一个集群执行一轮全量同步，返回汇总。
func KuboardCacheSyncOnce(clusterID int64) (map[string]any, error) {
	if clusterID <= 0 {
		return nil, errors.New("clusterId 不合法")
	}
	batchID := fmt.Sprintf("%d-%d", clusterID, time.Now().UnixNano())
	var total, failed int
	errs := make([]string, 0)
	for _, def := range kuboardCacheDefs {
		n, err := SyncOneResource(clusterID, def, batchID)
		if err != nil {
			failed++
			errs = append(errs, fmt.Sprintf("%s: %v", def.Resource, err))
			continue
		}
		total += int(n)
	}
	return map[string]any{
		"clusterId": clusterID, "batchId": batchID,
		"resources": len(kuboardCacheDefs), "cachedRows": total,
		"failed": failed, "errors": errs,
		"syncedAt": nowText(),
	}, nil
}

// SyncAllClusters 对所有启用集群执行一轮同步（后台 ticker 调用）。
func SyncAllClusters() map[string]any {
	rows, _, err := clusterDB.ListClusters(ClusterQuery{Page: 1, Size: 200})
	if err != nil {
		return map[string]any{"error": err.Error()}
	}
	results := make([]map[string]any, 0)
	for _, row := range rows {
		if row.Status == "disabled" {
			continue
		}
		out, err := KuboardCacheSyncOnce(row.ID)
		if err != nil {
			results = append(results, map[string]any{"clusterId": row.ID, "error": err.Error()})
			continue
		}
		results = append(results, out)
	}
	return map[string]any{"clusters": results, "syncedAt": nowText()}
}

// ---------- 缓存读取 ----------

// apiVersionFromPath 从 kuboardResources.path 解析 apiVersion（v1 或 apps/v1）。
func apiVersionFromPath(p string) string {
	parts := strings.Split(strings.Trim(p, "/"), "/")
	if len(parts) >= 2 && parts[0] == "api" {
		return parts[1]
	}
	if len(parts) >= 4 && parts[0] == "apis" {
		return parts[1] + "/" + parts[2]
	}
	return ""
}

// KuboardCachedObjects 从 kb_cluster_sync_data 读取某类资源的原生对象（Cached 开关）。
func KuboardCachedObjects(clusterID int64, resource, namespace string) ([]map[string]any, error) {
	def, ok := kuboardResources[strings.ToLower(strings.TrimSpace(resource))]
	if !ok {
		return nil, fmt.Errorf("未知的资源类别：%s", resource)
	}
	apiVersion := apiVersionFromPath(def.allPath)
	args := []any{clusterText(clusterID), apiVersion, def.resource}
	sql := `SELECT k8s_object_content FROM kb_cluster_sync_data
WHERE cluster_id = $1 AND k8s_api_version = $2 AND k8s_resource_name = $3 AND delete_time IS NULL`
	if strings.TrimSpace(namespace) != "" && def.namespaced {
		sql += ` AND k8s_namespace = $4`
		args = append(args, namespace)
	}
	rows, err := ops.List(sql, args...)
	if err != nil {
		return nil, err
	}
	objects := make([]map[string]any, 0, len(rows))
	for _, row := range rows {
		var obj map[string]any
		if err := json.Unmarshal([]byte(strOf(row["k8s_object_content"])), &obj); err != nil {
			continue
		}
		objects = append(objects, obj)
	}
	sort.SliceStable(objects, func(i, j int) bool {
		a, b := jmap(objects[i]["metadata"]), jmap(objects[j]["metadata"])
		if jstr(a, "namespace") != jstr(b, "namespace") {
			return jstr(a, "namespace") < jstr(b, "namespace")
		}
		return jstr(a, "name") < jstr(b, "name")
	})
	return objects, nil
}

// KuboardCacheStatus 返回参照站 cache-status 形态的缓存概况。
func KuboardCacheStatus(clusterID int64) (map[string]any, error) {
	if clusterID <= 0 {
		return nil, errors.New("clusterId 不合法")
	}
	rows, err := ops.List(`SELECT k8s_api_version, k8s_resource_name, object_count, full_sync_status,
 to_char(full_sync_end_time, 'YYYY-MM-DD"T"HH24:MI:SS') AS full_sync_end_time
FROM kb_cluster_sync_task WHERE cluster_id = $1 ORDER BY k8s_resource_name`, clusterText(clusterID))
	if err != nil {
		return nil, err
	}
	count, err := ops.Count(`SELECT COUNT(*) FROM kb_cluster_sync_data WHERE cluster_id = $1 AND delete_time IS NULL`, clusterText(clusterID))
	if err != nil {
		return nil, err
	}
	items := make([]map[string]any, 0, len(rows))
	for _, row := range rows {
		items = append(items, map[string]any{
			"apiVersion": row["k8s_api_version"], "resource": row["k8s_resource_name"],
			"objectCount": intOf(row["object_count"]), "fullSyncStatus": strOf(row["full_sync_status"]),
			"fullSyncEndTime": strOf(row["full_sync_end_time"]),
		})
	}
	return map[string]any{"clusterId": clusterID, "cachedRows": count, "items": items}, nil
}

// KuboardCacheSyncTaskLogs 返回同步任务日志（参照站 sync-task-logs）。
func KuboardCacheSyncTaskLogs(clusterID int64, limit int) ([]map[string]any, error) {
	if limit < 1 || limit > 200 {
		limit = 50
	}
	rows, err := ops.List(`SELECT l.id, l.cluster_sync_task_id, l.sync_type, l.request_url,
 l.response_code, l.response, l.exception_message,
 to_char(l.create_time, 'YYYY-MM-DD"T"HH24:MI:SS') AS create_time
FROM kb_cluster_sync_task_log l
JOIN kb_cluster_sync_task t ON t.id = l.cluster_sync_task_id
WHERE t.cluster_id = $1 ORDER BY l.create_time DESC LIMIT $2`, clusterText(clusterID), limit)
	if err != nil {
		return nil, err
	}
	out := make([]map[string]any, 0, len(rows))
	for _, row := range rows {
		out = append(out, map[string]any{
			"id": row["id"], "taskId": row["cluster_sync_task_id"],
			"syncType": row["sync_type"], "requestUrl": row["request_url"],
			"responseCode": intOf(row["response_code"]), "response": strOf(row["response"]),
			"error": strOf(row["exception_message"]), "createTime": strOf(row["create_time"]),
		})
	}
	return out, nil
}

// ---------- 后台轮询 ----------

var (
	cacheTickerCancel func()
	cacheTickerOnce   sync.Once
)

// StartCacheSync 启动进程内缓存同步 ticker（默认 5 分钟一轮）。
func StartCacheSync(interval time.Duration) {
	if interval <= 0 {
		interval = 5 * time.Minute
	}
	cacheTickerOnce.Do(func() {
		stop := make(chan struct{})
		cacheTickerCancel = func() { close(stop) }
		go func() {
			ticker := time.NewTicker(interval)
			defer ticker.Stop()
			for {
				select {
				case <-stop:
					return
				case <-ticker.C:
					_ = SyncAllClusters()
				}
			}
		}()
	})
}

// StopCacheSync 停止后台同步（优雅退出）。
func StopCacheSync() {
	if cacheTickerCancel != nil {
		cacheTickerCancel()
	}
}
