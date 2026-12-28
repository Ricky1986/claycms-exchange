package handlers

import (
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

// fxRange 档位定义：往前回溯的天数 + 快照文件名。
// 文件名是表里的数据而非由请求参数拼接，路径穿越在结构上就不可能。
type fxRange struct {
	days     int
	snapshot string
}

// fxRanges 允许的档位，区间口径以服务端为准。
// 大小写严格匹配：1m/1M 在行情语境里分别是「1 分钟」和「1 个月」，不做归一化容错。
var fxRanges = map[string]fxRange{
	"1m": {days: 30, snapshot: "history_1m.json"},
	"3m": {days: 90, snapshot: "history_3m.json"},
	"1y": {days: 365, snapshot: "history_1y.json"},
}

// FxLatest 返回最新 USD→CNY 汇率（透传 Frankfurter，不留快照）。
func (h *Handlers) FxLatest(c *gin.Context) {
	h.fxRespond(c, "/latest", "")
}

// FxHistory 返回指定档位的 USD→CNY 历史汇率，区间由档位换算，按 UTC 日期取。
func (h *Handlers) FxHistory(c *gin.Context) {
	// 打在档位校验之前：range 传错的请求也要留下痕迹。
	log.Printf("调用了history接口")
	r, ok := fxRanges[strings.TrimSpace(c.Query("range"))]
	if !ok {
		respondError(c, http.StatusBadRequest, "缺少或无效 range 参数（1m/3m/1y）")
		return
	}
	end := time.Now().UTC()
	start := end.AddDate(0, 0, -r.days)
	h.fxRespond(c, "/"+start.Format("2006-01-02")+".."+end.Format("2006-01-02"), r.snapshot)
}

// fxRespond 透传上游响应，原始 JSON 原样返回。
// snapshot 非空时：上游正常先落一份快照，上游失败改用快照兜底
// （为空表示两者都不做，如 /fx/latest）。
func (h *Handlers) fxRespond(c *gin.Context, path, snapshot string) {
	body, status, err := h.Svc.FxUSDCNY(path)

	// 上游正常：先留存快照，再原样透传。
	if err == nil && status == http.StatusOK && len(body) > 0 {
		if snapshot != "" {
			// 校验通过才落盘：带 200 的伪响应（CDN 维护页、截断体）一旦写进去，
			// 会在之后每次上游失败时被反复当作 200 重放出去。
			if _, perr := parseFxSnapshot(body); perr != nil {
				log.Printf("上游响应不是有效汇率数据，跳过快照 %s: %v", snapshot, perr)
			} else if serr := saveFxSnapshot(snapshot, body); serr != nil {
				// 先落盘再响应：net/http 对超过 2KB 的响应体会在 c.Data 期间就刷给
				// 客户端，写在后面无法保证客户端拿到响应时快照已就绪。失败不影响响应。
				log.Printf("写入汇率快照失败 %s: %v", snapshot, serr)
			}
		}
		c.Data(status, "application/json; charset=utf-8", body)
		return
	}

	// 上游失败（连不上或非 200）：有快照就用快照兜底。
	if snapshot != "" && serveFxSnapshot(c, snapshot, err, status) {
		return
	}

	// 没有快照可兜：维持原有行为。
	if err != nil {
		respondError(c, http.StatusBadGateway, "汇率服务不可用")
		return
	}
	c.Data(status, "application/json; charset=utf-8", body)
}

// serveFxSnapshot 读取并校验快照，通过则作为 200 发出并返回 true。
func serveFxSnapshot(c *gin.Context, name string, upstreamErr error, upstreamStatus int) bool {
	body, err := loadFxSnapshot(name)
	if err != nil {
		return false
	}
	snap, err := parseFxSnapshot(body)
	if err != nil {
		log.Printf("快照 %s 已损坏，无法兜底: %v", name, err)
		return false
	}
	// 日志格式固定为「使用了snapshot: <文件名>」前缀，便于 grep。
	// 括号里补上失败原因与快照的数据日期：兜底不向调用方透露任何标识，
	// 这是唯一能看出这次返回的数据有多旧的地方。
	if upstreamErr != nil {
		log.Printf("使用了snapshot: %s（上游不可用: %v，数据截至 %s）", name, upstreamErr, snap.EndDate)
	} else {
		log.Printf("使用了snapshot: %s（上游返回 %d，数据截至 %s）", name, upstreamStatus, snap.EndDate)
	}
	// 不加降级标识，但必须禁止缓存：否则浏览器可能把这份旧数据缓存住，
	// 上游恢复后仍继续吃旧的，把一次瞬时故障变成持续性故障。
	c.Header("Cache-Control", "no-store")
	c.Data(http.StatusOK, "application/json; charset=utf-8", body)
	return true
}
