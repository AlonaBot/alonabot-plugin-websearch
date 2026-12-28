// Package websearch 向 Agent 提供统一网页搜索工具和请求级来源引用规则。
package websearch

import (
	"net/http"

	"github.com/AlonaBot/AlonaBot/sdk"
	"github.com/AlonaBot/AlonaBot/sdk/agent/hook"
	"github.com/AlonaBot/AlonaBot/sdk/errcode"
	"github.com/AlonaBot/AlonaBot/sdk/permission/caller"
	"github.com/AlonaBot/AlonaBot/sdk/tool"
	"github.com/AlonaBot/alonabot-plugin-websearch/internal/citation"
	"github.com/AlonaBot/alonabot-plugin-websearch/internal/config"
	"github.com/AlonaBot/alonabot-plugin-websearch/internal/provider"
	"github.com/AlonaBot/alonabot-plugin-websearch/internal/search"
)

// PluginID 固定配置、工具与官方组件入口使用的插件标识。
const PluginID = "alonabot-plugin-websearch"

// SearchInput 接收模型提供的网页搜索表达式。
type SearchInput struct {
	Query string `json:"query"`
}

// New 创建独立的搜索状态，登记唯一工具与稳定的引用提示 Hook。
func New() *sdk.Plugin { return newPlugin(search.New(&http.Client{})) }

// newPlugin 绑定搜索执行器；每个插件实例拥有独立的轮询游标。
func newPlugin(engine *search.Engine) *sdk.Plugin {
	p := sdk.NewPlugin()
	p.OnConfigLoad(config.Check)
	p.Tool("web_search").Description("Search the web for current information and return source titles, URLs, summaries and available content").
		Effect(tool.ReadOnly).Permission(caller.Any).DefaultPolicy(tool.DefaultAllow).
		Handle(func(c *sdk.ToolContext, input SearchInput) (provider.Response, error) {
			settings, enabled, err := config.Search(c.Config())
			if err != nil {
				return provider.Response{}, err
			}
			if !enabled {
				return provider.Response{Provider: settings.Provider, Query: input.Query, Results: []provider.Result{}}, errcode.FailedPrecondition.New("web search is disabled")
			}
			return engine.Search(c, settings, input.Query)
		})
	p.AgentHook(hook.BeforeRequest, citation.Hook).Handle(citation.BeforeRequest)
	return p
}
