// Package serper 适配 Serper 搜索服务。
package serper

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/AlonaBot/alonabot-plugin-websearch/internal/provider/protocol"
)

// Name 是配置和搜索结果使用的提供商标识。
const Name = "serper"

const serperEndpoint = "https://google.serper.dev/search"
const serperKeyHeader = "X-API-KEY"

// serperRequest 映射 Serper 搜索请求的 q 字段。
type serperRequest struct {
	Query string `json:"q"`
}

// searchResponse 映射服务返回的搜索响应。
type searchResponse struct {
	Results    []protocol.Source `json:"organic"`
	Error      json.RawMessage   `json:"error"`
	Message    string            `json:"message"`
	Parameters json.RawMessage   `json:"searchParameters"`
}

// Client 适配 Serper Google Search。
type Client struct{}

// Request 构造使用 X-API-KEY 的 Serper 搜索请求。
func (Client) Request(ctx context.Context, query, key string) (*http.Request, error) {
	return protocol.JSONRequest(ctx, serperEndpoint, serperRequest{Query: query}, key, serperKeyHeader)
}

// Decode 读取 Serper 自然结果，并识别业务错误或无效响应。
func (Client) Decode(body []byte) (protocol.Response, error) {
	var payload searchResponse
	if err := protocol.DecodeJSON(Name, body, &payload); err != nil {
		return protocol.Response{}, err
	}
	result := protocol.Sources(payload.Results)
	if err := protocol.APIError(Name, payload.Error, body); err != nil {
		return result, err
	}
	if payload.Message != "" || (payload.Results == nil && len(payload.Parameters) == 0) {
		return result, fmt.Errorf("serper search API error: %s", body)
	}
	return result, nil
}

// KeyFailure 判断 Serper 鉴权与额度错误。
func (Client) KeyFailure(status int) bool {
	return status == http.StatusUnauthorized || status == http.StatusForbidden || status == http.StatusPaymentRequired
}
