package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"cex-go/internal/middleware"
)

// Trades 返回当前用户成交记录。
func (h *Handlers) Trades(c *gin.Context) {
	uid := c.GetInt64(middleware.ContextKeyUserID)
	trades, err := h.Svc.ListTrades(uid)
	if err != nil {
		respondError(c, http.StatusInternalServerError, "查询成交失败")
		return
	}
	c.JSON(http.StatusOK, gin.H{"trades": trades})
}
