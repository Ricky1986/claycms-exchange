// Package handlers 提供 HTTP 处理函数。
package handlers

import (
	"database/sql"
	"errors"
	"net/http"
	"regexp"

	"github.com/gin-gonic/gin"
	"github.com/go-sql-driver/mysql"

	"cex-go/internal/auth"
	"cex-go/internal/service"
)

// Handlers 聚合各接口所需的依赖。
type Handlers struct {
	DB       *sql.DB
	Svc      *service.Service
	Auth     *auth.Manager
	SeedDemo bool

	// 聊天图片落盘配置，见 handlers/chat.go。
	UploadDir   string
	MaxUploadMB int64
}

// New 构造处理器集合。
func New(db *sql.DB, svc *service.Service, authMgr *auth.Manager, seedDemo bool, uploadDir string, maxUploadMB int64) *Handlers {
	return &Handlers{
		DB: db, Svc: svc, Auth: authMgr, SeedDemo: seedDemo,
		UploadDir: uploadDir, MaxUploadMB: maxUploadMB,
	}
}

// Health 健康检查。
func (h *Handlers) Health(c *gin.Context) {
	if err := h.DB.Ping(); err != nil {
		respondError(c, http.StatusInternalServerError, "数据库不可达")
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

var emailRe = regexp.MustCompile(`^[^@\s]+@[^@\s]+\.[^@\s]+$`)

func validEmail(s string) bool { return emailRe.MatchString(s) }

// isDuplicate 判断是否为 MySQL 唯一键冲突（1062）。
func isDuplicate(err error) bool {
	var me *mysql.MySQLError
	return errors.As(err, &me) && me.Number == 1062
}

// respondError 输出统一错误结构。
func respondError(c *gin.Context, status int, msg string) {
	c.JSON(status, gin.H{"error": msg})
}

// mapError 把业务错误映射为 HTTP 状态码与消息。
func mapError(err error) (int, string) {
	switch {
	case errors.Is(err, service.ErrSymbolNotFound):
		return http.StatusNotFound, "交易对不存在"
	case errors.Is(err, service.ErrAssetNotFound):
		return http.StatusNotFound, "币种不存在"
	case errors.Is(err, service.ErrInsufficientBalance):
		return http.StatusBadRequest, "余额不足"
	case errors.Is(err, service.ErrInvalidOrder):
		return http.StatusBadRequest, "订单参数无效"
	case errors.Is(err, service.ErrOrderNotFound):
		return http.StatusNotFound, "订单不存在"
	case errors.Is(err, service.ErrOrderNotOpen):
		return http.StatusBadRequest, "订单已不可撤单"
	case errors.Is(err, service.ErrP2PAdNotFound):
		return http.StatusNotFound, "广告不存在或已下架"
	case errors.Is(err, service.ErrP2PSelfTrade):
		return http.StatusBadRequest, "不能与自己发布的广告交易"
	case errors.Is(err, service.ErrP2PAmountOutOfRange):
		return http.StatusBadRequest, "金额超出广告限额"
	case errors.Is(err, service.ErrP2PPayMethodUnsupported):
		return http.StatusBadRequest, "广告不支持该支付方式"
	case errors.Is(err, service.ErrP2PInsufficientLiquidity):
		return http.StatusBadRequest, "广告剩余额度不足"
	case errors.Is(err, service.ErrFiatAmountInvalid):
		return http.StatusBadRequest, "金额不在允许范围内"
	case errors.Is(err, service.ErrFiatInsufficientBalance):
		return http.StatusBadRequest, "可用余额不足"
	case errors.Is(err, service.ErrFiatPayMethodUnsupported):
		return http.StatusBadRequest, "不支持的支付方式"
	case errors.Is(err, service.ErrFiatAccountInvalid):
		return http.StatusBadRequest, "收款账户信息不完整"
	case errors.Is(err, service.ErrBuyQuantityInvalid):
		return http.StatusBadRequest, "购买数量无效"
	case errors.Is(err, service.ErrBuyChannelUnsupported):
		return http.StatusBadRequest, "不支持的支付渠道"
	case errors.Is(err, service.ErrBuyChannelDisabled):
		return http.StatusBadRequest, "该支付渠道当前不可用"
	case errors.Is(err, service.ErrBuyAmountInvalid):
		return http.StatusBadRequest, "购买金额不在渠道限额内"
	default:
		return http.StatusInternalServerError, "服务器内部错误"
	}
}

// fail 根据业务错误直接返回错误响应。
func (h *Handlers) fail(c *gin.Context, err error) {
	status, msg := mapError(err)
	respondError(c, status, msg)
}
