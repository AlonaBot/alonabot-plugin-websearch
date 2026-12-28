// Package firecrawl 适配 Firecrawl 搜索服务。
package firecrawl

import (
	"context"
	"fmt"
	"net/http"

	"github.com/AlonaBot/alonabot-plugin-websearch/internal/provider"
)

const firecrawlEndpoint = "https://api.firecrawl.dev/v2/search"

// Client 适配 Firecrawl v2 Web Search。
type Client struct{}

// Request 构造 Firecrawl 搜索请求。
func (Client) Request(ctx context.Context, query, key string) (*http.Request, error) {
	return provider.JSONRequest(ctx, firecrawlEndpoint, provider.QueryRequest{Query: query}, key, provider.AuthorizationHeader)
}

// Decode 读取 Web 结果与服务警告，并保留 success=false 的部分结果。
func (Client) Decode(body []byte) (provider.Response, error) {
	var payload struct {
		Success bool `json:"success"`
		Data    struct {
			Web []provider.Source `json:"web"`
		} `json:"data"`
		Warning string `json:"warning"`
	}
	if err := provider.DecodeJSON(provider.Firecrawl, body, &payload); err != nil {
		return provider.Response{}, err
	}
	result := provider.Sources(payload.Data.Web)
	result.Warning = payload.Warning
	if !payload.Success {
		return result, fmt.Errorf("firecrawl search API error: %s", body)
	}
	if payload.Data.Web == nil {
		return result, fmt.Errorf("firecrawl search response is missing web results: %s", body)
	}
	return result, nil
}

// KeyFailure 判断 Firecrawl 鉴权与账户额度错误。
func (Client) KeyFailure(status int) bool {
	return status == http.StatusUnauthorized || status == http.StatusForbidden || status == http.StatusPaymentRequired
}
