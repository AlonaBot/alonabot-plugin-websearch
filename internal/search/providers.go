package search

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"unicode/utf8"
)

const (
	firecrawlEndpoint       = "https://api.firecrawl.dev/v2/search"
	tavilyEndpoint          = "https://api.tavily.com/search"
	deepseekEndpoint        = "https://api.deepseek.com/v1/tools/search"
	bingEndpoint            = "https://serpapi.com/search.json"
	serperEndpoint          = "https://google.serper.dev/search"
	authorizationHeader     = "Authorization"
	serperKeyHeader         = "X-API-KEY"
	deepseekQueryCharacters = 128
	tavilyQuotaStatus       = 432
	tavilySpendingStatus    = 433
)

// selectStrategy 选择已声明的提供商，检查 SearXNG 外部地址的协议与主机。
func selectStrategy(settings Settings) (strategy, error) {
	switch settings.Provider {
	case Firecrawl:
		return firecrawl{}, nil
	case Tavily:
		return tavily{}, nil
	case DeepSeek:
		return deepseek{}, nil
	case Bing:
		return bing{}, nil
	case Serper:
		return serper{}, nil
	case SearXNG:
		address, err := url.Parse(settings.BaseURL)
		if err != nil {
			return nil, fmt.Errorf("parse searxng_base_url: %w", err)
		}
		if (address.Scheme != "http" && address.Scheme != "https") || address.Host == "" || address.User != nil {
			return nil, errors.New("searxng_base_url must be an HTTP or HTTPS service URL without embedded credentials")
		}
		endpoint, err := url.JoinPath(settings.BaseURL, "search")
		if err != nil {
			return nil, fmt.Errorf("build searxng search URL: %w", err)
		}
		return searxng{endpoint: endpoint}, nil
	default:
		return nil, fmt.Errorf("unknown web search provider %q", settings.Provider)
	}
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

// source 读取六种提供商实际返回的来源字段。
type source struct {
	Title       string `json:"title"`
	URL         string `json:"url"`
	Link        string `json:"link"`
	Snippet     string `json:"snippet"`
	Summary     string `json:"summary"`
	Description string `json:"description"`
	Content     string `json:"content"`
	Markdown    string `json:"markdown"`
	RawContent  string `json:"raw_content"`
}

// sources 保留摘要与正文的不同语义，避免 Tavily 内容同时重复出现在两处。
func sources(entries []source) Response {
	response := Response{Results: make([]Result, 0, len(entries))}
	for _, entry := range entries {
		address := entry.URL
		if address == "" {
			address = entry.Link
		}
		snippet := entry.Summary
		if snippet == "" {
			snippet = entry.Snippet
		}
		if snippet == "" {
			snippet = entry.Description
		}
		content := entry.Markdown
		if content == "" {
			content = entry.RawContent
		}
		if snippet == "" {
			snippet = entry.Content
		} else if content == "" {
			content = entry.Content
		}
		response.Results = append(response.Results, Result{Title: entry.Title, URL: address, Snippet: snippet, Content: content})
	}
	return response
}

// apiError 保留成功 HTTP 状态下提供商返回的业务错误全文。
func apiError(provider string, raw json.RawMessage, body []byte) error {
	if len(raw) == 0 || string(raw) == "null" || string(raw) == `""` {
		return nil
	}
	return fmt.Errorf("%s search API error: %s", provider, body)
}

// firecrawl 适配 Firecrawl v2 Web Search。
type firecrawl struct{}

// request 构造 Firecrawl 搜索请求。
func (firecrawl) request(ctx context.Context, query, key string) (*http.Request, error) {
	return jsonRequest(ctx, firecrawlEndpoint, map[string]string{"query": query}, key, authorizationHeader)
}

// decode 读取 Web 结果与服务警告，并保留 success=false 的部分结果。
func (firecrawl) decode(body []byte) (Response, error) {
	var payload struct {
		Success bool `json:"success"`
		Data    struct {
			Web []source `json:"web"`
		} `json:"data"`
		Warning string `json:"warning"`
	}
	if err := decodeJSON(Firecrawl, body, &payload); err != nil {
		return Response{}, err
	}
	result := sources(payload.Data.Web)
	result.Warning = payload.Warning
	if !payload.Success {
		return result, fmt.Errorf("firecrawl search API error: %s", body)
	}
	if payload.Data.Web == nil {
		return result, fmt.Errorf("firecrawl search response is missing web results: %s", body)
	}
	return result, nil
}

// keyFailure 判断 Firecrawl 鉴权与账户额度错误。
func (firecrawl) keyFailure(status int) bool {
	return status == http.StatusUnauthorized || status == http.StatusForbidden || status == http.StatusPaymentRequired
}

// tavily 适配 Tavily Search。
type tavily struct{}

// request 构造 Tavily 搜索请求。
func (tavily) request(ctx context.Context, query, key string) (*http.Request, error) {
	return jsonRequest(ctx, tavilyEndpoint, map[string]string{"query": query}, key, authorizationHeader)
}

// decode 读取 Tavily 摘要和可用的 raw_content。
func (tavily) decode(body []byte) (Response, error) {
	var payload struct {
		Results []source        `json:"results"`
		Error   json.RawMessage `json:"error"`
	}
	if err := decodeJSON(Tavily, body, &payload); err != nil {
		return Response{}, err
	}
	result := sources(payload.Results)
	if err := apiError(Tavily, payload.Error, body); err != nil {
		return result, err
	}
	if payload.Results == nil {
		return result, fmt.Errorf("tavily search response is missing results: %s", body)
	}
	return result, nil
}

// keyFailure 判断 Tavily 鉴权、Key 配额与支出上限错误。
func (tavily) keyFailure(status int) bool {
	return status == http.StatusUnauthorized || status == http.StatusForbidden || status == tavilyQuotaStatus || status == tavilySpendingStatus
}

// deepseek 适配独立 DeepSeek Search API。
type deepseek struct{}

// request 遵循 DeepSeek 搜索表达式的 Unicode 字符上限。
func (deepseek) request(ctx context.Context, query, key string) (*http.Request, error) {
	if utf8.RuneCountInString(query) > deepseekQueryCharacters {
		return nil, fmt.Errorf("deepseek query must contain at most %d Unicode characters", deepseekQueryCharacters)
	}
	return jsonRequest(ctx, deepseekEndpoint, map[string]string{"query": query}, key, authorizationHeader)
}

// decode 优先保留适合模型阅读的长摘要，并读取已有正文。
func (deepseek) decode(body []byte) (Response, error) {
	var payload struct {
		Results []source        `json:"results"`
		Error   json.RawMessage `json:"error"`
	}
	if err := decodeJSON(DeepSeek, body, &payload); err != nil {
		return Response{}, err
	}
	result := sources(payload.Results)
	if err := apiError(DeepSeek, payload.Error, body); err != nil {
		return result, err
	}
	if payload.Results == nil {
		return result, fmt.Errorf("deepseek search response is missing results: %s", body)
	}
	return result, nil
}

// keyFailure 判断 DeepSeek 鉴权与余额错误。
func (deepseek) keyFailure(status int) bool {
	return status == http.StatusUnauthorized || status == http.StatusPaymentRequired
}

// bing 通过 SerpApi 的 Bing 引擎读取自然搜索结果。
type bing struct{}

// request 使用标准 URL 编码构造 Bing 搜索参数。
func (bing) request(ctx context.Context, query, key string) (*http.Request, error) {
	address := bingEndpoint + "?" + url.Values{"q": {query}, "engine": {Bing}, "api_key": {key}}.Encode()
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
	if err := decodeJSON(Bing, body, &payload); err != nil {
		return Response{}, err
	}
	result := sources(payload.Results)
	if err := apiError(Bing, payload.Error, body); err != nil {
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

// serper 适配 Serper Google Search。
type serper struct{}

// request 构造使用 X-API-KEY 的 Serper 搜索请求。
func (serper) request(ctx context.Context, query, key string) (*http.Request, error) {
	return jsonRequest(ctx, serperEndpoint, map[string]string{"q": query}, key, serperKeyHeader)
}

// decode 读取 Serper 自然结果，并识别业务错误或无效响应。
func (serper) decode(body []byte) (Response, error) {
	var payload struct {
		Results    []source        `json:"organic"`
		Error      json.RawMessage `json:"error"`
		Message    string          `json:"message"`
		Parameters json.RawMessage `json:"searchParameters"`
	}
	if err := decodeJSON(Serper, body, &payload); err != nil {
		return Response{}, err
	}
	result := sources(payload.Results)
	if err := apiError(Serper, payload.Error, body); err != nil {
		return result, err
	}
	if payload.Message != "" || (payload.Results == nil && len(payload.Parameters) == 0) {
		return result, fmt.Errorf("serper search API error: %s", body)
	}
	return result, nil
}

// keyFailure 判断 Serper 鉴权与额度错误。
func (serper) keyFailure(status int) bool {
	return status == http.StatusUnauthorized || status == http.StatusForbidden || status == http.StatusPaymentRequired
}

// searxng 适配用户配置的 JSON Search API。
type searxng struct{ endpoint string }

// request 构造 SearXNG JSON 查询，保留实例的部署路径前缀。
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

// decode 读取 SearXNG 来源和上游引擎的部分失败说明。
func (searxng) decode(body []byte) (Response, error) {
	var payload struct {
		Results      []source        `json:"results"`
		Unresponsive json.RawMessage `json:"unresponsive_engines"`
	}
	if err := decodeJSON(SearXNG, body, &payload); err != nil {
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

// keyFailure 对无 Key 的 SearXNG 保留 HTTP 配置与实例错误。
func (searxng) keyFailure(int) bool { return false }
