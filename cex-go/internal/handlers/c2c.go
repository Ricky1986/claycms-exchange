package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"cex-go/internal/middleware"
	"cex-go/internal/models"
)

// createC2COrderReq 是买币页确认弹窗提交的请求体。
type createC2COrderReq struct {
	Asset     string         `json:"asset"`      // 币种，如 BTC / USDT
	Side      string         `json:"side"`       // buy | sell
	Quantity  models.Decimal `json:"quantity"`   // 币数量
	Amount    models.Decimal `json:"amount"`     // 法币总额（用户在弹窗里确认的值）
	PayMethod string         `json:"pay_method"` // alipay | wechat
}

// CreateC2COrder 创建 C2C 法币订单。
func (h *Handlers) CreateC2COrder(c *gin.Context) {
	uid := c.GetInt64(middleware.ContextKeyUserID)

	var req createC2COrderReq
	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, http.StatusBadRequest, "请求体无效")
		return
	}

	order, err := h.Svc.CreateC2COrder(uid, req.Asset, req.Side, req.Quantity.Decimal, req.Amount.Decimal, req.PayMethod)
	if err != nil {
		h.fail(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"order": order})
}

// ListC2COrders 返回本人的全部 C2C 订单（订单列表页）。
func (h *Handlers) ListC2COrders(c *gin.Context) {
	uid := c.GetInt64(middleware.ContextKeyUserID)
	orders, err := h.Svc.ListC2COrders(uid)
	if err != nil {
		respondError(c, http.StatusInternalServerError, "查询订单失败")
		return
	}
	c.JSON(http.StatusOK, gin.H{"orders": orders})
}

// C2COrderDetail 按订单号查询本人的 C2C 订单（订单详情页）。
func (h *Handlers) C2COrderDetail(c *gin.Context) {
	uid := c.GetInt64(middleware.ContextKeyUserID)
	order, err := h.Svc.C2COrderByNo(uid, c.Param("orderNo"))
	if err != nil {
		h.fail(c, err)
		return
	}
	// 参与方信息与未读数给订单页的聊天窗用：订单本身只有下单人，对面是谁得单独查。
	members, err := h.Svc.C2CMembers(order.OrderNo)
	if err != nil {
		respondError(c, http.StatusInternalServerError, "查询订单参与方失败")
		return
	}
	unread, _ := h.Svc.C2CUnread(order.OrderNo, uid)
	c.JSON(http.StatusOK, gin.H{"order": order, "members": members, "unread": unread})
}

// CancelC2COrder 取消本人的待付款 C2C 订单（订单详情页的「取消订单」），
// 返回状态已变为 canceled 的订单，前端直接拿它刷新页面。
func (h *Handlers) CancelC2COrder(c *gin.Context) {
	uid := c.GetInt64(middleware.ContextKeyUserID)
	order, err := h.Svc.CancelC2COrder(uid, c.Param("orderNo"))
	if err != nil {
		h.fail(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"order": order})
}
