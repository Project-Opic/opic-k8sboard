package k8s

import (
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

// 线路形状：cache-resources 的 33 项清单与参照实例实抓逐项一致（顺序也一致）。
func TestKuboardCacheResourcesShape(t *testing.T) {
	if len(kuboardCacheResources) != 33 {
		t.Fatalf("cache resources = %d, want 33", len(kuboardCacheResources))
	}
	if kuboardCacheResources[0]["resource"] != "pods" || kuboardCacheResources[0]["syncType"] != "watch" {
		t.Fatalf("first = %v", kuboardCacheResources[0])
	}
	if kuboardCacheResources[32]["resource"] != "podschedulingreadiness" {
		t.Fatalf("last = %v", kuboardCacheResources[32])
	}
}

// 包封形状：参照实现只返回 code/data/timestamp，不得多字段。
func TestKuboardEnvelopeKeys(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.GET("/x", func(c *gin.Context) { kuboardOK(c, gin.H{"list": []any{}}) })
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest("GET", "/x", nil))
	body := w.Body.String()
	for _, key := range []string{"code", "data", "timestamp"} {
		if !strings.Contains(body, "\""+key+"\"") {
			t.Fatalf("missing %s in %s", key, body)
		}
	}
	for _, key := range []string{"message", "exception", "warnings"} {
		if strings.Contains(body, "\""+key+"\"") {
			t.Fatalf("unexpected %s in %s", key, body)
		}
	}
}
