// Package k8s —— Kuboard V4 兼容视图的资源查询服务。
//
// 参照物为闭源镜像（digest sha256:44b8a942…），本文件按 "行为等价重写" 路线实现：
// 只复刻可观察行为（资源种类、列语义、状态口径、空态），不追求源码相似。
// 所有 K8s 访问复用 resource_client.go 的 kubeconfig/mTLS 接缝，不引入 client-go。
//
// 可见行为差异登记见 porting/kuboard-v4/differences.jsonl（C 系列）。
package k8s

import (
	"errors"
	"fmt"
	"net/http"
	"sort"
	"strings"
	"time"
)

// kuboardResourceDef 描述一个 Kuboard 资源页读哪条 K8s API、列含义是什么。
// path 中的 %s 在 namespaced 资源上替换为命名空间，在集群级资源上替换为 all-namespaces 根节点。
type kuboardResourceDef struct {
	apiGroup   string
	resource   string
	path       string
	allPath    string
	namespaced bool
	columns    []string
}

var kuboardResources = map[string]kuboardResourceDef{
	// ---- 集群管理 ----
	"nodes": {
		apiGroup: "", resource: "nodes", path: "/api/v1/nodes", allPath: "/api/v1/nodes",
		columns: []string{"Name", "Cluster", "Roles", "Status", "Scheduling", "Version", "Internal IP", "Creation Time", "Operation"},
	},
	"namespaces": {
		apiGroup: "", resource: "namespaces", path: "/api/v1/namespaces", allPath: "/api/v1/namespaces",
		columns: []string{"Name", "Cluster", "Status", "Labels", "Creation Time", "Operation"},
	},
	"limitranges": {
		apiGroup: "", resource: "limitranges", path: "/api/v1/namespaces/%s/limitranges", allPath: "/api/v1/limitranges",
		namespaced: true, columns: []string{"Name", "Cluster", "Namespace", "Creation Time", "Operation"},
	},
	"resourcequotas": {
		apiGroup: "", resource: "resourcequotas", path: "/api/v1/namespaces/%s/resourcequotas", allPath: "/api/v1/resourcequotas",
		namespaced: true, columns: []string{"Name", "Cluster", "Namespace", "Creation Time", "Operation"},
	},
	"serviceaccounts": {
		apiGroup: "", resource: "serviceaccounts", path: "/api/v1/namespaces/%s/serviceaccounts", allPath: "/api/v1/serviceaccounts",
		namespaced: true, columns: []string{"Name", "Cluster", "Namespace", "Secrets", "Image Pull Secrets", "Automount Token", "Creation Time", "Operation"},
	},
	// ---- 工作负载 ----
	"deployments": {
		apiGroup: "apps", resource: "deployments", path: "/apis/apps/v1/namespaces/%s/deployments", allPath: "/apis/apps/v1/deployments",
		namespaced: true, columns: []string{"Name", "Cluster", "Namespace", "Ready", "Strategy", "Creation Time", "Operation"},
	},
	"statefulsets": {
		apiGroup: "apps", resource: "statefulsets", path: "/apis/apps/v1/namespaces/%s/statefulsets", allPath: "/apis/apps/v1/statefulsets",
		namespaced: true, columns: []string{"Name", "Cluster", "Namespace", "Ready", "Strategy", "Creation Time", "Operation"},
	},
	"daemonsets": {
		apiGroup: "apps", resource: "daemonsets", path: "/apis/apps/v1/namespaces/%s/daemonsets", allPath: "/apis/apps/v1/daemonsets",
		namespaced: true, columns: []string{"Name", "Cluster", "Namespace", "Ready", "Strategy", "Creation Time", "Operation"},
	},
	"replicasets": {
		apiGroup: "apps", resource: "replicasets", path: "/apis/apps/v1/namespaces/%s/replicasets", allPath: "/apis/apps/v1/replicasets",
		namespaced: true, columns: []string{"Name", "Cluster", "Namespace", "Ready", "Replicas", "Creation Time", "Operation"},
	},
	"horizontalpodautoscalers": {
		apiGroup: "autoscaling", resource: "horizontalpodautoscalers",
		path: "/apis/autoscaling/v2/namespaces/%s/horizontalpodautoscalers", allPath: "/apis/autoscaling/v2/horizontalpodautoscalers",
		namespaced: true, columns: []string{"Name", "Cluster", "Namespace", "Reference", "Replicas", "Creation Time", "Operation"},
	},
	"jobs": {
		apiGroup: "batch", resource: "jobs", path: "/apis/batch/v1/namespaces/%s/jobs", allPath: "/apis/batch/v1/jobs",
		namespaced: true, columns: []string{"Name", "Cluster", "Namespace", "Completions", "Duration", "Creation Time", "Operation"},
	},
	"cronjobs": {
		apiGroup: "batch", resource: "cronjobs", path: "/apis/batch/v1/namespaces/%s/cronjobs", allPath: "/apis/batch/v1/cronjobs",
		namespaced: true, columns: []string{"Name", "Cluster", "Namespace", "Schedule", "Active Jobs", "Last Schedule", "Creation Time", "Operation"},
	},
	"pods": {
		apiGroup: "", resource: "pods", path: "/api/v1/namespaces/%s/pods", allPath: "/api/v1/pods",
		namespaced: true, columns: []string{"Name", "Cluster", "Namespace", "Ready", "Phase", "Restarts", "Creation Time", "Operation"},
	},
	// ---- 服务与网络 ----
	"services": {
		apiGroup: "", resource: "services", path: "/api/v1/namespaces/%s/services", allPath: "/api/v1/services",
		namespaced: true, columns: []string{"Name", "Cluster", "Namespace", "Type", "Cluster IP", "Ports", "Creation Time", "Operation"},
	},
	"ingresses": {
		apiGroup: "networking.k8s.io", resource: "ingresses",
		path: "/apis/networking.k8s.io/v1/namespaces/%s/ingresses", allPath: "/apis/networking.k8s.io/v1/ingresses",
		namespaced: true, columns: []string{"Name", "Cluster", "Namespace", "Ingress Address", "Paths → Backend", "Creation Time", "Operation"},
	},
	"ingressclasses": {
		apiGroup: "networking.k8s.io", resource: "ingressclasses",
		path: "/apis/networking.k8s.io/v1/ingressclasses", allPath: "/apis/networking.k8s.io/v1/ingressclasses",
		columns: []string{"Name", "Cluster", "Default Class", "Controller", "Creation Time", "Operation"},
	},
	"networkpolicies": {
		apiGroup: "networking.k8s.io", resource: "networkpolicies",
		path: "/apis/networking.k8s.io/v1/namespaces/%s/networkpolicies", allPath: "/apis/networking.k8s.io/v1/networkpolicies",
		namespaced: true, columns: []string{"Name", "Cluster", "Namespace", "Policy Types", "Pod Selector", "Ingress Rules", "Egress Rules", "Creation Time", "Operation"},
	},
	// ---- 配置与存储 ----
	"configmaps": {
		apiGroup: "", resource: "configmaps", path: "/api/v1/namespaces/%s/configmaps", allPath: "/api/v1/configmaps",
		namespaced: true, columns: []string{"Name", "Cluster", "Namespace", "Immutable", "Data Entries", "Binary", "Size", "Creation Time", "Operation"},
	},
	"secrets": {
		apiGroup: "", resource: "secrets", path: "/api/v1/namespaces/%s/secrets", allPath: "/api/v1/secrets",
		namespaced: true, columns: []string{"Name", "Cluster", "Namespace", "Type", "Immutable", "Data Entries", "Creation Time", "Operation"},
	},
	"storageclasses": {
		apiGroup: "storage.k8s.io", resource: "storageclasses",
		path: "/apis/storage.k8s.io/v1/storageclasses", allPath: "/apis/storage.k8s.io/v1/storageclasses",
		columns: []string{"Name", "Cluster", "Default Storage Class", "Provisioner", "Reclaim Policy", "Creation Time", "Operation"},
	},
	"persistentvolumes": {
		apiGroup: "", resource: "persistentvolumes", path: "/api/v1/persistentvolumes", allPath: "/api/v1/persistentvolumes",
		columns: []string{"Name", "Cluster", "Phase", "Capacity", "Storage Class", "Bound to PVC", "Creation Time", "Operation"},
	},
	"persistentvolumeclaims": {
		apiGroup: "", resource: "persistentvolumeclaims", path: "/api/v1/namespaces/%s/persistentvolumeclaims", allPath: "/api/v1/persistentvolumeclaims",
		namespaced: true, columns: []string{"Name", "Cluster", "Namespace", "Phase", "Storage Class", "Capacity", "Creation Time", "Operation"},
	},
	// ---- 集群资源 / 定制资源 ----
	"roles": {
		apiGroup: "rbac.authorization.k8s.io", resource: "roles",
		path: "/apis/rbac.authorization.k8s.io/v1/namespaces/%s/roles", allPath: "/apis/rbac.authorization.k8s.io/v1/roles",
		namespaced: true, columns: []string{"Name", "Cluster", "Namespace", "Rules", "Resource Scope", "Creation Time", "Operation"},
	},
	"rolebindings": {
		apiGroup: "rbac.authorization.k8s.io", resource: "rolebindings",
		path: "/apis/rbac.authorization.k8s.io/v1/namespaces/%s/rolebindings", allPath: "/apis/rbac.authorization.k8s.io/v1/rolebindings",
		namespaced: true, columns: []string{"Name", "Cluster", "Namespace", "Bound Role", "Subjects", "Creation Time", "Operation"},
	},
	"clusterroles": {
		apiGroup: "rbac.authorization.k8s.io", resource: "clusterroles",
		path: "/apis/rbac.authorization.k8s.io/v1/clusterroles", allPath: "/apis/rbac.authorization.k8s.io/v1/clusterroles",
		columns: []string{"Name", "Cluster", "Rules", "Resource Scope", "Creation Time", "Operation"},
	},
	"clusterrolebindings": {
		apiGroup: "rbac.authorization.k8s.io", resource: "clusterrolebindings",
		path: "/apis/rbac.authorization.k8s.io/v1/clusterrolebindings", allPath: "/apis/rbac.authorization.k8s.io/v1/clusterrolebindings",
		columns: []string{"Name", "Cluster", "Bound Role", "Subjects", "Creation Time", "Operation"},
	},
	"customresourcedefinitions": {
		apiGroup: "apiextensions.k8s.io", resource: "customresourcedefinitions",
		path: "/apis/apiextensions.k8s.io/v1/customresourcedefinitions", allPath: "/apis/apiextensions.k8s.io/v1/customresourcedefinitions",
		columns: []string{"Name", "Cluster", "API Group", "Kind", "Scope", "Creation Time", "Operation"},
	},
	// ---- Gateway API（参照站「服务与网络 → 网关」8 项）----
	"gatewayclasses": {
		apiGroup: "gateway.networking.k8s.io", resource: "gatewayclasses",
		path: "/apis/gateway.networking.k8s.io/v1/gatewayclasses", allPath: "/apis/gateway.networking.k8s.io/v1/gatewayclasses",
		columns: []string{"Name", "Cluster", "Controller", "Description", "Creation Time", "Operation"},
	},
	"gateways": {
		apiGroup: "gateway.networking.k8s.io", resource: "gateways",
		path: "/apis/gateway.networking.k8s.io/v1/namespaces/%s/gateways", allPath: "/apis/gateway.networking.k8s.io/v1/gateways",
		namespaced: true, columns: []string{"Name", "Cluster", "Namespace", "Gateway Class", "Listeners", "Addresses", "Creation Time", "Operation"},
	},
	"httproutes": {
		apiGroup: "gateway.networking.k8s.io", resource: "httproutes",
		path: "/apis/gateway.networking.k8s.io/v1/namespaces/%s/httproutes", allPath: "/apis/gateway.networking.k8s.io/v1/httproutes",
		namespaced: true, columns: []string{"Name", "Cluster", "Namespace", "Hostnames", "Parent Refs", "Rules", "Creation Time", "Operation"},
	},
	"tlsroutes": {
		apiGroup: "gateway.networking.k8s.io", resource: "tlsroutes",
		path: "/apis/gateway.networking.k8s.io/v1alpha2/namespaces/%s/tlsroutes", allPath: "/apis/gateway.networking.k8s.io/v1alpha2/tlsroutes",
		namespaced: true, columns: []string{"Name", "Cluster", "Namespace", "Hostnames", "Parent Refs", "Rules", "Creation Time", "Operation"},
	},
	"tcproutes": {
		apiGroup: "gateway.networking.k8s.io", resource: "tcproutes",
		path: "/apis/gateway.networking.k8s.io/v1alpha2/namespaces/%s/tcproutes", allPath: "/apis/gateway.networking.k8s.io/v1alpha2/tcproutes",
		namespaced: true, columns: []string{"Name", "Cluster", "Namespace", "Parent Refs", "Rules", "Creation Time", "Operation"},
	},
	"udproutes": {
		apiGroup: "gateway.networking.k8s.io", resource: "udproutes",
		path: "/apis/gateway.networking.k8s.io/v1alpha2/namespaces/%s/udproutes", allPath: "/apis/gateway.networking.k8s.io/v1alpha2/udproutes",
		namespaced: true, columns: []string{"Name", "Cluster", "Namespace", "Parent Refs", "Rules", "Creation Time", "Operation"},
	},
	"grpcroutes": {
		apiGroup: "gateway.networking.k8s.io", resource: "grpcroutes",
		path: "/apis/gateway.networking.k8s.io/v1/namespaces/%s/grpcroutes", allPath: "/apis/gateway.networking.k8s.io/v1/grpcroutes",
		namespaced: true, columns: []string{"Name", "Cluster", "Namespace", "Hostnames", "Parent Refs", "Rules", "Creation Time", "Operation"},
	},
	"referencegrants": {
		apiGroup: "gateway.networking.k8s.io", resource: "referencegrants",
		path: "/apis/gateway.networking.k8s.io/v1beta1/namespaces/%s/referencegrants", allPath: "/apis/gateway.networking.k8s.io/v1beta1/referencegrants",
		namespaced: true, columns: []string{"Name", "Cluster", "Namespace", "From", "To", "Creation Time", "Operation"},
	},
	// ---- 运维与可观测 ----
	"events": {
		apiGroup: "", resource: "events", path: "/api/v1/namespaces/%s/events", allPath: "/api/v1/events",
		namespaced: true, columns: []string{"Name", "Cluster", "Namespace", "Type", "Target Object", "Reason", "Count", "Creation Time", "Is Alive", "Dead Time", "Operation"},
	},
}

