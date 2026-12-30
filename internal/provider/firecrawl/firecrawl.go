// Package firecrawl 适配 Firecrawl 搜索服务。
package firecrawl

import (
	"context"
	"fmt"
	"net/http"

	"github.com/AlonaBot/alonabot-plugin-websearch/internal/provider/protocol"
)

// Name 是配置和搜索结果使用的提供商标识。
const Name = "firecrawl"

const firecrawlEndpoint = "https://api.firecrawl.dev/v2/search"

// searchResponse 映射服务返回的搜索响应。
type searchResponse struct {
	Success bool          `json:"success"`
	Data    searchResults `json:"data"`
	Warning string        `json:"warning"`
}

// searchResults 读取 data 下的网页来源。
type searchResults struct {
	Web []protocol.Source `json:"web"`
}

// Client 适配 Firecrawl v2 Web Search。
type Client struct{}

// Request 构造 Firecrawl 搜索请求。
func (Client) Request(ctx context.Context, query, key string) (*http.Request, error) {
	return protocol.JSONRequest(ctx, firecrawlEndpoint, protocol.QueryRequest{Query: query}, key, protocol.AuthorizationHeader)
}

// Decode 读取 Web 结果与服务警告，并保留 success=false 的部分结果。
func (Client) Decode(body []byte) (protocol.Response, error) {
	var payload searchResponse
	if err := protocol.DecodeJSON(Name, body, &payload); err != nil {
		return protocol.Response{}, err
	}
	result := protocol.Sources(payload.Data.Web)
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
