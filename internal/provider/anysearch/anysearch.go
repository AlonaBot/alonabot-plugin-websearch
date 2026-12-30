// Package anysearch 适配 AnySearch 搜索服务。
package anysearch

import (
	"context"
	"fmt"
	"net/http"

	"github.com/AlonaBot/alonabot-plugin-websearch/internal/provider/protocol"
)

// Name 是配置和搜索结果使用的提供商标识。
const Name = "anysearch"

const anysearchEndpoint = "https://api.anysearch.com/v1/search"

// searchResponse 映射服务返回的搜索响应。
type searchResponse struct {
	Code    *int          `json:"code"`
	Message string        `json:"message"`
	Data    searchResults `json:"data"`
}

// searchResults 读取 data 下的网页来源。
type searchResults struct {
	Results []protocol.Source `json:"results"`
}

// Client 适配 AnySearch Search API，支持免 Key 匿名访问与可选 Bearer Key。
type Client struct{}

// Request 构造 AnySearch 搜索请求，未提供密钥时省略 Authorization 头以使用匿名额度。
func (Client) Request(ctx context.Context, query, key string) (*http.Request, error) {
	request, err := protocol.JSONRequest(ctx, anysearchEndpoint, protocol.QueryRequest{Query: query}, key, protocol.AuthorizationHeader)
	if err != nil {
		return nil, err
	}
	request.Header.Set("Accept", "application/json")
	return request, nil
}

// Decode 读取 AnySearch 来源，校验业务状态码并保留已解码的部分结果。
func (Client) Decode(body []byte) (protocol.Response, error) {
	var payload searchResponse
	if err := protocol.DecodeJSON(Name, body, &payload); err != nil {
		return protocol.Response{}, err
	}
	result := protocol.Sources(payload.Data.Results)
	if payload.Code == nil {
		return result, fmt.Errorf("anysearch search response is missing code: %s", body)
	}
	if *payload.Code != 0 {
		return result, fmt.Errorf("anysearch search API error: %s", body)
	}
	if payload.Data.Results == nil {
		return result, fmt.Errorf("anysearch search response is missing results: %s", body)
	}
	return result, nil
}

// KeyFailure 判断 AnySearch 鉴权与额度错误，便于多 Key 配置下切换凭据。
func (Client) KeyFailure(status int) bool {
	return status == http.StatusUnauthorized || status == http.StatusForbidden || status == http.StatusPaymentRequired
}
