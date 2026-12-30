// Package provider 定义搜索服务的请求、解码契约和统一结果。
package provider

import (
	"context"
	"net/http"
)

const (
	// Firecrawl 选择 Firecrawl Search API。
	Firecrawl = "firecrawl"
	// Tavily 选择 Tavily Search API。
	Tavily = "tavily"
	// DeepSeek 选择 DeepSeek 独立 Search API。
	DeepSeek = "deepseek"
	// Bing 选择 SerpApi 的 Bing 引擎。
	Bing = "bing"
	// Serper 选择 Serper Google Search API。
	Serper = "serper"
	// SearXNG 选择开放 JSON 搜索的 SearXNG 实例。
	SearXNG = "searxng"
	// AnySearch 选择支持免 Key 匿名访问的 AnySearch Search API。
	AnySearch = "anysearch"
)

// Result 保留一个来源的搜索摘要和提供商已返回的正文。
type Result struct {
	Index   int    `json:"index"`
	Title   string `json:"title"`
	URL     string `json:"url"`
	Snippet string `json:"snippet"`
	Content string `json:"content,omitempty"`
}

// Response 返回按提供商顺序排列的来源，Warning 保留服务给出的部分成功说明。
type Response struct {
	Provider string   `json:"provider"`
	Query    string   `json:"query"`
	Results  []Result `json:"results"`
	Warning  string   `json:"warning,omitempty"`
}

// Strategy 将提供商的 HTTP 请求和结果协议接入统一执行层。
type Strategy interface {
	Request(context.Context, string, string) (*http.Request, error)
	Decode([]byte) (Response, error)
	KeyFailure(int) bool
}
