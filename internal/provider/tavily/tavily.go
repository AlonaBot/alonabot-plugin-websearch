// Package tavily 适配 Tavily 搜索服务。
package tavily

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/AlonaBot/alonabot-plugin-websearch/internal/provider/protocol"
)

// Name 是配置和搜索结果使用的提供商标识。
const Name = "tavily"

const tavilyEndpoint = "https://api.tavily.com/search"
const tavilyQuotaStatus = 432
const tavilySpendingStatus = 433

// searchResponse 映射服务返回的搜索响应。
type searchResponse struct {
	Results []protocol.Source `json:"results"`
	Error   json.RawMessage   `json:"error"`
}

// Client 适配 Tavily Search。
type Client struct{}

// Request 构造 Tavily 搜索请求。
func (Client) Request(ctx context.Context, query, key string) (*http.Request, error) {
	return protocol.JSONRequest(ctx, tavilyEndpoint, protocol.QueryRequest{Query: query}, key, protocol.AuthorizationHeader)
}

// Decode 读取 Tavily 摘要和可用的 raw_content。
func (Client) Decode(body []byte) (protocol.Response, error) {
	var payload searchResponse
	if err := protocol.DecodeJSON(Name, body, &payload); err != nil {
		return protocol.Response{}, err
	}
	result := protocol.Sources(payload.Results)
	if err := protocol.APIError(Name, payload.Error, body); err != nil {
		return result, err
	}
	if payload.Results == nil {
		return result, fmt.Errorf("tavily search response is missing results: %s", body)
	}
	return result, nil
}

// KeyFailure 判断 Tavily 鉴权、Key 配额与支出上限错误。
func (Client) KeyFailure(status int) bool {
	return status == http.StatusUnauthorized || status == http.StatusForbidden || status == tavilyQuotaStatus || status == tavilySpendingStatus
}
