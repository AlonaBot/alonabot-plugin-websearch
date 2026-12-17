package search

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"unicode/utf8"
)

const (
	firecrawlEndpoint       = "https://api.firecrawl.dev/v2/search"
	tavilyEndpoint          = "https://api.tavily.com/search"
	deepseekEndpoint        = "https://api.deepseek.com/v1/tools/search"
	deepseekQueryCharacters = 128
	tavilyQuotaStatus       = 432
	tavilySpendingStatus    = 433
)

// firecrawl 适配 Firecrawl v2 Web Search。
type firecrawl struct{}

// request 构造 Firecrawl 搜索请求。
func (firecrawl) request(ctx context.Context, query, key string) (*http.Request, error) {
	return jsonRequest(ctx, firecrawlEndpoint, queryRequest{Query: query}, key, authorizationHeader)
}

// decode 读取 Web 结果与服务警告，并保留 success=false 的部分结果。
func (firecrawl) decode(body []byte) (Response, error) {
	var payload struct {
		Success bool `json:"success"`
		Data    struct {
			Web []source `json:"web"`
		} `json:"data"`
		Warning string `json:"warning"`
	}
	if err := decodeJSON(Firecrawl, body, &payload); err != nil {
		return Response{}, err
	}
	result := sources(payload.Data.Web)
	result.Warning = payload.Warning
	if !payload.Success {
		return result, fmt.Errorf("firecrawl search API error: %s", body)
	}
	if payload.Data.Web == nil {
		return result, fmt.Errorf("firecrawl search response is missing web results: %s", body)
	}
	return result, nil
}

// keyFailure 判断 Firecrawl 鉴权与账户额度错误。
func (firecrawl) keyFailure(status int) bool {
	return status == http.StatusUnauthorized || status == http.StatusForbidden || status == http.StatusPaymentRequired
}

// tavily 适配 Tavily Search。
type tavily struct{}

// request 构造 Tavily 搜索请求。
func (tavily) request(ctx context.Context, query, key string) (*http.Request, error) {
	return jsonRequest(ctx, tavilyEndpoint, queryRequest{Query: query}, key, authorizationHeader)
}

// decode 读取 Tavily 摘要和可用的 raw_content。
func (tavily) decode(body []byte) (Response, error) {
	var payload struct {
		Results []source        `json:"results"`
		Error   json.RawMessage `json:"error"`
	}
	if err := decodeJSON(Tavily, body, &payload); err != nil {
		return Response{}, err
	}
	result := sources(payload.Results)
	if err := apiError(Tavily, payload.Error, body); err != nil {
		return result, err
	}
	if payload.Results == nil {
		return result, fmt.Errorf("tavily search response is missing results: %s", body)
	}
	return result, nil
}

// keyFailure 判断 Tavily 鉴权、Key 配额与支出上限错误。
func (tavily) keyFailure(status int) bool {
	return status == http.StatusUnauthorized || status == http.StatusForbidden || status == tavilyQuotaStatus || status == tavilySpendingStatus
}

// deepseek 适配独立 DeepSeek Search API。
type deepseek struct{}

// request 遵循 DeepSeek 搜索表达式的 Unicode 字符上限。
func (deepseek) request(ctx context.Context, query, key string) (*http.Request, error) {
	if utf8.RuneCountInString(query) > deepseekQueryCharacters {
		return nil, fmt.Errorf("deepseek query must contain at most %d Unicode characters", deepseekQueryCharacters)
	}
	return jsonRequest(ctx, deepseekEndpoint, queryRequest{Query: query}, key, authorizationHeader)
}

// decode 优先保留适合模型阅读的长摘要，并读取已有正文。
func (deepseek) decode(body []byte) (Response, error) {
	var payload struct {
		Results []source        `json:"results"`
		Error   json.RawMessage `json:"error"`
	}
	if err := decodeJSON(DeepSeek, body, &payload); err != nil {
		return Response{}, err
	}
	result := sources(payload.Results)
	if err := apiError(DeepSeek, payload.Error, body); err != nil {
		return result, err
	}
	if payload.Results == nil {
		return result, fmt.Errorf("deepseek search response is missing results: %s", body)
	}
	return result, nil
}

// keyFailure 判断 DeepSeek 鉴权与余额错误。
func (deepseek) keyFailure(status int) bool {
	return status == http.StatusUnauthorized || status == http.StatusPaymentRequired
}