// KuboardResourceDefs 返回当前已实现的资源种类（供 API 自检与前端菜单生成）。
func KuboardResourceDefs() map[string][]string {
	out := make(map[string][]string, len(kuboardResources))
	for name, def := range kuboardResources {
		out[name] = def.columns
	}
	return out
}

// kuboardPath 计算实际请求路径。集群级资源忽略 namespace。
func kuboardPath(def kuboardResourceDef, namespace string) string {
	if !def.namespaced || strings.TrimSpace(namespace) == "" {
		return def.allPath
	}
	return fmt.Sprintf(def.path, namespace)
}

// kuboardReady 读取 Ready/Phase 口径；Kuboard 对条件型资源显示 Ready/NotReady，
// 对 Pod 显示 Phase，对无状态字段的资源回退为 "-"。
func kuboardReady(obj map[string]any, resource string) string {
	status := jmap(obj["status"])
	if resource == "pods" || resource == "persistentvolumes" || resource == "persistentvolumeclaims" || resource == "namespaces" {
		if phase := jstr(status, "phase"); phase != "" {
			return phase
		}
	}
	if resource == "jobs" || resource == "cronjobs" {
		if success := jnum(status, "succeeded"); success > 0 {
			return "Complete"
		}
		if failed := jnum(status, "failed"); failed > 0 {
			return "Failed"
		}
	}
	for _, raw := range jarr(status, "conditions") {
		c := jmap(raw)
		if jstr(c, "type") == "Ready" && jstr(c, "status") == "True" {
			return "Ready"
		}
	}
	if resource == "customresourcedefinitions" {
		for _, raw := range jarr(status, "conditions") {
			if jstr(jmap(raw), "type") == "Established" && jstr(jmap(raw), "status") == "True" {
				return "Ready"
			}
		}
		return "NotReady"
	}
	return "NotReady"
}

