package websearch

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
)

const (
	bingEndpoint    = "https://serpapi.com/search.json"
	serperEndpoint  = "https://google.serper.dev/search"
	serperKeyHeader = "X-API-KEY"
)

// serperRequest 映射 providerSerper 搜索请求的 q 字段。
type serperRequest struct {
	Query string `json:"q"`
}

// bing 通过 SerpApi 的 providerBing 引擎读取自然搜索结果。
type bing struct{}

// request 使用标准 URL 编码构造 providerBing 搜索参数。
func (bing) request(ctx context.Context, query, key string) (*http.Request, error) {
	address := bingEndpoint + "?" + url.Values{"q": {query}, "engine": {providerBing}, "api_key": {key}}.Encode()
	return http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
}

// decode 保留 SerpApi 自然结果和成功 HTTP 状态下的搜索错误。
func (bing) decode(body []byte) (Response, error) {
	var payload struct {
		Results  []source        `json:"organic_results"`
		Error    json.RawMessage `json:"error"`
		Metadata struct {
			Status string `json:"status"`
		} `json:"search_metadata"`
	}
	if err := decodeJSON(providerBing, body, &payload); err != nil {
		return Response{}, err
	}
	result := sources(payload.Results)
	if err := apiError(providerBing, payload.Error, body); err != nil {
		return result, err
	}
	if payload.Metadata.Status != "Success" {
		return result, fmt.Errorf("bing search response is not successful: %s", body)
	}
	return result, nil
}

// keyFailure 判断 SerpApi 鉴权与账户权限错误。
func (bing) keyFailure(status int) bool {
	return status == http.StatusUnauthorized || status == http.StatusForbidden || status == http.StatusPaymentRequired
}

// serper 适配 providerSerper Google Search。
type serper struct{}

// request 构造使用 X-API-KEY 的 providerSerper 搜索请求。
func (serper) request(ctx context.Context, query, key string) (*http.Request, error) {
	return jsonRequest(ctx, serperEndpoint, serperRequest{Query: query}, key, serperKeyHeader)
}

// decode 读取 providerSerper 自然结果，并识别业务错误或无效响应。
func (serper) decode(body []byte) (Response, error) {
	var payload struct {
		Results    []source        `json:"organic"`
		Error      json.RawMessage `json:"error"`
		Message    string          `json:"message"`
		Parameters json.RawMessage `json:"searchParameters"`
	}
	if err := decodeJSON(providerSerper, body, &payload); err != nil {
		return Response{}, err
	}
	result := sources(payload.Results)
	if err := apiError(providerSerper, payload.Error, body); err != nil {
		return result, err
	}
	if payload.Message != "" || (payload.Results == nil && len(payload.Parameters) == 0) {
		return result, fmt.Errorf("serper search API error: %s", body)
	}
	return result, nil
}

// keyFailure 判断 providerSerper 鉴权与额度错误。
func (serper) keyFailure(status int) bool {
	return status == http.StatusUnauthorized || status == http.StatusForbidden || status == http.StatusPaymentRequired
}

// searxng 适配用户配置的 JSON Search API。
type searxng struct{ endpoint string }

// request 构造 providerSearXNG JSON 查询，保留实例的部署路径前缀。
func (s searxng) request(ctx context.Context, query, _ string) (*http.Request, error) {
	address, err := url.Parse(s.endpoint)
	if err != nil {
		return nil, err
	}
	parameters := address.Query()
	parameters.Set("q", query)
	parameters.Set("format", "json")
	address.RawQuery = parameters.Encode()
	return http.NewRequestWithContext(ctx, http.MethodGet, address.String(), nil)
}

// decode 读取 providerSearXNG 来源和上游引擎的部分失败说明。
func (searxng) decode(body []byte) (Response, error) {
	var payload struct {
		Results      []source        `json:"results"`
		Unresponsive json.RawMessage `json:"unresponsive_engines"`
	}
	if err := decodeJSON(providerSearXNG, body, &payload); err != nil {
		return Response{}, err
	}
	result := sources(payload.Results)
	if payload.Results == nil {
		return result, fmt.Errorf("searxng search response is missing results: %s", body)
	}
	if len(payload.Unresponsive) > 0 && string(payload.Unresponsive) != "[]" && string(payload.Unresponsive) != "null" {
		result.Warning = "unresponsive engines: " + string(payload.Unresponsive)
	}
	return result, nil
}

// keyFailure 对无 Key 的 providerSearXNG 保留 HTTP 配置与实例错误。
func (searxng) keyFailure(int) bool { return false }
