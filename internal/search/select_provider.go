package search

import (
	"fmt"

	"github.com/AlonaBot/alonabot-plugin-websearch/internal/provider"
	"github.com/AlonaBot/alonabot-plugin-websearch/internal/provider/anysearch"
	"github.com/AlonaBot/alonabot-plugin-websearch/internal/provider/bing"
	"github.com/AlonaBot/alonabot-plugin-websearch/internal/provider/deepseek"
	"github.com/AlonaBot/alonabot-plugin-websearch/internal/provider/firecrawl"
	"github.com/AlonaBot/alonabot-plugin-websearch/internal/provider/searxng"
	"github.com/AlonaBot/alonabot-plugin-websearch/internal/provider/serper"
	"github.com/AlonaBot/alonabot-plugin-websearch/internal/provider/tavily"
)

// selectStrategy 根据配置选择提供商，实例地址由 SearXNG 构造函数校验。
func selectStrategy(settings Settings) (provider.Strategy, error) {
	switch settings.Provider {
	case provider.Firecrawl:
		return firecrawl.Client{}, nil
	case provider.Tavily:
		return tavily.Client{}, nil
	case provider.DeepSeek:
		return deepseek.Client{}, nil
	case provider.Bing:
		return bing.Client{}, nil
	case provider.Serper:
		return serper.Client{}, nil
	case provider.SearXNG:
		return searxng.New(settings.BaseURL)
	case provider.AnySearch:
		return anysearch.Client{}, nil
	default:
		return nil, fmt.Errorf("unknown web search provider %q", settings.Provider)
	}
}