func kuboardImageTag(obj map[string]any) string {
	containers := make([]string, 0)
	spec := jmap(jmap(obj["spec"])["template"])
	for _, raw := range jarr(jmap(spec["spec"]), "containers") {
		c := jmap(raw)
		if image := jstr(c, "image"); image != "" {
			parts := strings.Split(image, ":")
			if len(parts) > 1 {
				containers = append(containers, parts[len(parts)-1])
			} else {
				containers = append(containers, "latest")
			}
		}
	}
	return strings.Join(containers, ", ")
}

func kuboardReadyCount(obj map[string]any) string {
	status, spec := jmap(obj["status"]), jmap(obj["spec"])
	desired := jnum(spec, "replicas")
	ready := jnum(status, "readyReplicas")
	if jnum(status, "updatedReplicas") > 0 && ready == 0 {
		ready = jnum(status, "availableReplicas")
	}
	if ready == 0 {
		ready = jnum(status, "numberReady")
	}
	if desired == 0 {
		desired = jnum(status, "desiredNumberScheduled")
	}
	return fmt.Sprintf("%d/%d", ready, desired)
}

func kuboardPorts(obj map[string]any) string {
	ports := make([]string, 0)
	for _, raw := range jarr(jmap(obj["spec"]), "ports") {
		p := jmap(raw)
		ports = append(ports, fmt.Sprintf("%v/%s", jnum(p, "port"), jstr(p, "protocol")))
	}
	return strings.Join(ports, ", ")
}

