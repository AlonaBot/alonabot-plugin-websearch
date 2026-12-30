// Package bing 适配 Bing 搜索服务。
package bing

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"

	"github.com/AlonaBot/alonabot-plugin-websearch/internal/provider/protocol"
)

// Name 是配置和搜索结果使用的提供商标识。
const Name = "bing"

const bingEndpoint = "https://serpapi.com/search.json"

// searchResponse 映射服务返回的搜索响应。
type searchResponse struct {
	Results  []protocol.Source `json:"organic_results"`
	Error    json.RawMessage   `json:"error"`
	Metadata searchMetadata    `json:"search_metadata"`
}

// searchMetadata 保留 SerpApi 返回的搜索状态。
type searchMetadata struct {
	Status string `json:"status"`
}

// Client 通过 SerpApi 的 Bing 引擎读取自然搜索结果。
type Client struct{}

// Request 使用标准 URL 编码构造 Bing 搜索参数。
func (Client) Request(ctx context.Context, query, key string) (*http.Request, error) {
	address := bingEndpoint + "?" + url.Values{"q": {query}, "engine": {Name}, "api_key": {key}}.Encode()
	return http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
}

// Decode 保留 SerpApi 自然结果和成功 HTTP 状态下的搜索错误。
func (Client) Decode(body []byte) (protocol.Response, error) {
	var payload searchResponse
	if err := protocol.DecodeJSON(Name, body, &payload); err != nil {
		return protocol.Response{}, err
	}
	result := protocol.Sources(payload.Results)
	if err := protocol.APIError(Name, payload.Error, body); err != nil {
		return result, err
	}
	if payload.Metadata.Status != "Success" {
		return result, fmt.Errorf("bing search response is not successful: %s", body)
	}
	return result, nil
}

// KeyFailure 判断 SerpApi 鉴权与账户权限错误。
func (Client) KeyFailure(status int) bool {
	return status == http.StatusUnauthorized || status == http.StatusForbidden || status == http.StatusPaymentRequired
}
