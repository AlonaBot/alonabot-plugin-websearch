// Package provider 集中选择搜索服务及其配置字段和凭据要求。
package provider

import (
	"context"
	"fmt"
	"net/http"

	"github.com/AlonaBot/alonabot-plugin-websearch/internal/provider/anysearch"
	"github.com/AlonaBot/alonabot-plugin-websearch/internal/provider/bing"
	"github.com/AlonaBot/alonabot-plugin-websearch/internal/provider/deepseek"
	"github.com/AlonaBot/alonabot-plugin-websearch/internal/provider/firecrawl"
	"github.com/AlonaBot/alonabot-plugin-websearch/internal/provider/protocol"
	"github.com/AlonaBot/alonabot-plugin-websearch/internal/provider/searxng"
	"github.com/AlonaBot/alonabot-plugin-websearch/internal/provider/serper"
	"github.com/AlonaBot/alonabot-plugin-websearch/internal/provider/tavily"
)

const (
	// Firecrawl 选择 Firecrawl Search API。
	Firecrawl = firecrawl.Name
	// Tavily 选择 Tavily Search API。
	Tavily = tavily.Name
	// DeepSeek 选择 DeepSeek 独立 Search API。
	DeepSeek = deepseek.Name
	// Bing 选择 SerpApi 的 Bing 引擎。
	Bing = bing.Name
	// Serper 选择 Serper Google Search API。
	Serper = serper.Name
	// SearXNG 选择开放 JSON 搜索的 SearXNG 实例。
	SearXNG = searxng.Name
	// AnySearch 选择支持免 Key 匿名访问的 AnySearch Search API。
	AnySearch = anysearch.Name
)

// Strategy 将提供商的 HTTP 请求和结果协议接入统一执行层。
type Strategy interface {
	Request(context.Context, string, string) (*http.Request, error)
	Decode([]byte) (protocol.Response, error)
	KeyFailure(int) bool
}

// Service 将执行策略与发起请求前的密钥要求绑定。
type Service struct {
	Strategy    Strategy
	RequiresKey bool
}

// services 只共享无状态客户端，实例地址随当前 Profile 单独解析。
var services = map[string]Service{
	Firecrawl: {Strategy: firecrawl.Client{}, RequiresKey: true},
	Tavily:    {Strategy: tavily.Client{}, RequiresKey: true},
	DeepSeek:  {Strategy: deepseek.Client{}, RequiresKey: true},
	Bing:      {Strategy: bing.Client{}, RequiresKey: true},
	Serper:    {Strategy: serper.Client{}, RequiresKey: true},
	AnySearch: {Strategy: anysearch.Client{}},
}

// Fields 仅返回已声明的配置路径，未知提供商由 Select 报错。
func Fields(name string) (keys, baseURL string) {
	if name == SearXNG {
		return "", "searxng_base_url"
	}
	if _, ok := services[name]; ok {
		return name + "_api_keys", ""
	}
	return "", ""
}

// Select 在搜索前按当前实例地址构造客户端，保留地址校验错误。
func Select(name, baseURL string) (Service, error) {
	if name == SearXNG {
		client, err := searxng.New(baseURL)
		if err != nil {
			return Service{}, err
		}
		return Service{Strategy: client}, nil
	}
	service, ok := services[name]
	if !ok {
		return Service{}, fmt.Errorf("unknown web search provider %q", name)
	}
	return service, nil
}
