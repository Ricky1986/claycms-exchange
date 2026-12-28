package handlers

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/shopspring/decimal"

	"cex-go/internal/middleware"
	"cex-go/internal/models"
	"cex-go/internal/service"
)

// ListP2PAds 返回 P2P 广告列表。公开接口：未登录也能先逛市场。
//
// 查询参数：
//   - asset      币种，如 BTC
//   - side       buy | sell，缺省 buy
//   - pay_method alipay | wechat，缺省不筛
//   - amount     法币金额，按广告限额过滤
//   - limit      1-50，缺省 20
func (h *Handlers) ListP2PAds(c *gin.Context) {
	var f service.P2PFilters
	f.Asset = strings.ToUpper(strings.TrimSpace(c.Query("asset")))
	f.Side = strings.ToLower(strings.TrimSpace(c.Query("side")))
	f.PayMethod = strings.ToLower(strings.TrimSpace(c.Query("pay_method")))
	f.Limit, _ = strconv.Atoi(c.Query("limit"))

	if raw := strings.TrimSpace(c.Query("amount")); raw != "" {
		amt, err := decimal.NewFromString(raw)
		if err != nil || amt.LessThanOrEqual(decimal.Zero) {
			respondError(c, http.StatusBadRequest, "金额无效")
			return
		}
		f.Amount = amt
	}

	ads, assets, err := h.Svc.ListP2PAds(f)
	if err != nil {
		h.fail(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"ads": ads, "assets": assets, "fiat": "CNY"})
}

// createP2POrderReq 是 P2P 下单弹窗提交的请求体。
// 价格与币种都从广告取，客户端只决定法币金额与支付方式。
type createP2POrderReq struct {
	AdID      int64          `json:"ad_id"`
	Amount    models.Decimal `json:"amount"`
	PayMethod string         `json:"pay_method"`
}

// CreateP2POrder 按广告下单，成功后前端跳转 /order/:orderNo。
func (h *Handlers) CreateP2POrder(c *gin.Context) {
	uid := c.GetInt64(middleware.ContextKeyUserID)

	var req createP2POrderReq
	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, http.StatusBadRequest, "请求体无效")
		return
	}

	order, err := h.Svc.CreateP2POrder(uid, req.AdID, req.Amount.Decimal, req.PayMethod)
	if err != nil {
		h.fail(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"order": order})
}
