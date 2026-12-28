// Package router 注册路由与中间件。
package router

import (
	"github.com/gin-gonic/gin"

	"cex-go/config"
	"cex-go/internal/auth"
	"cex-go/internal/handlers"
	"cex-go/internal/middleware"
	"cex-go/internal/realtime"
	"cex-go/internal/service"
)

// New 组装 Gin 引擎。
func New(cfg *config.Config, svc *service.Service, authMgr *auth.Manager) *gin.Engine {
	r := gin.New()
	r.Use(gin.Logger(), gin.Recovery(), middleware.CORS(cfg.CORSOrigin))

	h := handlers.New(svc.DB(), svc, authMgr, cfg.SeedDemo, cfg.UploadDir, cfg.MaxUploadMB)
	hub := realtime.NewHub(svc, authMgr, cfg.CORSOrigin)

	// 聊天图片：文件名随机、URL 不可枚举，静态公开（<img> 带不了 Authorization 头）。
	r.Static("/v1/c2c/uploads", cfg.UploadDir)

	v1 := r.Group("/v1")
	v1.GET("/health", h.Health)

	authGroup := v1.Group("/auth")
	authGroup.POST("/register", h.Register)
	authGroup.POST("/login", h.Login)
	authGroup.GET("/me", middleware.Auth(authMgr), h.Me)
	authGroup.POST("/profile", middleware.Auth(authMgr), h.UpdateProfile)
	authGroup.POST("/password", middleware.Auth(authMgr), h.ChangePassword)

	// 公开行情接口。
	v1.GET("/ticker", h.Ticker)
	v1.GET("/depth", h.Depth)

	// 公开汇率接口（仅 USD→CNY，透传 Frankfurter）。
	v1.GET("/fx/latest", h.FxLatest)
	v1.GET("/fx/history", h.FxHistory)

	// 闪兑可选币种（登录前也能渲染下拉框）。
	v1.GET("/swap/currencies", h.SwapCurrencies)

	// P2P 广告市场公开可逛，登录后才允许下单。
	v1.GET("/p2p/ads", h.ListP2PAds)

	// Sumsub 审核回调：公开路径，安全边界是 X-Payload-Digest 的 HMAC 验签，
	// 不能放在 Auth 组里（Sumsub 不会带我们的 Bearer token）。
	v1.POST("/kyc/webhook", h.KYCWebhook)

	// 需鉴权接口。
	protected := v1.Group("", middleware.Auth(authMgr))
	protected.GET("/account", h.Account)
	protected.POST("/order", h.PlaceOrder)
	protected.DELETE("/order", h.CancelOrder)
	protected.GET("/orders", h.ListOrders)
	protected.GET("/orders/history", h.OrderHistory)
	protected.GET("/trades", h.Trades)

	// 实名认证：status 返回本地缓存并顺带刷新 Sumsub 结果，token 用于拉起 WebSDK。
	protected.GET("/kyc/status", h.KYCStatus)
	protected.POST("/kyc/token", h.KYCToken)

	// 闪兑：询价 -> 成交 -> 记录。报价只存在于服务端内存，前端拿 quote_id 成交。
	protected.POST("/swap/quote", h.SwapQuote)
	protected.POST("/swap/execute", h.SwapExecute)
	protected.GET("/swap/orders", h.SwapOrders)

	// P2P 下单：ad_id 决定价格、币种、方向与商家，amount 是法币总额。
	protected.POST("/p2p/orders", h.CreateP2POrder)

	// 法币充提：CNY 余额独立于现货 balances 的币种余额使用，
	// 提交即记账（演示口径），返回入账/扣款后的余额供前端直接刷新。
	protected.GET("/fiat/account", h.FiatAccount)
	protected.POST("/fiat/deposit", h.CreateFiatDeposit)
	protected.POST("/fiat/withdraw", h.CreateFiatWithdraw)
	protected.GET("/fiat/orders", h.ListFiatOrders)

	// 一键买币：多支付渠道统一报价与下单。渠道差异藏在 service 的 adapter 里，
	// 前端只认 channel 字段；P2P 渠道会返回 redirect 跳转到 C2C 订单页。
	protected.GET("/buy/options", h.BuyOptions)
	protected.POST("/buy/orders", h.CreateBuyOrder)

	// C2C 法币订单（买币页 + 订单列表页 + 订单详情页），与现货 /order 完全隔离。
	protected.POST("/c2c/order", h.CreateC2COrder)
	protected.GET("/c2c/orders", h.ListC2COrders)
	protected.GET("/c2c/orders/:orderNo", h.C2COrderDetail)
	protected.POST("/c2c/orders/:orderNo/cancel", h.CancelC2COrder)

	// C2C 订单聊天。WS 的 token 走 query（浏览器的 WebSocket 构造函数不能带
	// Authorization 头），所以不放进带 Auth 中间件的 protected 组，由 Hub 自己校验。
	v1.GET("/c2c/ws", hub.HandleWS)
	protected.GET("/c2c/orders/:orderNo/messages", h.C2CMessages)
	protected.POST("/c2c/orders/:orderNo/read", h.MarkC2CRead)
	protected.POST("/c2c/orders/:orderNo/image", h.UploadC2CChatImage)
	protected.GET("/c2c/unread", h.C2CUnread)

	// 单镜像部署：CEX_STATIC_DIR 指向前端构建产物时，其余路径交给静态站点。
	// 必须最后注册——NoRoute 只接未匹配的请求，API 路由不受影响。
	if cfg.StaticDir != "" {
		registerStatic(r, cfg.StaticDir)
	}

	return r
}
