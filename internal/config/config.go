// Package config 校验插件配置并从当前 Profile 读取搜索选项。
package config

import (
	sdkconfig "github.com/AlonaBot/AlonaBot/sdk/config"
	"github.com/AlonaBot/alonabot-plugin-websearch/internal/provider"
	"github.com/AlonaBot/alonabot-plugin-websearch/internal/search"
)

// Citations 只绑定引用 Hook 使用的两个开关。
type Citations struct {
	Enabled       bool
	ShowCitations bool
}

// searchOptions 绑定搜索配置，加载时用 JSON 标签读取原始重试次数。
type searchOptions struct {
	Enabled        bool
	Provider       string
	MaxRetries     int    `json:"max_retries"`
	SearXNGBaseURL string `config:"searxng_base_url"`
}

// credentialEntry 绑定密钥列表中的单项凭据。
type credentialEntry struct{ APIKey string }

// Search 从本次调用的配置视图读取搜索选项，仅在启用时读取所选服务的凭据。
func Search(profile sdkconfig.Config) (search.Settings, bool, error) {
	var options searchOptions
	if err := profile.Bind(&options); err != nil {
		return search.Settings{}, false, err
	}
	settings := search.Settings{Provider: options.Provider, MaxRetries: options.MaxRetries}
	if !options.Enabled {
		return settings, false, nil
	}
	switch options.Provider {
	case provider.SearXNG:
		settings.BaseURL = options.SearXNGBaseURL
	case provider.Firecrawl, provider.Tavily, provider.DeepSeek, provider.Bing, provider.Serper, provider.AnySearch:
		for _, entry := range profile.Objects(options.Provider + "_api_keys") {
			var credential credentialEntry
			if err := entry.Bind(&credential); err != nil {
				return settings, true, err
			}
			settings.Keys = append(settings.Keys, credential.APIKey)
		}
	}
	return settings, true, nil
}
