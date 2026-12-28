package router

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/gin-gonic/gin"
)

// newStaticEngine 用临时目录模拟前端构建产物：index.html + 带哈希的 /_nuxt/ 资源。
func newStaticEngine(t *testing.T) *gin.Engine {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "index.html"), []byte("<!doctype html><title>cex</title>"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(dir, "_nuxt"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "_nuxt", "app.js"), []byte("console.log(1)"), 0o644); err != nil {
		t.Fatal(err)
	}

	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.GET("/v1/health", func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"status": "ok"}) })
	registerStatic(r, dir)
	return r
}

func doGet(r http.Handler, path string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodGet, path, nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

func TestStaticRootServesIndex(t *testing.T) {
	w := doGet(newStaticEngine(t), "/")
	if w.Code != http.StatusOK {
		t.Fatalf("GET / = %d, want 200", w.Code)
	}
	if w.Body.String() == "" {
		t.Fatal("GET / 返回空响应")
	}
}

func TestStaticSPAFallback(t *testing.T) {
	// 前端路由在磁盘上没有文件，必须回退 index.html。
	w := doGet(newStaticEngine(t), "/swap")
	if w.Code != http.StatusOK {
		t.Fatalf("GET /swap = %d, want 200", w.Code)
	}
	if w.Body.String() == "" {
		t.Fatal("GET /swap 没有回退到 index.html")
	}
}

func TestStaticServesHashedAsset(t *testing.T) {
	w := doGet(newStaticEngine(t), "/_nuxt/app.js")
	if w.Code != http.StatusOK {
		t.Fatalf("GET /_nuxt/app.js = %d, want 200", w.Code)
	}
	if got := w.Header().Get("Cache-Control"); got != "public, max-age=31536000, immutable" {
		t.Fatalf("Cache-Control = %q", got)
	}
}

func TestStaticDoesNotSwallowAPIRoutes(t *testing.T) {
	// 已注册的接口照常命中。
	if w := doGet(newStaticEngine(t), "/v1/health"); w.Code != http.StatusOK {
		t.Fatalf("GET /v1/health = %d, want 200", w.Code)
	}
	// 未注册的 /v1 路径是真 404，不能回退成 HTML。
	w := doGet(newStaticEngine(t), "/v1/nope")
	if w.Code != http.StatusNotFound {
		t.Fatalf("GET /v1/nope = %d, want 404", w.Code)
	}
	if w.Body.String() == "" || w.Body.String()[0] != '{' {
		t.Fatalf("GET /v1/nope 应返回 JSON，实际：%q", w.Body.String())
	}
}

func TestStaticRejectsNonGet(t *testing.T) {
	r := newStaticEngine(t)
	req := httptest.NewRequest(http.MethodPost, "/anything", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusMethodNotAllowed {
		t.Fatalf("POST /anything = %d, want 405", w.Code)
	}
}