func kuboardIngress(obj map[string]any) (string, string) {
	status, spec := jmap(obj["status"]), jmap(obj["spec"])
	hosts, paths := make([]string, 0), make([]string, 0)
	// K8s status.loadBalancer 是单个对象（不是数组）；Kuboard 表格取其中的 ingress 地址。
	lb := jmap(status["loadBalancer"])
	for _, raw := range jarr(lb, "ingress") {
		item := jmap(raw)
		if h := jstr(item, "hostname"); h != "" {
			hosts = append(hosts, h)
		}
		if ip := jstr(item, "ip"); ip != "" {
			hosts = append(hosts, ip)
		}
	}
	for _, raw := range jarr(spec, "rules") {
		rule := jmap(raw)
		for _, rawPath := range jarr(jmap(rule["http"]), "paths") {
			path := jmap(rawPath)
			backend := jmap(path["backend"])
			service := jmap(backend["service"])
			paths = append(paths, fmt.Sprintf("%s → %s/%v", jstr(path, "path"),
				jstr(service, "name"), jnum(jmap(service["port"]), "number")))
		}
	}
	return strings.Join(hosts, ", "), strings.Join(paths, ", ")
}

// kuboardSummary 计算 Kuboard 表格里"摘要/规格"列的展示值。
func kuboardSummary(obj map[string]any, resource string) string {
	meta, spec, status := jmap(obj["metadata"]), jmap(obj["spec"]), jmap(obj["status"])
	switch resource {
	case "nodes":
		roles := make([]string, 0)
		labels := jmap(meta["labels"])
		for k := range labels {
			if strings.HasPrefix(k, "node-role.kubernetes.io/") {
				roles = append(roles, strings.TrimPrefix(k, "node-role.kubernetes.io/"))
			}
		}
		sort.Strings(roles)
		if len(roles) == 0 {
			roles = append(roles, "worker")
		}
		return strings.Join(roles, ",")
	case "namespaces":
		return fmt.Sprintf("%d 个标签", len(jmap(meta["labels"])))
	case "deployments", "statefulsets", "daemonsets":
		return jstr(jmap(spec["strategy"]), "type")
	case "jobs", "cronjobs":
		if resource == "cronjobs" {
			return jstr(spec, "schedule")
		}
		return fmt.Sprintf("%d/%d", jnum(status, "succeeded"), jnum(spec, "completions"))
	case "pods":
		restarts := int64(0)
		for _, raw := range jarr(status, "containerStatuses") {
			restarts += jnum(jmap(raw), "restartCount")
		}
		return fmt.Sprintf("%d", restarts)
	case "services":
		return fmt.Sprintf("%s / %s", jstr(spec, "type"), kuboardPorts(obj))
	case "configmaps":
		data, binary := len(jmap(obj["data"])), len(jmap(obj["binaryData"]))
		return fmt.Sprintf("%d / %d", data, binary)
	case "secrets":
		return fmt.Sprintf("%s / %d", fmt.Sprint(obj["type"]), len(jmap(obj["data"])))
	case "persistentvolumes", "persistentvolumeclaims":
		capacity := jstr(jmap(spec["capacity"]), "storage")
		class := jstr(spec, "storageClassName")
		if resource == "persistentvolumes" {
			class = jstr(spec, "storageClassName")
		}
		return fmt.Sprintf("%s / %s", capacity, class)
	case "events":
		return fmt.Sprintf("%s/%s", jstr(jmap(obj["involvedObject"]), "kind"), jstr(jmap(obj["involvedObject"]), "name"))
	case "horizontalpodautoscalers":
		return fmt.Sprintf("%s/%s %d-%d", jstr(jmap(spec["scaleTargetRef"]), "kind"),
			jstr(jmap(spec["scaleTargetRef"]), "name"), jnum(spec, "minReplicas"), jnum(spec, "maxReplicas"))
	case "customresourcedefinitions":
		names := jmap(spec["names"])
		return fmt.Sprintf("%s.%s / %s / %s", jstr(names, "plural"), jstr(spec, "group"),
			jstr(names, "kind"), jstr(spec, "scope"))
	case "gatewayclasses":
		for _, raw := range jarr(spec, "parametersRef") {
			_ = raw
		}
		return "-"
	case "gateways":
		return jstr(spec, "gatewayClassName")
	case "httproutes", "tlsroutes", "grpcroutes":
		return fmt.Sprintf("%d / %d", len(jarr(spec, "hostnames")), len(jarr(spec, "rules")))
	case "tcproutes", "udproutes":
		return fmt.Sprintf("%d", len(jarr(spec, "rules")))
	case "referencegrants":
		return fmt.Sprintf("%d / %d", len(jarr(spec, "from")), len(jarr(spec, "to")))
	}
	return "-"
}

