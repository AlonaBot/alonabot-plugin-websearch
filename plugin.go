// Package websearch 向 Agent 提供统一网页搜索工具和请求级来源引用规则。
package websearch

import (
	"net/http"

	"github.com/AlonaBot/AlonaBot/sdk"
	"github.com/AlonaBot/AlonaBot/sdk/agent/hook"
	"github.com/AlonaBot/AlonaBot/sdk/permission/caller"
	"github.com/AlonaBot/AlonaBot/sdk/tool"
	"github.com/AlonaBot/alonabot-plugin-websearch/internal/config"
	"github.com/AlonaBot/alonabot-plugin-websearch/internal/handler"
	"github.com/AlonaBot/alonabot-plugin-websearch/internal/search"
)

// PluginID 固定配置、工具与官方组件入口使用的插件标识。
const PluginID = "alonabot-plugin-websearch"

// SearchInput 接收模型提供的网页搜索表达式。
type SearchInput = handler.SearchInput

// New 创建独立的搜索状态，登记唯一工具与稳定的引用提示 Hook。
func New() *sdk.Plugin { return NewWithClient(&http.Client{}) }

// NewWithClient 使用指定的 HTTP 客户端创建独立的搜索插件。
func NewWithClient(client *http.Client) *sdk.Plugin {
	p := sdk.NewPlugin()
	p.OnConfigLoad(config.Check)
	p.Tool("web_search").Description("Search the web for current information and return source titles, URLs, summaries and available content").
		Effect(tool.ReadOnly).Permission(caller.Any).DefaultPolicy(tool.DefaultAllow).
		Handle(handler.Search(search.New(client)))
	p.AgentHook(hook.BeforeRequest, handler.CitationHook).Handle(handler.InjectCitations)
	return p
}
