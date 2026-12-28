package service

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha1"
	"crypto/sha256"
	"crypto/sha512"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"hash"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"cex-go/config"
)

// Sumsub KYC 客户端。只实现本站需要的三件事：
//   1. 用 App token + Secret key 给当前用户签发 WebSDK access token；
//   2. 主动查询 applicant 状态（本地没公网回调地址时也能看到结果）；
//   3. 校验 webhook 的 HMAC 摘要，避免伪造的审核结果改掉用户状态。
//
// 签名规则见 https://docs.sumsub.com/reference/authentication：
// HEX(HMAC_SHA256(secret, ts + METHOD + pathWithQuery + rawBody))。
// 注意 ts 必须是 UTC 秒级时间戳，与 Sumsub 服务器相差不能超过 1 分钟。

// ErrSumsubNotConfigured 表示没有配置 App token / Secret key。
var ErrSumsubNotConfigured = errors.New("未配置 Sumsub")

// ErrSumsubApplicantNotFound 表示该用户在 Sumsub 侧还没有 applicant（从未打开过 SDK）。
var ErrSumsubApplicantNotFound = errors.New("Sumsub applicant 不存在")

type sumsubClient struct {
	baseURL       string
	appToken      string
	secretKey     string
	webhookSecret string
	levelName     string
	http          *http.Client
}

// SumsubStatus 是 Sumsub applicant 的审核结果。
type SumsubStatus struct {
	ApplicantID       string
	ReviewStatus      string
	ReviewAnswer      string
	ReviewRejectType  string
	RejectLabels      []string
	ModerationComment string
}

// SumsubWebhook 只解析本站关心的字段。Sumsub 的 payload 里还有 inspectionId、
// correlationId 等，这里用不到就不声明。
type SumsubWebhook struct {
	Type           string `json:"type"`
	ApplicantID    string `json:"applicantId"`
	ExternalUserID string `json:"externalUserId"`
	ReviewStatus   string `json:"reviewStatus"`
	ReviewResult   struct {
		ReviewAnswer      string   `json:"reviewAnswer"`
		ReviewRejectType  string   `json:"reviewRejectType"`
		RejectLabels      []string `json:"rejectLabels"`
		ModerationComment string   `json:"moderationComment"`
	} `json:"reviewResult"`
	TestMode bool `json:"testMode"`
}

func newSumsubClient(cfg *config.Config) *sumsubClient {
	webhookSecret := cfg.SumsubWebhookSecret
	if webhookSecret == "" {
		webhookSecret = cfg.SumsubSecretKey
	}
	return &sumsubClient{
		baseURL:       strings.TrimRight(cfg.SumsubBaseURL, "/"),
		appToken:      cfg.SumsubAppToken,
		secretKey:     cfg.SumsubSecretKey,
		webhookSecret: webhookSecret,
		levelName:     cfg.SumsubLevelName,
		// WebSDK 的 token 接口偶发慢，但个人中心不能跟着卡住，超时压短。
		http: &http.Client{Timeout: 6 * time.Second},
	}
}

// SumsubEnabled 表示是否配置了完整的 Sumsub 凭据。
func (s *Service) SumsubEnabled() bool { return s.sumsubEnabled }

// SumsubLevelName 返回配置的 Verification level。
func (s *Service) SumsubLevelName() string { return s.sumsub.levelName }

// SumsubMode 根据 app token 前缀区分环境：sandbox 的 token 以 sbx: 开头。
func (s *Service) SumsubMode() string {
	if !s.sumsubEnabled {
		return "disabled"
	}
	if strings.HasPrefix(s.sumsub.appToken, "sbx:") {
		return "sandbox"
	}
	return "production"
}

// SumsubCreateToken 为当前用户签发 WebSDK access token。
// userId 用本站用户 ID：Sumsub 会把它当作 applicant 的 externalUserId，
// 后续查询与 webhook 都靠这个值对回本站账户。
func (s *Service) SumsubCreateToken(ctx context.Context, userID int64, email string) (string, error) {
	if !s.sumsubEnabled {
		return "", ErrSumsubNotConfigured
	}

	payload := struct {
		UserID               string `json:"userId"`
		LevelName            string `json:"levelName"`
		TTLInSecs            int    `json:"ttlInSecs"`
		ApplicantIdentifiers *struct {
			Email string `json:"email,omitempty"`
		} `json:"applicantIdentifiers,omitempty"`
	}{
		UserID:    strconv.FormatInt(userID, 10),
		LevelName: s.sumsub.levelName,
		TTLInSecs: 600,
	}
	if email != "" {
		payload.ApplicantIdentifiers = &struct {
			Email string `json:"email,omitempty"`
		}{Email: email}
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return "", err
	}

	var out struct {
		Token  string `json:"token"`
		UserID string `json:"userId"`
	}
	if err := s.sumsub.do(ctx, http.MethodPost, "/resources/accessTokens/sdk", body, &out); err != nil {
		return "", err
	}
	if out.Token == "" {
		return "", errors.New("Sumsub 未返回 access token")
	}
	return out.Token, nil
}