// kuboardRow 把 K8s 原生对象收敛成 Kuboard 表格行。
func kuboardRow(obj map[string]any, def kuboardResourceDef, clusterID int64) map[string]any {
	meta, spec, status := jmap(obj["metadata"]), jmap(obj["spec"]), jmap(obj["status"])
	_ = spec
	_ = status
	name := jstr(meta, "name")
	ns := jstr(meta, "namespace")
	labels := jmap(meta["labels"])
	created := jstr(meta, "creationTimestamp")
	if t, err := time.Parse(time.RFC3339, created); err == nil {
		created = t.Local().Format("2006-01-02 15:04:05")
	}
	summary := kuboardSummary(obj, def.resource)
	extra := map[string]any{}
	if def.resource == "ingresses" {
		address, backend := kuboardIngress(obj)
		extra["ingress_address"], extra["ingress_backend"] = address, backend
	}
	if def.resource == "persistentvolumes" {
		claim := jmap(jmap(obj["spec"])["claimRef"])
		extra["bound_to_pvc"] = fmt.Sprintf("%s/%s", jstr(claim, "namespace"), jstr(claim, "name"))
	}
	if def.resource == "events" {
		extra["reason"] = jstr(obj, "reason")
		extra["count"] = jnum(obj, "count")
		extra["type"] = jstr(obj, "type")
	}
	if def.resource == "jobs" || def.resource == "cronjobs" {
		start := jstr(jmap(obj["status"]), "startTime")
		if start != "" {
			if t, err := time.Parse(time.RFC3339, start); err == nil {
				extra["last_schedule"] = t.Local().Format("2006-01-02 15:04:05")
			}
		}
	}
	if def.resource == "nodes" {
		info := jmap(jmap(obj["status"])["nodeInfo"])
		extra["version"] = jstr(info, "kubeletVersion")
		for _, raw := range jarr(jmap(obj["status"]), "addresses") {
			a := jmap(raw)
			if jstr(a, "type") == "InternalIP" {
				extra["internal_ip"] = jstr(a, "address")
			}
		}
	}
	if def.resource == "roles" || def.resource == "clusterroles" {
		extra["rules"] = len(jarr(obj, "rules"))
	}
	if def.resource == "customresourcedefinitions" {
		parts := strings.SplitN(summary, " / ", 3)
		extra["api_group"], extra["kind"] = "", ""
		if len(parts) == 3 {
			extra["api_group"], extra["kind"] = parts[0], parts[1]
		}
	}
	if def.resource == "serviceaccounts" {
		secrets := make([]string, 0)
		for _, raw := range jarr(obj, "secrets") {
			secrets = append(secrets, jstr(jmap(raw), "name"))
		}
		extra["image_pull_secrets"] = strings.Join(secrets, ", ")
		extra["automount_token"] = "-"
		if v, ok := obj["automountServiceAccountToken"]; ok {
			extra["automount_token"] = fmt.Sprint(v)
		}
	}
	if def.resource == "ingressclasses" {
		extra["default_class"] = "-"
		annotations := jmap(meta["annotations"])
		if v := annotations["ingressclass.kubernetes.io/is-default-class"]; v != nil {
			extra["default_class"] = fmt.Sprint(v)
		}
	}
	if def.resource == "networkpolicies" {
		extra["pod_selector"] = fmt.Sprint(jmap(spec["podSelector"]))
		extra["ingress_rules"] = len(jarr(spec, "ingress"))
		extra["egress_rules"] = len(jarr(spec, "egress"))
	}
	if def.resource == "roles" || def.resource == "clusterroles" {
		extra["bound_role"] = name
		extra["resource_scope"] = "namespaced"
		if def.resource == "clusterroles" {
			extra["resource_scope"] = "cluster"
		}
	}
	if def.resource == "rolebindings" || def.resource == "clusterrolebindings" {
		extra["bound_role"] = jstr(jmap(obj["roleRef"]), "name")
	}
	if def.resource == "deployments" || def.resource == "statefulsets" || def.resource == "daemonsets" {
		extra["image_tag"] = kuboardImageTag(obj)
	}
	if def.resource == "gatewayclasses" {
		extra["controller"] = jstr(spec, "controllerName")
		extra["description"] = "-"
	}
	if def.resource == "gateways" {
		extra["gateway_class"] = jstr(spec, "gatewayClassName")
		listeners := make([]string, 0)
		for _, raw := range jarr(spec, "listeners") {
			l := jmap(raw)
			listeners = append(listeners, fmt.Sprintf("%s:%v/%s", jstr(l, "name"), jnum(l, "port"), jstr(l, "protocol")))
		}
		extra["listeners"] = strings.Join(listeners, ", ")
		addresses := make([]string, 0)
		for _, raw := range jarr(status, "addresses") {
			a := jmap(raw)
			addresses = append(addresses, jstr(a, "value"))
		}
		extra["addresses"] = strings.Join(addresses, ", ")
	}
	if strings.HasSuffix(def.resource, "routes") {
		hosts := make([]string, 0)
		for _, h := range jarr(spec, "hostnames") {
			hosts = append(hosts, fmt.Sprint(h))
		}
		extra["hostnames"] = strings.Join(hosts, ", ")
		parents := make([]string, 0)
		for _, raw := range jarr(spec, "parentRefs") {
			p := jmap(raw)
			parents = append(parents, fmt.Sprintf("%s/%s", jstr(p, "kind"), jstr(p, "name")))
		}
		extra["parent_refs"] = strings.Join(parents, ", ")
		extra["rules"] = len(jarr(spec, "rules"))
	}
	if def.resource == "referencegrants" {
		from, to := make([]string, 0), make([]string, 0)
		for _, raw := range jarr(spec, "from") {
			from = append(from, fmt.Sprint(jmap(raw)["namespace"]))
		}
		for _, raw := range jarr(spec, "to") {
			t := jmap(raw)
			to = append(to, fmt.Sprintf("%s/%s", jstr(t, "kind"), jstr(t, "name")))
		}
		extra["from"], extra["to"] = strings.Join(from, ", "), strings.Join(to, ", ")
	}
	row := map[string]any{
		"name": name, "namespace": ns, "cluster": clusterID, "uid": jstr(meta, "uid"),
		"api_version": jstr(jmap(obj), "apiVersion"), "kind": jstr(jmap(obj), "kind"),
		"creation_timestamp": created, "status": kuboardReady(obj, def.resource),
		"summary": summary, "labels": labels, "resource": def.resource,
	}
	if def.resource == "deployments" || def.resource == "statefulsets" || def.resource == "daemonsets" {
		row["ready"] = kuboardReadyCount(obj)
	}
	for k, v := range extra {
		row[k] = v
	}
	return row
}

