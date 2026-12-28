package handlers

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"cex-go/internal/middleware"
	"cex-go/internal/service"
)

// ---------- 闪兑（Convert） ----------

type swapQuoteRequest struct {
	FromCcy string `json:"from_ccy"`
	ToCcy   string `json:"to_ccy"`
	Amount  string `json:"amount"`
}

type swapExecuteRequest struct {
	QuoteID string `json:"quote_id"`
}

// SwapCurrencies 返回闪兑可选币种与当前模式（okx | demo）。
// 公开接口：币种列表不含用户数据，页面未登录时也能先把下拉框渲染出来。
func (h *Handlers) SwapCurrencies(c *gin.Context) {
	list, err := h.Svc.SwapCurrencies()
	if err != nil {
		h.swapFail(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"currencies": list,
		"mode":       h.Svc.SwapMode(),
	})
}

// SwapQuote 生成一份报价。amount 传字符串，后端用 decimal 解析。
func (h *Handlers) SwapQuote(c *gin.Context) {
	var req swapQuoteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, http.StatusBadRequest, "请求体格式错误")
		return
	}

	uid := c.GetInt64(middleware.ContextKeyUserID)
	q, err := h.Svc.CreateSwapQuote(uid, req.FromCcy, req.ToCcy, req.Amount)
	if err != nil {
		h.swapFail(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"quote": q, "mode": h.Svc.SwapMode()})
}

// SwapExecute 按报价成交，返回成交记录与新余额由前端另行拉取。
func (h *Handlers) SwapExecute(c *gin.Context) {
	var req swapExecuteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, http.StatusBadRequest, "请求体格式错误")
		return
	}

	uid := c.GetInt64(middleware.ContextKeyUserID)
	order, err := h.Svc.ExecuteSwap(uid, req.QuoteID)
	if err != nil {
		h.swapFail(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"order": order, "mode": h.Svc.SwapMode()})
}

// SwapOrders 返回当前用户最近的闪兑记录。
func (h *Handlers) SwapOrders(c *gin.Context) {
	uid := c.GetInt64(middleware.ContextKeyUserID)
	orders, err := h.Svc.ListSwapOrders(uid)
	if err != nil {
		respondError(c, http.StatusInternalServerError, "查询闪兑记录失败")
		return
	}
	c.JSON(http.StatusOK, gin.H{"orders": orders, "mode": h.Svc.SwapMode()})
}

// swapFail：已知业务错误走统一映射；其余视为上游/内部错误，返回 502 并保留
// 可读原因（例如「OKX 返回 52911：RFQ service unavailable」），不暴露凭据。
func (h *Handlers) swapFail(c *gin.Context, err error) {
	switch {
	case errors.Is(err, service.ErrSwapAssetUnsupported),
		errors.Is(err, service.ErrSwapSameAsset),
		errors.Is(err, service.ErrSwapQuoteExpired),
		errors.Is(err, service.ErrSwapAmountInvalid),
		errors.Is(err, service.ErrInvalidOrder),
		errors.Is(err, service.ErrInsufficientBalance):
		respondError(c, http.StatusBadRequest, err.Error())
	case errors.Is(err, service.ErrSwapQuoteNotFound):
		respondError(c, http.StatusNotFound, err.Error())
	default:
		respondError(c, http.StatusBadGateway, "闪兑服务暂不可用："+err.Error())
	}
}
