package k8s

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

// TestNsPathWithGroup 覆盖 BUG-K8S-01：core/v1 与命名组在 namespaced / all-namespaces 下的路径。
func TestNsPathWithGroup(t *testing.T) {
	cases := []struct {
		name       string
		group      string
		namespace  string
		namespaced string
		all        string
		want       string
	}{
		{"core-ns", "", "3fs", "/pods", "/api/v1/pods", "/api/v1/namespaces/3fs/pods"},
		{"core-all", "", "", "/pods", "/api/v1/pods", "/api/v1/pods"},
		{"apps-ns", "/apis/apps/v1", "3fs", "/deployments", "/deployments", "/apis/apps/v1/namespaces/3fs/deployments"},
		{"apps-all", "/apis/apps/v1", "", "/deployments", "/deployments", "/apis/apps/v1/deployments"},
		{"networking-ns", "/apis/networking.k8s.io/v1", "3fs", "/ingresses", "/ingresses", "/apis/networking.k8s.io/v1/namespaces/3fs/ingresses"},
		{"networking-all", "/apis/networking.k8s.io/v1", "", "/ingresses", "/ingresses", "/apis/networking.k8s.io/v1/ingresses"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := nsPath(tc.group, tc.namespace, tc.namespaced, tc.all); got != tc.want {
				t.Fatalf("nsPath(%q,%q,%q,%q)=%q, want %q", tc.group, tc.namespace, tc.namespaced, tc.all, got, tc.want)
			}
		})
	}
}

// TestResourceCreateAndPatchContentType 覆盖 BUG-K8S-02 与 BUG-K8S-03。
func TestResourceCreateAndPatchContentType(t *testing.T) {
	var gotPath, gotMethod, gotCT string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath, gotMethod, gotCT = r.URL.Path, r.Method, r.Header.Get("Content-Type")
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"apiVersion": "v1", "kind": "ConfigMap",
			"metadata": map[string]any{"name": "cm1", "namespace": "default"},
		})
	}))
	defer srv.Close()

	r := &k8sREST{server: srv.URL, client: srv.Client()}

	// 直接验证 core/v1 创建路径与 PATCH Content-Type（经由与 ResourceCreate/ResourcePatch 相同的底层调用）。
	path := resourceCreatePath(kindPaths["ConfigMap"], "default")
	if path != "/api/v1/namespaces/default/configmaps" {
		t.Fatalf("core/v1 create path = %q, want /api/v1/namespaces/default/configmaps", path)
	}
	if err := r.do(http.MethodPost, path, map[string]any{"kind": "ConfigMap"}, &map[string]any{}); err != nil {
		t.Fatalf("create: %v", err)
	}
	if depPath := resourceCreatePath(kindPaths["Deployment"], "default"); depPath != "/apis/apps/v1/namespaces/default/deployments" {
		t.Fatalf("apps/v1 create path = %q", depPath)
	}
	if gotMethod != http.MethodPost || gotPath != "/api/v1/namespaces/default/configmaps" {
		t.Fatalf("got %s %s", gotMethod, gotPath)
	}
	if err := r.do(http.MethodPatch, path+"/cm1", map[string]any{"data": map[string]string{"k": "v"}}, &map[string]any{}); err != nil {
		t.Fatalf("patch: %v", err)
	}
	if gotCT != "application/merge-patch+json" {
		t.Fatalf("PATCH Content-Type = %q, want application/merge-patch+json", gotCT)
	}
}
