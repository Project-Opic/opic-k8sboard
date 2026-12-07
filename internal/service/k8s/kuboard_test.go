package k8s

import (
	"strings"
	"testing"
)

// 线路形状测试：列集合逐字对齐 Kuboard V4 v4.3.7.2 浏览器实抓表头。
func TestKuboardResourceColumns(t *testing.T) {
	cases := map[string][]string{
		"nodes":       {"Name", "Cluster", "Roles", "Status", "Scheduling", "Version", "Internal IP", "Creation Time", "Operation"},
		"pods":        {"Name", "Cluster", "Namespace", "Ready", "Phase", "Restarts", "Creation Time", "Operation"},
		"deployments": {"Name", "Cluster", "Namespace", "Ready", "Strategy", "Creation Time", "Operation"},
		"services":    {"Name", "Cluster", "Namespace", "Type", "Cluster IP", "Ports", "Creation Time", "Operation"},
		"configmaps":  {"Name", "Cluster", "Namespace", "Immutable", "Data Entries", "Binary", "Size", "Creation Time", "Operation"},
		"events":      {"Name", "Cluster", "Namespace", "Type", "Target Object", "Reason", "Count", "Creation Time", "Is Alive", "Dead Time", "Operation"},
	}
	defs := KuboardResourceDefs()
	for resource, want := range cases {
		got := defs[resource]
		if len(got) != len(want) {
			t.Fatalf("%s columns len = %d, want %d (%v)", resource, len(got), len(want), got)
		}
		for i := range want {
			if got[i] != want[i] {
				t.Fatalf("%s columns[%d] = %q, want %q", resource, i, got[i], want[i])
			}
		}
	}
	if len(defs) < 35 {
		t.Fatalf("resource coverage = %d, want >= 35", len(defs))
	}
	for _, resource := range []string{
		"limitranges", "resourcequotas", "serviceaccounts", "ingressclasses",
		"networkpolicies", "rolebindings", "clusterroles", "clusterrolebindings",
		"gatewayclasses", "gateways", "httproutes", "tlsroutes", "tcproutes",
		"udproutes", "grpcroutes", "referencegrants", "customresourcedefinitions",
	} {
		if len(defs[resource]) == 0 {
			t.Fatalf("missing resource definition: %s", resource)
		}
	}
	if got := defs["serviceaccounts"]; len(got) != 8 || got[4] != "Image Pull Secrets" || got[5] != "Automount Token" {
		t.Fatalf("serviceaccounts columns = %v", got)
	}
	if got := defs["gateways"]; len(got) != 8 || got[3] != "Gateway Class" || got[4] != "Listeners" {
		t.Fatalf("gateways columns = %v", got)
	}
}

func TestKuboardPath(t *testing.T) {
	cases := []struct {
		resource  string
		namespace string
		want      string
	}{
		{"pods", "", "/api/v1/pods"},
		{"pods", "argocd", "/api/v1/namespaces/argocd/pods"},
		{"deployments", "kube-system", "/apis/apps/v1/namespaces/kube-system/deployments"},
		{"nodes", "ignored", "/api/v1/nodes"},
		{"customresourcedefinitions", "", "/apis/apiextensions.k8s.io/v1/customresourcedefinitions"},
	}
	for _, c := range cases {
		got := kuboardPath(kuboardResources[c.resource], c.namespace)
		if got != c.want {
			t.Fatalf("%s/%s path = %q, want %q", c.resource, c.namespace, got, c.want)
		}
	}
}

func TestKuboardReadyAndRow(t *testing.T) {
	pod := map[string]any{
		"apiVersion": "v1", "kind": "Pod",
		"metadata": map[string]any{"name": "web-0", "namespace": "default", "uid": "u-1", "creationTimestamp": "2026-12-07T01:02:03Z", "labels": map[string]any{"app": "web"}},
		"status": map[string]any{
			"phase":             "Running",
			"containerStatuses": []any{map[string]any{"restartCount": float64(2)}},
		},
	}
	if got := kuboardReady(pod, "pods"); got != "Running" {
		t.Fatalf("pod phase = %q, want Running", got)
	}
	row := kuboardRow(pod, kuboardResources["pods"], 3)
	if row["name"] != "web-0" || row["namespace"] != "default" || row["status"] != "Running" {
		t.Fatalf("unexpected row: %v", row)
	}
	if row["summary"] != "2" {
		t.Fatalf("pod restarts = %v, want 2", row["summary"])
	}
	if row["cluster"] != int64(3) {
		t.Fatalf("cluster = %v, want 3", row["cluster"])
	}

	node := map[string]any{
		"kind":     "Node",
		"metadata": map[string]any{"name": "node-01", "labels": map[string]any{"node-role.kubernetes.io/control-plane": ""}},
		"status": map[string]any{
			"conditions": []any{map[string]any{"type": "Ready", "status": "True"}},
			"nodeInfo":   map[string]any{"kubeletVersion": "v1.35.4"},
			"addresses":  []any{map[string]any{"type": "InternalIP", "address": "192.168.10.2"}},
		},
	}
	if got := kuboardReady(node, "nodes"); got != "Ready" {
		t.Fatalf("node ready = %q, want Ready", got)
	}
	nodeRow := kuboardRow(node, kuboardResources["nodes"], 3)
	if nodeRow["internal_ip"] != "192.168.10.2" || nodeRow["version"] != "v1.35.4" {
		t.Fatalf("node extra fields = %v", nodeRow)
	}
	if got := kuboardSummary(node, "nodes"); !strings.Contains(got, "control-plane") {
		t.Fatalf("node roles = %q, want control-plane", got)
	}
}

func TestKuboardIngressAndCapacity(t *testing.T) {
	ingress := map[string]any{
		"spec": map[string]any{
			"rules": []any{map[string]any{"http": map[string]any{"paths": []any{
				map[string]any{"path": "/", "backend": map[string]any{"service": map[string]any{"name": "web", "port": map[string]any{"number": float64(80)}}}},
			}}}},
		},
		"status": map[string]any{"loadBalancer": map[string]any{"ingress": []any{map[string]any{"ip": "1.2.3.4"}}}},
	}
	address, backend := kuboardIngress(ingress)
	if address != "1.2.3.4" || !strings.Contains(backend, "web/80") {
		t.Fatalf("ingress = %q / %q", address, backend)
	}

	pv := map[string]any{
		"spec": map[string]any{
			"capacity":         map[string]any{"storage": "100Gi"},
			"storageClassName": "local",
			"claimRef":         map[string]any{"namespace": "default", "name": "data-0"},
		},
		"status": map[string]any{"phase": "Bound"},
	}
	row := kuboardRow(pv, kuboardResources["persistentvolumes"], 1)
	if row["bound_to_pvc"] != "default/data-0" {
		t.Fatalf("bound_to_pvc = %v", row["bound_to_pvc"])
	}
	if !strings.Contains(row["summary"].(string), "100Gi") {
		t.Fatalf("capacity summary = %v", row["summary"])
	}
}
