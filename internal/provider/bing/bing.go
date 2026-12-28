// Package bing 适配 Bing 搜索服务。
package bing

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"

	"github.com/AlonaBot/alonabot-plugin-websearch/internal/provider"
)

const bingEndpoint = "https://serpapi.com/search.json"

// Client 通过 SerpApi 的 Bing 引擎读取自然搜索结果。
type Client struct{}

// Request 使用标准 URL 编码构造 Bing 搜索参数。
func (Client) Request(ctx context.Context, query, key string) (*http.Request, error) {
	address := bingEndpoint + "?" + url.Values{"q": {query}, "engine": {provider.Bing}, "api_key": {key}}.Encode()
	return http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
}

// Decode 保留 SerpApi 自然结果和成功 HTTP 状态下的搜索错误。
func (Client) Decode(body []byte) (provider.Response, error) {
	var payload struct {
		Results  []provider.Source `json:"organic_results"`
		Error    json.RawMessage   `json:"error"`
		Metadata struct {
			Status string `json:"status"`
		} `json:"search_metadata"`
	}
	if err := provider.DecodeJSON(provider.Bing, body, &payload); err != nil {
		return provider.Response{}, err
	}
	result := provider.Sources(payload.Results)
	if err := provider.APIError(provider.Bing, payload.Error, body); err != nil {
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
