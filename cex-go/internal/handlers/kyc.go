package handlers

import (
	"context"
	"database/sql"
	"errors"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"cex-go/internal/middleware"
	"cex-go/internal/service"
)

// kycProfile 是 kyc_profiles 表在内存里的形态。
type kycProfile struct {
	ApplicantID  string
	LevelName    string
	Status       string
	ReviewAnswer string
	RejectLabels string
}

func (h *Handlers) loadKYCProfile(userID int64) kycProfile {
	p := kycProfile{Status: "not_started"}
	err := h.DB.QueryRow(
		`SELECT applicant_id, level_name, status, review_answer, reject_labels FROM kyc_profiles WHERE user_id = ?`,
		userID,
	).Scan(&p.ApplicantID, &p.LevelName, &p.Status, &p.ReviewAnswer, &p.RejectLabels)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		log.Printf("读取 KYC 状态失败 user=%d: %v", userID, err)
	}
	if p.Status == "" {
		p.Status = "not_started"
	}
	return p
}

func (h *Handlers) saveKYCProfile(userID int64, p kycProfile) error {
	_, err := h.DB.Exec(
		`INSERT INTO kyc_profiles (user_id, applicant_id, level_name, status, review_answer, reject_labels)
		 VALUES (?, ?, ?, ?, ?, ?)
		 ON DUPLICATE KEY UPDATE
		   applicant_id = VALUES(applicant_id),
		   level_name = VALUES(level_name),
		   status = VALUES(status),
		   review_answer = VALUES(review_answer),
		   reject_labels = VALUES(reject_labels)`,
		userID, p.ApplicantID, p.LevelName, p.Status, p.ReviewAnswer, p.RejectLabels,
	)
	return err
}

// KYCStatus 返回当前用户的实名状态。
// 配置了 Sumsub 时会顺带向 Sumsub 查一次最新结果：本地开发没有公网地址，
// webhook 进不来，轮询是唯一能看到审核结果的方式。查询失败只记日志，
// 仍然返回本地缓存，避免个人中心因为上游抖动整页报错。
func (h *Handlers) KYCStatus(c *gin.Context) {
	uid := c.GetInt64(middleware.ContextKeyUserID)
	p := h.loadKYCProfile(uid)

	enabled := h.Svc.SumsubEnabled()
	mode := h.Svc.SumsubMode()
	level := ""
	if enabled {
		level = h.Svc.SumsubLevelName()
		ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
		defer cancel()

		st, err := h.Svc.SumsubFetchStatus(ctx, uid)
		switch {
		case err == nil:
			p.ApplicantID = st.ApplicantID
			p.LevelName = level
			p.ReviewAnswer = st.ReviewAnswer
			p.RejectLabels = strings.Join(st.RejectLabels, ",")
			p.Status = service.SumsubResultStatus(st.ReviewStatus, st.ReviewAnswer, st.ReviewRejectType)
			if err := h.saveKYCProfile(uid, p); err != nil {
				log.Printf("保存 KYC 状态失败 user=%d: %v", uid, err)
			}
		case errors.Is(err, service.ErrSumsubApplicantNotFound):
			// 还没打开过 SDK，保持本地状态即可。
		default:
			log.Printf("查询 Sumsub 状态失败 user=%d: %v", uid, err)
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"enabled":       enabled,
		"mode":          mode,
		"level_name":    level,
		"status":        p.Status,
		"applicant_id":  p.ApplicantID,
		"review_answer": p.ReviewAnswer,
		"reject_labels": splitLabels(p.RejectLabels),
	})
}

// KYCToken 签发 WebSDK access token。secret 只留在服务端，前端拿到的 token
// 有效期 10 分钟、只能用于当前 applicant。
func (h *Handlers) KYCToken(c *gin.Context) {
	if !h.Svc.SumsubEnabled() {
		respondError(c, http.StatusServiceUnavailable,
			"未配置 Sumsub：请在后端 .env 填写 CEX_SUMSUB_APP_TOKEN 与 CEX_SUMSUB_SECRET_KEY")
		return
	}

	uid := c.GetInt64(middleware.ContextKeyUserID)
	email := c.GetString("email")

	ctx, cancel := context.WithTimeout(c.Request.Context(), 8*time.Second)
	defer cancel()

	token, err := h.Svc.SumsubCreateToken(ctx, uid, email)
	if err != nil {
		log.Printf("签发 Sumsub token 失败 user=%d: %v", uid, err)
		respondError(c, http.StatusBadGateway, "发起 Sumsub 认证失败："+err.Error())
		return
	}

	// 先把状态标成 pending，用户刷新页面时不会又显示「未认证」。
	p := h.loadKYCProfile(uid)
	if p.Status == "not_started" {
		p.Status = "pending"
		p.LevelName = h.Svc.SumsubLevelName()
		if err := h.saveKYCProfile(uid, p); err != nil {
			log.Printf("保存 KYC 状态失败 user=%d: %v", uid, err)
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"token":      token,
		"mode":       h.Svc.SumsubMode(),
		"level_name": h.Svc.SumsubLevelName(),
	})
}

// KYCWebhook 接收 Sumsub 的审核结果。
// 生产环境必须在 Dashboard 配置这个地址（HTTPS），并用 X-Payload-Digest 验签。
func (h *Handlers) KYCWebhook(c *gin.Context) {
	body, err := c.GetRawData()
	if err != nil {
		respondError(c, http.StatusBadRequest, "读取 webhook 请求体失败")
		return
	}

	alg := c.GetHeader("X-Payload-Digest-Alg")
	digest := c.GetHeader("X-Payload-Digest")
	if !h.Svc.VerifySumsubWebhook(alg, digest, body) {
		respondError(c, http.StatusUnauthorized, "webhook 签名无效")
		return
	}

	wh, err := service.ParseSumsubWebhook(body)
	if err != nil {
		respondError(c, http.StatusBadRequest, "webhook 请求体格式错误")
		return
	}

	uid, err := strconv.ParseInt(wh.ExternalUserID, 10, 64)
	if err != nil || uid <= 0 {
		// 企业 applicant 或非本站用户：签名已通过，直接确认收到，避免 Sumsub 重试。
		c.JSON(http.StatusOK, gin.H{"ok": true})
		return
	}

	p := h.loadKYCProfile(uid)
	if wh.ApplicantID != "" {
		p.ApplicantID = wh.ApplicantID
	}
	if wh.ReviewResult.ReviewAnswer != "" {
		p.ReviewAnswer = wh.ReviewResult.ReviewAnswer
	}
	if len(wh.ReviewResult.RejectLabels) > 0 {
		p.RejectLabels = strings.Join(wh.ReviewResult.RejectLabels, ",")
	}
	p.Status = service.SumsubResultStatus(wh.ReviewStatus, wh.ReviewResult.ReviewAnswer, wh.ReviewResult.ReviewRejectType)

	if err := h.saveKYCProfile(uid, p); err != nil {
		log.Printf("保存 webhook KYC 状态失败 user=%d: %v", uid, err)
		respondError(c, http.StatusInternalServerError, "保存 KYC 状态失败")
		return
	}

	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func splitLabels(s string) []string {
	if s == "" {
		return []string{}
	}
	parts := strings.Split(s, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}
