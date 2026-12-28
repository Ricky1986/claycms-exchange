package handlers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/shopspring/decimal"

	"cex-go/internal/middleware"
	"cex-go/internal/models"
)

type placeOrderReq struct {
	Symbol   string          `json:"symbol"`
	Side     string          `json:"side"`
	Type     string          `json:"type"`
	Price    *models.Decimal `json:"price"`
	Quantity models.Decimal  `json:"quantity"`
}

// PlaceOrder 下单并撮合。
func (h *Handlers) PlaceOrder(c *gin.Context) {
	uid := c.GetInt64(middleware.ContextKeyUserID)

	var req placeOrderReq
	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, http.StatusBadRequest, "请求体无效")
		return
	}

	price := decimal.Zero
	if req.Price != nil {
		price = req.Price.Decimal
	}

	order, trades, err := h.Svc.PlaceOrder(uid, req.Symbol, req.Side, req.Type, price, req.Quantity.Decimal)
	if err != nil {
		h.fail(c, err)
		return
	}
	if trades == nil {
		trades = []models.Trade{}
	}
	c.JSON(http.StatusOK, gin.H{"order": order, "trades": trades})
}

// CancelOrder 撤单。
func (h *Handlers) CancelOrder(c *gin.Context) {
	uid := c.GetInt64(middleware.ContextKeyUserID)
	id, err := strconv.ParseInt(c.Query("id"), 10, 64)
	if err != nil || id <= 0 {
		respondError(c, http.StatusBadRequest, "缺少有效的订单 id")
		return
	}
	order, err := h.Svc.CancelOrder(uid, id)
	if err != nil {
		h.fail(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"order": order})
}

// ListOrders 返回未完成订单。
func (h *Handlers) ListOrders(c *gin.Context) {
	uid := c.GetInt64(middleware.ContextKeyUserID)
	orders, err := h.Svc.ListOpenOrders(uid)
	if err != nil {
		respondError(c, http.StatusInternalServerError, "查询订单失败")
		return
	}
	c.JSON(http.StatusOK, gin.H{"orders": orders})
}

// OrderHistory 返回历史订单。
func (h *Handlers) OrderHistory(c *gin.Context) {
	uid := c.GetInt64(middleware.ContextKeyUserID)
	orders, err := h.Svc.ListOrderHistory(uid)
	if err != nil {
		respondError(c, http.StatusInternalServerError, "查询订单失败")
		return
	}
	c.JSON(http.StatusOK, gin.H{"orders": orders})
}
