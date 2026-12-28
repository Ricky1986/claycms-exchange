package handlers

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/shopspring/decimal"

	"cex-go/internal/middleware"
	"cex-go/internal/models"
	"cex-go/internal/service"
)

// BuyOptions 返回各支付渠道对当前币种/数量的报价。
//
// 查询参数：
//   - asset     币种，如 USDT
//   - quantity  购买数量（币），必须大于 0
//
// 未登录也能拿到 401：买币报价需要读取法币余额、排除自己的 P2P 广告。
func (h *Handlers) BuyOptions(c *gin.Context) {
	uid := c.GetInt64(middleware.ContextKeyUserID)

	qty, err := decimal.NewFromString(strings.TrimSpace(c.Query("quantity")))
	if err != nil {
		respondError(c, http.StatusBadRequest, "购买数量无效")
		return
	}

	options, err := h.Svc.BuyOptions(uid, c.Query("asset"), qty)
	if err != nil {
		h.fail(c, err)
		return
	}
	c.JSON(http.StatusOK, options)
}

// createBuyOrderReq 是一键买币的下单请求体。
// 非 P2P 渠道只需要 channel + asset + quantity；P2P 渠道额外带 ad_id，
// 该值来自 /v1/buy/options 返回的 p2p 报价。
type createBuyOrderReq struct {
	Channel   string         `json:"channel"`
	Asset     string         `json:"asset"`
	Quantity  models.Decimal `json:"quantity"`
	Amount    models.Decimal `json:"amount"`
	AdID      int64          `json:"ad_id"`
	PayMethod string         `json:"pay_method"`
}

// CreateBuyOrder 按渠道下单。返回值：
//   - order    统一订单结构
//   - redirect 非空时前端跳转（P2P 订单页）
//   - account  法币余额渠道扣款后的 CNY 余额
func (h *Handlers) CreateBuyOrder(c *gin.Context) {
	uid := c.GetInt64(middleware.ContextKeyUserID)

	var req createBuyOrderReq
	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, http.StatusBadRequest, "请求体无效")
		return
	}

	result, err := h.Svc.CreateBuyOrder(uid, service.BuyRequest{
		Channel:   req.Channel,
		Asset:     req.Asset,
		Quantity:  req.Quantity.Decimal,
		Amount:    req.Amount.Decimal,
		AdID:      req.AdID,
		PayMethod: req.PayMethod,
	})
	if err != nil {
		h.fail(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"order":    result.Order,
		"redirect": result.Redirect,
		"account":  result.Account,
		"mode":     "demo",
	})
}
