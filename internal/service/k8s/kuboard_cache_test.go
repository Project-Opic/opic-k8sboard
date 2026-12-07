package k8s

import (
	"strings"
	"testing"
)

// 33 项同步清单与参照站 cache-resources 对齐（顺序与 syncType 逐项一致）。
func TestKuboardCacheDefs(t *testing.T) {
	defs := KuboardCacheDefs()
	if len(defs) != 33 {
		t.Fatalf("cache defs = %d, want 33", len(defs))
	}
	if defs[0].Resource != "pods" || defs[0].SyncType != "watch" {
		t.Fatalf("first = %+v", defs[0])
	}
	if defs[32].Resource != "podschedulingreadiness" || defs[32].SyncType != "watch" {
		t.Fatalf("last = %+v", defs[32])
	}
	for _, d := range defs {
		if !strings.HasPrefix(d.Path, "/api/") && !strings.HasPrefix(d.Path, "/apis/") {
			t.Fatalf("bad path for %s: %s", d.Resource, d.Path)
		}
		if d.SyncType != "watch" && d.SyncType != "polling" {
			t.Fatalf("bad syncType for %s: %s", d.Resource, d.SyncType)
		}
	}
	// 返回副本不可污染内部清单。
	defs[0].Resource = "tampered"
	if KuboardCacheDefs()[0].Resource != "pods" {
		t.Fatal("KuboardCacheDefs leaked internal slice")
	}
}

func TestCacheRecordFromObject(t *testing.T) {
	pod := map[string]any{
		"apiVersion": "v1", "kind": "Pod",
		"metadata": map[string]any{
			"name": "web-0", "namespace": "default", "uid": "u-1",
			"resourceVersion": "12345", "creationTimestamp": "2026-12-07T01:02:03Z",
			"ownerReferences": []any{map[string]any{"uid": "owner-1"}},
		},
		"spec": map[string]any{
			"nodeName": "node-01",
			"containers": []any{map[string]any{"resources": map[string]any{
				"requests": map[string]any{"cpu": "250m", "memory": "128Mi"},
			}}},
		},
	}
	def := kuboardCacheDefs[0]
	rec := cacheRecordFromObject(pod, def, 7, "batch-1")
	if rec.ID != "7-u-1" || rec.ClusterID != "7" || rec.UID != "u-1" {
		t.Fatalf("identity fields = %+v", rec)
	}
	if rec.Resource != "pods" || rec.Kind != "Pod" || rec.Name != "web-0" || rec.Namespace != "default" {
		t.Fatalf("resource fields = %+v", rec)
	}
	if rec.NSKey != "7/default" || rec.Owner1 != "owner-1" || rec.Owner2 != "" {
		t.Fatalf("owner/ns fields = %+v", rec)
	}
	if rec.CPUMilli != 250 || rec.MemoryByte != 128<<20 {
		t.Fatalf("request = %d/%d", rec.CPUMilli, rec.MemoryByte)
	}
	if rec.RVNum != int64(12345) || rec.Creation == nil {
		t.Fatalf("rv/creation = %v/%v", rec.RVNum, rec.Creation)
	}
	if rec.Column1 != "node-01" {
		t.Fatalf("column1 = %s", rec.Column1)
	}
	if !strings.Contains(rec.Content, `"web-0"`) {
		t.Fatalf("content = %s", rec.Content)
	}
}

func TestPodRequestInitAndOverhead(t *testing.T) {
	spec := map[string]any{
		"containers": []any{map[string]any{"resources": map[string]any{
			"requests": map[string]any{"cpu": "100m", "memory": "64Mi"},
		}}},
		"initContainers": []any{map[string]any{"resources": map[string]any{
			"requests": map[string]any{"cpu": "500m", "memory": "1Gi"},
		}}},
		"overhead": map[string]any{"cpu": "50m", "memory": "10Mi"},
	}
	cpu, mem := podRequest(spec)
	if cpu != 550 || mem != (1<<30)+(10<<20) {
		t.Fatalf("pod request = %d/%d", cpu, mem)
	}
}

func TestAPIVersionFromPath(t *testing.T) {
	cases := map[string]string{
		"/api/v1/pods":                          "v1",
		"/apis/apps/v1/deployments":             "apps/v1",
		"/apis/gateway.networking.k8s.io/v1/gateways": "gateway.networking.k8s.io/v1",
	}
	for path, want := range cases {
		if got := apiVersionFromPath(path); got != want {
			t.Fatalf("apiVersionFromPath(%q) = %q, want %q", path, got, want)
		}
	}
}

func TestCacheTaskAndRowIDs(t *testing.T) {
	def := kuboardCacheDefs[4] // apps/v1 deployments
	if got := cacheTaskID(3, def); got != "3:v1:deployments" {
		t.Fatalf("task id = %s", got)
	}
	if got := cacheRowID(3, "uid-x"); got != "3-uid-x" {
		t.Fatalf("row id = %s", got)
	}
}
