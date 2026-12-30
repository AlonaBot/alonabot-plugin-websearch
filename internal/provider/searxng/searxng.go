// Package searxng 适配 SearXNG 搜索服务。
package searxng

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"

	"github.com/AlonaBot/AlonaBot/sdk/errcode"
	"github.com/AlonaBot/alonabot-plugin-websearch/internal/provider/protocol"
)

// Name 是配置和搜索结果使用的提供商标识。
const Name = "searxng"

// searchResponse 映射服务返回的搜索响应。
type searchResponse struct {
	Results      []protocol.Source `json:"results"`
	Unresponsive json.RawMessage   `json:"unresponsive_engines"`
}

// Client 适配用户配置的 JSON Search API。
type Client struct{ endpoint string }

// New 校验实例地址并保留部署路径前缀。
func New(baseURL string) (*Client, error) {
	address, err := url.Parse(baseURL)
	if err != nil {
		return nil, fmt.Errorf("parse searxng_base_url: %w", err)
	}
	if (address.Scheme != "http" && address.Scheme != "https") || address.Host == "" || address.User != nil {
		return nil, errcode.FailedPrecondition.New("searxng_base_url must be an HTTP or HTTPS service URL without embedded credentials")
	}
	endpoint, err := url.JoinPath(baseURL, "search")
	if err != nil {
		return nil, fmt.Errorf("build searxng search URL: %w", err)
	}
	return &Client{endpoint: endpoint}, nil
}

// Request 构造 SearXNG JSON 查询，保留实例的部署路径前缀。
func (s Client) Request(ctx context.Context, query, _ string) (*http.Request, error) {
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

// Decode 读取 SearXNG 来源和上游引擎的部分失败说明。
func (Client) Decode(body []byte) (protocol.Response, error) {
	var payload searchResponse
	if err := protocol.DecodeJSON(Name, body, &payload); err != nil {
		return protocol.Response{}, err
	}
	result := protocol.Sources(payload.Results)
	if payload.Results == nil {
		return result, fmt.Errorf("searxng search response is missing results: %s", body)
	}
	if len(payload.Unresponsive) > 0 && string(payload.Unresponsive) != "[]" && string(payload.Unresponsive) != "null" {
		result.Warning = "unresponsive engines: " + string(payload.Unresponsive)
	}
	return result, nil
}

// KeyFailure 对无 Key 的 SearXNG 保留 HTTP 配置与实例错误。
func (Client) KeyFailure(int) bool { return false }
