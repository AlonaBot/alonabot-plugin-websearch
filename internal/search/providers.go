package search

import (
	"fmt"
	"net/url"

	"github.com/AlonaBot/AlonaBot/sdk/errcode"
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
			return nil, errcode.FailedPrecondition.New("searxng_base_url must be an HTTP or HTTPS service URL without embedded credentials")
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
