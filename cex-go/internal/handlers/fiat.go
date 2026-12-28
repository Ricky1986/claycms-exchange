package handlers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"cex-go/internal/middleware"
	"cex-go/internal/models"
	"cex-go/internal/service"
)

// FiatAccount 返回人民币余额、充提限额与支持的支付方式。
func (h *Handlers) FiatAccount(c *gin.Context) {
	uid := c.GetInt64(middleware.ContextKeyUserID)
	account, err := h.Svc.FiatAccount(uid)
	if err != nil {
		respondError(c, http.StatusInternalServerError, "查询法币余额失败")
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"account": account,
		"policy":  service.FiatPolicy(),
		"mode":    "demo",
	})
}

// fiatDepositReq 是充值表单提交的请求体。
type fiatDepositReq struct {
	Amount    models.Decimal `json:"amount"`
	PayMethod string         `json:"pay_method"`
}

// CreateFiatDeposit 充值：演示口径下提交即到账，返回入账后的余额。
func (h *Handlers) CreateFiatDeposit(c *gin.Context) {
	uid := c.GetInt64(middleware.ContextKeyUserID)

	var req fiatDepositReq
	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, http.StatusBadRequest, "请求体无效")
		return
	}

	order, account, err := h.Svc.CreateFiatDeposit(uid, req.Amount.Decimal, req.PayMethod)
	if err != nil {
		h.fail(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"order": order, "account": account, "mode": "demo"})
}

// fiatWithdrawReq 是提现表单提交的请求体。
// account_name / account_no / bank_name 是收款账户，银行卡必须填开户行。
type fiatWithdrawReq struct {
	Amount      models.Decimal `json:"amount"`
	PayMethod   string         `json:"pay_method"`
	AccountName string         `json:"account_name"`
	AccountNo   string         `json:"account_no"`
	BankName    string         `json:"bank_name"`
}

// CreateFiatWithdraw 提现：演示口径下提交即扣款，返回扣款后的余额。
func (h *Handlers) CreateFiatWithdraw(c *gin.Context) {
	uid := c.GetInt64(middleware.ContextKeyUserID)

	var req fiatWithdrawReq
	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, http.StatusBadRequest, "请求体无效")
		return
	}

	order, account, err := h.Svc.CreateFiatWithdraw(
		uid, req.Amount.Decimal, req.PayMethod, req.AccountName, req.AccountNo, req.BankName,
	)
	if err != nil {
		h.fail(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"order": order, "account": account, "mode": "demo"})
}

// ListFiatOrders 返回本人的充提记录。
//
// 查询参数：
//   - kind  deposit | withdraw，缺省返回全部
//   - limit 1-100，缺省 50
func (h *Handlers) ListFiatOrders(c *gin.Context) {
	uid := c.GetInt64(middleware.ContextKeyUserID)
	limit, _ := strconv.Atoi(c.Query("limit"))

	orders, err := h.Svc.ListFiatOrders(uid, c.Query("kind"), limit)
	if err != nil {
		h.fail(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"orders": orders})
}
