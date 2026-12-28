// Package handler 处理网页搜索工具调用和来源引用提示。
package handler

import (
	"github.com/AlonaBot/AlonaBot/sdk"
	"github.com/AlonaBot/AlonaBot/sdk/errcode"
	"github.com/AlonaBot/alonabot-plugin-websearch/internal/config"
	"github.com/AlonaBot/alonabot-plugin-websearch/internal/provider"
	"github.com/AlonaBot/alonabot-plugin-websearch/internal/search"
)

// SearchInput 接收模型提供的网页搜索表达式。
type SearchInput struct {
	Query string `json:"query"`
}

// Search 让同一插件的工具调用共享搜索引擎，每次调用读取当前 Profile。
func Search(engine *search.Engine) func(*sdk.ToolContext, SearchInput) (provider.Response, error) {
	return func(c *sdk.ToolContext, input SearchInput) (provider.Response, error) {
		settings, enabled, err := config.Search(c.Config())
		if err != nil {
			return provider.Response{}, err
		}
		if !enabled {
			return provider.Response{Provider: settings.Provider, Query: input.Query, Results: []provider.Result{}}, errcode.FailedPrecondition.New("web search is disabled")
		}
		return engine.Search(c, settings, input.Query)
	}
}
