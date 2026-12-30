// Package deepseek 适配 DeepSeek 搜索服务。
package deepseek

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"unicode/utf8"

	"github.com/AlonaBot/alonabot-plugin-websearch/internal/provider/protocol"
)

// Name 是配置和搜索结果使用的提供商标识。
const Name = "deepseek"

const deepseekEndpoint = "https://api.deepseek.com/v1/tools/search"
const deepseekQueryCharacters = 128

// searchResponse 映射服务返回的搜索响应。
type searchResponse struct {
	Results []protocol.Source `json:"results"`
	Error   json.RawMessage   `json:"error"`
}

// Client 适配独立 DeepSeek Search API。
type Client struct{}

// Request 遵循 DeepSeek 搜索表达式的 Unicode 字符上限。
func (Client) Request(ctx context.Context, query, key string) (*http.Request, error) {
	if utf8.RuneCountInString(query) > deepseekQueryCharacters {
		return nil, fmt.Errorf("deepseek query must contain at most %d Unicode characters", deepseekQueryCharacters)
	}
	return protocol.JSONRequest(ctx, deepseekEndpoint, protocol.QueryRequest{Query: query}, key, protocol.AuthorizationHeader)
}

// Decode 优先保留适合模型阅读的长摘要，并读取已有正文。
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
		return result, fmt.Errorf("deepseek search response is missing results: %s", body)
	}
	return result, nil
}

// KeyFailure 判断 DeepSeek 鉴权与余额错误。
func (Client) KeyFailure(status int) bool {
	return status == http.StatusUnauthorized || status == http.StatusPaymentRequired
}
