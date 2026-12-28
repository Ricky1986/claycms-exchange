// 单镜像部署：同一个进程既提供 /v1 接口，也托管前端构建产物。
// 只用 CEX_STATIC_DIR 非空时启用；为空时行为与原来完全一致。
package router

import (
	"net/http"
	"path"
	"path/filepath"
	"strings"

	"github.com/gin-gonic/gin"
)

// registerStatic 把未匹配的请求交给静态文件，找不到文件时回退 index.html。
//
// 前端是 ssr:false 的 Nuxt SPA：/swap、/order/<orderNo> 这些地址只存在于浏览器
// 路由里，磁盘上没有对应文件，直接刷新时必须回 index.html 让前端自己解析，
// 否则会得到 404。
func registerStatic(r *gin.Engine, dir string) {
	fs := http.Dir(dir)
	files := http.FileServer(fs)
	index := filepath.Join(dir, "index.html")

	r.NoRoute(func(c *gin.Context) {
		req := c.Request
		p := req.URL.Path

		// /v1 下未匹配的路径是真 404，不能回退成 index.html——
		// 否则接口写错时会拿到一页 HTML，前端解析 JSON 失败，排查方向就偏了。
		if p == "/v1" || strings.HasPrefix(p, "/v1/") {
			c.JSON(http.StatusNotFound, gin.H{"error": "接口不存在"})
			return
		}

		if req.Method != http.MethodGet && req.Method != http.MethodHead {
			c.Header("Allow", "GET, HEAD")
			c.Status(http.StatusMethodNotAllowed)
			return
		}

		// Nuxt 的 /_nuxt/ 资源名带内容哈希，可以放心长期缓存。
		if strings.HasPrefix(p, "/_nuxt/") {
			c.Header("Cache-Control", "public, max-age=31536000, immutable")
		}

		name := path.Clean(p)
		if name == "/" {
			name = "/index.html"
		}
		// 只有确实存在的普通文件才交给 FileServer；目录和不存在的路径回退入口页。
		if f, err := fs.Open(name); err == nil {
			info, statErr := f.Stat()
			f.Close()
			if statErr == nil && !info.IsDir() {
				files.ServeHTTP(c.Writer, req)
				return
			}
		}

		// index.html 引用的是带哈希的资源，本身不能长缓存，否则发版后拿不到新入口。
		c.Header("Cache-Control", "no-cache")
		c.File(index)
	})
}
