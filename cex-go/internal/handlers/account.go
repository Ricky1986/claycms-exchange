package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"cex-go/internal/middleware"
	"cex-go/internal/models"
)

// Account 返回当前用户全部余额。
func (h *Handlers) Account(c *gin.Context) {
	uid := c.GetInt64(middleware.ContextKeyUserID)

	rows, err := h.DB.Query(`SELECT asset, available, frozen FROM balances WHERE user_id = ? ORDER BY asset`, uid)
	if err != nil {
		respondError(c, http.StatusInternalServerError, "查询余额失败")
		return
	}
	defer rows.Close()

	balances := []models.Balance{}
	for rows.Next() {
		var b models.Balance
		if err := rows.Scan(&b.Asset, &b.Available, &b.Frozen); err != nil {
			respondError(c, http.StatusInternalServerError, "解析余额失败")
			return
		}
		balances = append(balances, b)
	}
	if err := rows.Err(); err != nil {
		respondError(c, http.StatusInternalServerError, "查询余额失败")
		return
	}
	if balances == nil {
		balances = []models.Balance{}
	}
	c.JSON(http.StatusOK, gin.H{"balances": balances})
}
