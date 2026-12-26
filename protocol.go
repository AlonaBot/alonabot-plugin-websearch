package websearch

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
)

const authorizationHeader = "Authorization"

// queryRequest 表示使用 query 字段的搜索 API 请求。
type queryRequest struct {
	Query string `json:"query"`
}

// jsonRequest 构造遵循调用上下文的 JSON 搜索请求。
func jsonRequest(ctx context.Context, endpoint string, payload any, key, header string) (*http.Request, error) {
	body, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("encode search request: %w", err)
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	request.Header.Set("Content-Type", "application/json")
	if header == authorizationHeader {
		key = "Bearer " + key
	}
	request.Header.Set(header, key)
	return request, nil
}

// decodeJSON 保留 JSON 解析原因和提供商完整响应。
func decodeJSON(provider string, body []byte, output any) error {
	if err := json.Unmarshal(body, output); err != nil {
		return fmt.Errorf("decode %s search response: %w; response: %s", provider, err, body)
	}
	return nil
}