// KuboardResourceList 是兼容视图的统一入口。分页口径：page 从 1 起、每页 10 条，
// 与 Kuboard 的 cluster 接口一致；q 对名称做不区分大小写包含匹配。
func KuboardResourceList(q ResourceQuery) (map[string]any, error) {
	def, ok := kuboardResources[strings.ToLower(strings.TrimSpace(q.Resource))]
	if !ok {
		return nil, fmt.Errorf("未知的资源类别：%s", q.Resource)
	}
	var rows []map[string]any
	var err error
	if q.Cached {
		// T002：从 kb_cluster_sync_data 持久化缓存读取，不直连 K8s API。
		rows, err = KuboardCachedObjects(q.ClusterID, q.Resource, q.Namespace)
	} else {
		var r *k8sREST
		r, err = newK8sRESTForCluster(q.ClusterID)
		if err != nil {
			return nil, err
		}
		rows, err = r.list(kuboardPath(def, q.Namespace))
	}
	if err != nil {
		// 参照集群未安装可选 CRD（如 Gateway API）时仍返回该资源的空表结构，
		// 让兼容视图保持与参照站一致的列语义，而不是回退到通用默认列。
		var apiErr *K8sAPIError
		if errors.As(err, &apiErr) && apiErr.Status == 404 {
			rows = []map[string]any{}
		} else {
			return nil, err
		}
	}
	items := make([]map[string]any, 0, len(rows))
	needle := strings.ToLower(strings.TrimSpace(q.Q))
	for _, obj := range rows {
		row := kuboardRow(obj, def, q.ClusterID)
		if needle != "" && !strings.Contains(strings.ToLower(jstr(row, "name")), needle) {
			continue
		}
		if q.Kind != "" && jstr(row, "kind") != q.Kind {
			continue
		}
		items = append(items, row)
	}
	sort.SliceStable(items, func(i, j int) bool {
		if jstr(items[i], "namespace") != jstr(items[j], "namespace") {
			return jstr(items[i], "namespace") < jstr(items[j], "namespace")
		}
		return jstr(items[i], "name") < jstr(items[j], "name")
	})
	page, size := q.Page, 10
	if page < 1 {
		page = 1
	}
	total := len(items)
	start := (page - 1) * size
	if start > total {
		start = total
	}
	end := start + size
	if end > total {
		end = total
	}
	return map[string]any{
		"items": items[start:end], "total": total, "page": page, "pageSize": size,
		"resource": def.resource, "apiGroup": def.apiGroup, "columns": def.columns,
	}, nil
}

