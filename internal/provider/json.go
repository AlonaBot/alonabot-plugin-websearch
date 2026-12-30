package provider

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
)

// AuthorizationHeader 指定 Bearer 凭据使用的请求头。
const AuthorizationHeader = "Authorization"

// QueryRequest 表示使用 query 字段的搜索 API 请求。
type QueryRequest struct {
	Query string `json:"query"`
}

// JSONRequest 构造遵循调用上下文的 JSON 搜索请求，未提供密钥时跳过鉴权请求头。
func JSONRequest(ctx context.Context, endpoint string, payload any, key, header string) (*http.Request, error) {
	body, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("encode search request: %w", err)
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	request.Header.Set("Content-Type", "application/json")
	if header != "" && key != "" {
		if header == AuthorizationHeader {
			key = "Bearer " + key
		}
		request.Header.Set(header, key)
	}
	return request, nil
}

// DecodeJSON 保留 JSON 解析原因和提供商完整响应。
func DecodeJSON(provider string, body []byte, output any) error {
	if err := json.Unmarshal(body, output); err != nil {
		return fmt.Errorf("decode %s search response: %w; response: %s", provider, err, body)
	}
	return nil
}
