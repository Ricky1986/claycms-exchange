package service

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func testSumsubService() *Service {
	return &Service{
		sumsub: &sumsubClient{
			baseURL:       "https://api.sumsub.com",
			appToken:      "sbx:test-token",
			secretKey:     "test-secret",
			webhookSecret: "test-secret",
			levelName:     "basic-kyc-level",
			http:          http.DefaultClient,
		},
		sumsubEnabled: true,
	}
}

// 签名串必须严格是 ts + METHOD + path(含 query) + raw body。
func TestSumsubSign(t *testing.T) {
	c := testSumsubService().sumsub
	got := c.sign(
		"1607551635",
		"POST",
		"/resources/accessTokens/sdk",
		[]byte(`{"userId":"42","levelName":"basic-kyc-level","ttlInSecs":600}`),
	)
	const want = "b4683ff4a76e63940b881c4916fa927a1f5d41ba0747abcac82ed9f6a1a64cdb"
	if got != want {
		t.Fatalf("sign = %s, want %s", got, want)
	}
}

func TestVerifySumsubWebhook(t *testing.T) {
	svc := testSumsubService()
	body := []byte(`{"type":"applicantReviewed","applicantId":"app-1","externalUserId":"42","reviewStatus":"completed","reviewResult":{"reviewAnswer":"GREEN"}}`)

	cases := []struct {
		name   string
		alg    string
		digest string
		want   bool
	}{
		{"sha256 默认算法", "HMAC_SHA256_HEX", "b458f5f67d5bf8acdff7e1e38bead848a4485461c656390d1f656ae6b78d5d4e", true},
		{"sha512", "HMAC_SHA512_HEX", "2d1d8866ad9c50e9a0d2d0a5966a9a4bdaad7242352e75ff790f3da99e30a028027810fad1cf3e92d862907ea326812f54e7701326fca3957915b6cd96b17080", true},
		{"sha1", "HMAC_SHA1_HEX", "305aece190ff35626895e887c244b5099b016aa1", true},
		{"摘要不匹配", "HMAC_SHA256_HEX", "deadbeef", false},
		{"未知算法", "MD5", "deadbeef", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := svc.VerifySumsubWebhook(tc.alg, tc.digest, body); got != tc.want {
				t.Fatalf("VerifySumsubWebhook(%q) = %v, want %v", tc.alg, got, tc.want)
			}
		})
	}

	// 少一个字节的请求体也必须验签失败，防止把「前缀相同」当成同一份内容。
	if svc.VerifySumsubWebhook("HMAC_SHA256_HEX", "b458f5f67d5bf8acdff7e1e38bead848a4485461c656390d1f656ae6b78d5d4e", body[:len(body)-1]) {
		t.Fatal("篡改后的 body 不应通过验签")
	}
}

func TestSumsubResultStatus(t *testing.T) {
	cases := []struct {
		reviewStatus, answer, rejectType, want string
	}{
		{"completed", "GREEN", "", "approved"},
		{"completed", "RED", "FINAL", "rejected"},
		{"completed", "RED", "RETRY", "resubmission"},
		{"pending", "", "", "pending"},
		{"onHold", "", "", "pending"},
		{"init", "", "", "not_started"},
		{"", "", "", "not_started"},
	}
	for _, tc := range cases {
		if got := SumsubResultStatus(tc.reviewStatus, tc.answer, tc.rejectType); got != tc.want {
			t.Errorf("SumsubResultStatus(%q,%q,%q) = %q, want %q", tc.reviewStatus, tc.answer, tc.rejectType, got, tc.want)
		}
	}
}

// 用 httptest 校验实际发出的路径、请求头与签名，避免只有单元测试的签名函数正确、
// 真正请求却拼错 path。
func TestSumsubCreateTokenRequest(t *testing.T) {
	const secret = "test-secret"
	var gotPath, gotBody, gotToken, gotSig string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		gotToken = r.Header.Get("X-App-Token")
		raw, _ := io.ReadAll(r.Body)
		gotBody = string(raw)
		ts := r.Header.Get("X-App-Access-Ts")
		mac := hmac.New(sha256.New, []byte(secret))
		mac.Write([]byte(ts + r.Method + r.URL.RequestURI() + gotBody))
		gotSig = hex.EncodeToString(mac.Sum(nil))
		if want := r.Header.Get("X-App-Access-Sig"); want != gotSig {
			t.Errorf("实际请求签名 %s 与独立计算 %s 不一致", want, gotSig)
		}
		_, _ = w.Write([]byte(`{"token":"tok-1","userId":"42"}`))
	}))
	defer srv.Close()

	svc := testSumsubService()
	svc.sumsub.baseURL = srv.URL

	token, err := svc.SumsubCreateToken(context.Background(), 42, "demo@example.com")
	if err != nil {
		t.Fatalf("SumsubCreateToken: %v", err)
	}
	if token != "tok-1" {
		t.Fatalf("token = %q", token)
	}
	if gotPath != "/resources/accessTokens/sdk" {
		t.Fatalf("path = %q", gotPath)
	}
	if gotToken != "sbx:test-token" {
		t.Fatalf("X-App-Token = %q", gotToken)
	}
	if gotBody != `{"userId":"42","levelName":"basic-kyc-level","ttlInSecs":600,"applicantIdentifiers":{"email":"demo@example.com"}}` {
		t.Fatalf("body = %s", gotBody)
	}
}

func TestSumsubFetchStatusPath(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.EscapedPath() != "/resources/applicants/-;externalUserId=42/one" {
			t.Errorf("path = %q", r.URL.EscapedPath())
		}
		_, _ = w.Write([]byte(`{"id":"app-1","externalUserId":"42","review":{"reviewStatus":"completed","reviewResult":{"reviewAnswer":"RED","reviewRejectType":"RETRY","rejectLabels":["BAD_PHOTO"]}}}`))
	}))
	defer srv.Close()

	svc := testSumsubService()
	svc.sumsub.baseURL = srv.URL

	st, err := svc.SumsubFetchStatus(context.Background(), 42)
	if err != nil {
		t.Fatalf("SumsubFetchStatus: %v", err)
	}
	if st.ApplicantID != "app-1" || st.ReviewAnswer != "RED" || st.ReviewRejectType != "RETRY" {
		t.Fatalf("unexpected status: %+v", st)
	}
	if got := SumsubResultStatus(st.ReviewStatus, st.ReviewAnswer, st.ReviewRejectType); got != "resubmission" {
		t.Fatalf("status = %q", got)
	}
}
