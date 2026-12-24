// Package websearch 向 Agent 提供统一网页搜索工具和请求级来源引用规则。
package websearch

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/AlonaBot/AlonaBot/sdk"
	"github.com/AlonaBot/AlonaBot/sdk/agent/hook"
	"github.com/AlonaBot/AlonaBot/sdk/config"
	"github.com/AlonaBot/AlonaBot/sdk/errcode"
	"github.com/AlonaBot/AlonaBot/sdk/permission/caller"
	"github.com/AlonaBot/AlonaBot/sdk/tool"
	"github.com/AlonaBot/alonabot-plugin-websearch/internal/search"
)

const (
	// PluginID 固定配置、工具与官方组件入口使用的插件标识。
	PluginID            = "alonabot-plugin-websearch"
	enabledField        = "enabled"
	providerField       = "provider"
	citationsField      = "show_citations"
	retriesField        = "max_retries"
	keysSuffix          = "_api_keys"
	keyField            = "api_key"
	searxngAddressField = "searxng_base_url"
	citationHook        = "websearch_citations"
	citationPrompt      = "When using web search results to answer, cite the supporting source immediately after the relevant claim using a Markdown link. Use the source title and URL returned by the web search tool. Cite only sources that support the claim."
)

// SearchInput 接收模型提供的网页搜索表达式。
type SearchInput struct {
	Query string `json:"query"`
}

// New 创建独立的搜索状态，登记唯一工具与稳定的引用提示 Hook。
func New() *sdk.Plugin { return newPlugin(search.New(&http.Client{})) }

// newPlugin 绑定搜索执行器；每个插件实例拥有独立的轮询游标。
func newPlugin(engine *search.Engine) *sdk.Plugin {
	p := sdk.NewPlugin()
	p.OnConfigLoad(checkConfig)
	p.Tool("web_search").Description("Search the web for current information and return source titles, URLs, summaries and available content").
		Effect(tool.ReadOnly).Permission(caller.Any).DefaultPolicy(tool.DefaultAllow).
		Handle(func(c *sdk.ToolContext, input SearchInput) (search.Response, error) {
			if !c.Config().Bool(enabledField) {
				return search.Response{Provider: c.Config().String(providerField), Query: input.Query, Results: []search.Result{}}, errcode.FailedPrecondition.New("web search is disabled")
			}
			return engine.Search(c, settings(c.Config()), input.Query)
		})
	p.AgentHook(hook.BeforeRequest, citationHook).Handle(func(c *sdk.AgentHookContext, _ hook.RequestInput) (hook.RequestPatch, error) {
		if !c.Config().Bool(enabledField) || !c.Config().Bool(citationsField) {
			return hook.RequestPatch{}, nil
		}
		return hook.RequestPatch{Injections: []hook.InjectionChange{{Op: hook.Upsert, Key: citationHook, Scope: hook.Request, Text: citationPrompt}}}, nil
	})
	return p
}

// checkConfig 拒绝负的重试次数，保留配置文档供 SDK 补齐声明默认值。
func checkConfig(_ context.Context, raw json.RawMessage) (json.RawMessage, error) {
	var values struct {
		MaxRetries int `json:"max_retries"`
	}
	if err := json.Unmarshal(raw, &values); err != nil {
		return nil, fmt.Errorf("decode web search configuration: %w", err)
	}
	if values.MaxRetries < 0 {
		return nil, errcode.InvalidArgument.New("max_retries must be non-negative")
	}
	return raw, nil
}

// settings 读取当前 Profile 的搜索选项和全局凭据列表。
func settings(values config.Config) search.Settings {
	selected := values.String(providerField)
	result := search.Settings{Provider: selected, MaxRetries: int(values.Int(retriesField))}
	switch selected {
	case search.SearXNG:
		result.BaseURL = values.String(searxngAddressField)
	case search.Firecrawl, search.Tavily, search.DeepSeek, search.Bing, search.Serper:
		for _, entry := range values.Objects(selected + keysSuffix) {
			result.Keys = append(result.Keys, entry.String(keyField))
		}
	}
	return result
}
