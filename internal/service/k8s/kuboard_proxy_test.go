package k8s

import (
	"strings"
	"testing"
)

// 线路形状测试：代理路径白名单与注入防护，对齐参照站只代理 K8s API 的语义。
func TestValidateProxyPath(t *testing.T) {
	valid := []string{
		"/api/v1/pods", "/api", "/apis", "/apis/apps/v1/deployments",
		"/api/v1/namespaces/default/pods/web/log",
		"/apis/apps/v1/namespaces/default/deployments/web/scale",
		"/api/v1/namespaces/default/services/https:web:443/proxy",
	}
	for _, p := range valid {
		if err := validateProxyPath(p); err != nil {
			t.Fatalf("validateProxyPath(%q) = %v, want nil", p, err)
		}
	}
	invalid := []string{
		"/", "/healthz", "/version", "api/v1/pods", "https://evil.example/api/v1/pods",
		"/api/v1/../../etc/passwd", "/api/v1/pods\r\nX: y", "/api/v1/pods\\evil",
		"/api/v1/pods\x00",
	}
	for _, p := range invalid {
		if err := validateProxyPath(p); err == nil {
			t.Fatalf("validateProxyPath(%q) = nil, want error", p)
		}
	}
}

func TestKuboardProxyContentType(t *testing.T) {
	cases := []struct{ in, want string }{
		{"application/json", "application/json"},
		{"application/yaml; charset=utf-8", "application/yaml; charset=utf-8"},
		{"application/json; boundary=x", "application/json"},
		{"  text/yaml  ", "text/yaml"},
		{"", ""},
	}
	for _, c := range cases {
		if got := kuboardProxyContentType(c.in, "POST"); got != c.want {
			t.Fatalf("contentType(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

// 容器文件命令：path 必须是独立 argv，不接受 shell 片段；空路径被拒。
func TestPodFileCommand(t *testing.T) {
	up, err := podFileCommand(true, "/tmp/upload/", "nginx")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(up, " ") != "tar xf - -C /tmp/upload" {
		t.Fatalf("upload command = %v", up)
	}
	down, err := podFileCommand(false, "/etc/hosts", "nginx")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(down, " ") != "tar cf - /etc/hosts" {
		t.Fatalf("download command = %v", down)
	}
	if _, err := podFileCommand(false, "  ", "nginx"); err == nil {
		t.Fatal("empty path should fail")
	}
	if _, err := podFileCommand(false, "/etc/passwd\nrm -rf /", "nginx"); err == nil {
		t.Fatal("path with control char should fail")
	}
}