// kuboardObjectPath 按兼容资源定义定位单个对象。name/namespace 做路径注入防护。
func kuboardObjectPath(resource, namespace, name string) (string, kuboardResourceDef, error) {
	def, ok := kuboardResources[strings.ToLower(strings.TrimSpace(resource))]
	if !ok {
		return "", def, fmt.Errorf("未知的资源类别：%s", resource)
	}
	if strings.TrimSpace(name) == "" || strings.ContainsAny(name, "/?") {
		return "", def, errors.New("资源名称不合法")
	}
	if strings.ContainsAny(namespace, "/?") {
		return "", def, errors.New("命名空间不合法")
	}
	return kuboardPath(def, namespace) + "/" + name, def, nil
}

// KuboardResourceItem 返回 K8s 原生对象，供兼容视图 Details/Edit 使用。
func KuboardResourceItem(clusterID int64, resource, namespace, name string) (map[string]any, error) {
	path, _, err := kuboardObjectPath(resource, namespace, name)
	if err != nil {
		return nil, err
	}
	r, err := newK8sRESTForCluster(clusterID)
	if err != nil {
		return nil, err
	}
	var obj map[string]any
	if err := r.do(http.MethodGet, path, nil, &obj); err != nil {
		return nil, err
	}
	return obj, nil
}

// KuboardResourcePatch 对单个对象打 JSON Merge Patch，保留 K8s 原生字段语义。
func KuboardResourcePatch(clusterID int64, resource, namespace, name string, patch map[string]any) (map[string]any, error) {
	path, _, err := kuboardObjectPath(resource, namespace, name)
	if err != nil {
		return nil, err
	}
	if len(patch) == 0 {
		return nil, errors.New("补丁内容为空")
	}
	r, err := newK8sRESTForCluster(clusterID)
	if err != nil {
		return nil, err
	}
	var out map[string]any
	if err := r.do(http.MethodPatch, path, patch, &out); err != nil {
		return nil, err
	}
	return out, nil
}
