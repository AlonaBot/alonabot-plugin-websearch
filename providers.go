package websearch

import (
	"fmt"
	"net/url"

	"github.com/AlonaBot/AlonaBot/sdk/errcode"
)

// selectStrategy 选择已声明的提供商，检查 providerSearXNG 外部地址的协议与主机。
func selectStrategy(settings searchSettings) (strategy, error) {
	switch settings.Provider {
	case providerFirecrawl:
		return firecrawl{}, nil
	case providerTavily:
		return tavily{}, nil
	case providerDeepSeek:
		return deepseek{}, nil
	case providerBing:
		return bing{}, nil
	case providerSerper:
		return serper{}, nil
	case providerSearXNG:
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