// SumsubFetchStatus 主动查询用户最新的审核状态。
// externalUserId 里的特殊字符要转义：路径用 -;externalUserId=<value>/one 的形式。
func (s *Service) SumsubFetchStatus(ctx context.Context, userID int64) (*SumsubStatus, error) {
	if !s.sumsubEnabled {
		return nil, ErrSumsubNotConfigured
	}

	path := "/resources/applicants/-;externalUserId=" + url.PathEscape(strconv.FormatInt(userID, 10)) + "/one"

	var out struct {
		ID             string `json:"id"`
		ExternalUserID string `json:"externalUserId"`
		Review         struct {
			ReviewStatus string `json:"reviewStatus"`
			ReviewResult struct {
				ReviewAnswer      string   `json:"reviewAnswer"`
				ReviewRejectType  string   `json:"reviewRejectType"`
				RejectLabels      []string `json:"rejectLabels"`
				ModerationComment string   `json:"moderationComment"`
			} `json:"reviewResult"`
		} `json:"review"`
	}
	if err := s.sumsub.do(ctx, http.MethodGet, path, nil, &out); err != nil {
		return nil, err
	}

	return &SumsubStatus{
		ApplicantID:       out.ID,
		ReviewStatus:      out.Review.ReviewStatus,
		ReviewAnswer:      out.Review.ReviewResult.ReviewAnswer,
		ReviewRejectType:  out.Review.ReviewResult.ReviewRejectType,
		RejectLabels:      out.Review.ReviewResult.RejectLabels,
		ModerationComment: out.Review.ReviewResult.ModerationComment,
	}, nil
}

// SumsubResultStatus 把 Sumsub 的 reviewStatus / reviewAnswer 归一化成前端展示状态。
// GREEN 为通过；RED 且 rejectType=RETRY 表示可以重新提交，其余 RED 为拒绝。
func SumsubResultStatus(reviewStatus, reviewAnswer, rejectType string) string {
	switch strings.ToUpper(reviewAnswer) {
	case "GREEN":
		return "approved"
	case "RED":
		if strings.EqualFold(rejectType, "RETRY") {
			return "resubmission"
		}
		return "rejected"
	}
	switch strings.ToLower(reviewStatus) {
	case "pending", "queued", "prechecked", "onhold", "on_hold":
		return "pending"
	case "completed":
		return "pending"
	}
	return "not_started"
}

// ParseSumsubWebhook 解析回调 JSON。签名校验在 handler 里用 VerifySumsubWebhook 完成。
func ParseSumsubWebhook(body []byte) (*SumsubWebhook, error) {
	var wh SumsubWebhook
	if err := json.Unmarshal(body, &wh); err != nil {
		return nil, fmt.Errorf("解析 Sumsub webhook: %w", err)
	}
	return &wh, nil
}

// VerifySumsubWebhook 按 X-Payload-Digest-Alg 指定的算法校验原始请求体。
// 必须用未反序列化的 raw body，任何 JSON 重新序列化都会让摘要对不上。
func (s *Service) VerifySumsubWebhook(alg, digest string, body []byte) bool {
	if !s.sumsubEnabled || s.sumsub.webhookSecret == "" || digest == "" {
		return false
	}

	var h func() hash.Hash
	switch strings.ToUpper(strings.TrimSpace(alg)) {
	case "", "HMAC_SHA256_HEX":
		h = sha256.New
	case "HMAC_SHA512_HEX":
		h = sha512.New
	case "HMAC_SHA1_HEX":
		h = sha1.New
	default:
		return false
	}

	mac := hmac.New(h, []byte(s.sumsub.webhookSecret))
	mac.Write(body)
	expected := hex.EncodeToString(mac.Sum(nil))
	return hmac.Equal([]byte(expected), []byte(strings.ToLower(strings.TrimSpace(digest))))
}

// do 统一处理签名、发送与错误映射。
func (c *sumsubClient) do(ctx context.Context, method, path string, body []byte, out any) error {
	req, err := http.NewRequestWithContext(ctx, method, c.baseURL+path, bytes.NewReader(body))
	if err != nil {
		return err
	}
	if len(body) > 0 {
		req.Header.Set("Content-Type", "application/json")
	}

	ts := strconv.FormatInt(time.Now().Unix(), 10)
	req.Header.Set("X-App-Token", c.appToken)
	req.Header.Set("X-App-Access-Ts", ts)
	req.Header.Set("X-App-Access-Sig", c.sign(ts, method, path, body))

	resp, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("请求 Sumsub 失败: %w", err)
	}
	defer resp.Body.Close()

	raw, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return fmt.Errorf("读取 Sumsub 响应失败: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		var apiErr struct {
			Description string `json:"description"`
			ErrorName   string `json:"errorName"`
			Code        int    `json:"code"`
		}
		_ = json.Unmarshal(raw, &apiErr)
		// 只有真正的「申请人不存在」才归一化，其余 404（最常见的是 level 名称
		// 不存在）必须把 Sumsub 的 description 带出去，否则排查时只会看到
		// 一句误导性的「applicant 不存在」。
		desc := strings.ToLower(apiErr.Description)
		if resp.StatusCode == http.StatusNotFound &&
			strings.Contains(desc, "applicant") && strings.Contains(desc, "not found") {
			return ErrSumsubApplicantNotFound
		}
		msg := apiErr.Description
		if msg == "" {
			msg = strings.TrimSpace(string(raw))
		}
		if msg == "" {
			msg = resp.Status
		}
		return fmt.Errorf("Sumsub 返回 %d: %s", resp.StatusCode, msg)
	}

	if out == nil {
		return nil
	}
	if err := json.Unmarshal(raw, out); err != nil {
		return fmt.Errorf("解析 Sumsub 响应失败: %w", err)
	}
	return nil
}

// sign 生成 X-App-Access-Sig，返回小写 hex。
func (c *sumsubClient) sign(ts, method, path string, body []byte) string {
	payload := ts + strings.ToUpper(method) + path + string(body)
	mac := hmac.New(sha256.New, []byte(c.secretKey))
	mac.Write([]byte(payload))
	return hex.EncodeToString(mac.Sum(nil))
}
