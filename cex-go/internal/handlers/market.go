package handlers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

// Ticker 返回 24h 行情。
func (h *Handlers) Ticker(c *gin.Context) {
	symbol := c.Query("symbol")
	if symbol == "" {
		respondError(c, http.StatusBadRequest, "缺少 symbol 参数")
		return
	}
	t, err := h.Svc.Ticker(symbol)
	if err != nil {
		h.fail(c, err)
		return
	}
	c.JSON(http.StatusOK, t)
}

// Depth 返回订单簿快照。
func (h *Handlers) Depth(c *gin.Context) {
	symbol := c.Query("symbol")
	if symbol == "" {
		respondError(c, http.StatusBadRequest, "缺少 symbol 参数")
		return
	}
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	d, err := h.Svc.Depth(symbol, limit)
	if err != nil {
		h.fail(c, err)
		return
	}
	c.JSON(http.StatusOK, d)
}
