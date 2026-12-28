package service

import (
	"fmt"
	"io"
	"net/http"
	"net/url"
)

// 汇率数据源：Frankfurter（聚合欧洲央行 ECB 每日参考汇率），免费、无需鉴权。
// 本服务仅代理 USD→CNY 一个币种对，from/to 写死，不暴露其他币种。
const fxBaseURL = "https://api.frankfurter.dev/v1"

// FxUSDCNY 读取 USD→CNY 汇率，path 为上游子路径（如 "/latest" 或 "/2026-08-12..2026-09-11"），
// 返回上游原始响应体与状态码。
func (s *Service) FxUSDCNY(path string) ([]byte, int, error) {
	q := url.Values{}
	q.Set("from", "USD")
	q.Set("to", "CNY")
	u := fxBaseURL + path + "?" + q.Encode()

	resp, err := s.fxClient.Get(u)
	if err != nil {
		return nil, http.StatusBadGateway, fmt.Errorf("请求汇率上游失败: %w", err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, http.StatusBadGateway, fmt.Errorf("读取汇率上游响应失败: %w", err)
	}
	return body, resp.StatusCode, nil
}
