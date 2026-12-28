// Package config 校验插件配置并从当前 Profile 读取搜索选项。
package config

import (
	"github.com/AlonaBot/AlonaBot/sdk/config"
	"github.com/AlonaBot/alonabot-plugin-websearch/internal/provider"
	"github.com/AlonaBot/alonabot-plugin-websearch/internal/search"
)

// Citations 只绑定引用 Hook 使用的两个开关。
type Citations struct {
	Enabled       bool
	ShowCitations bool
}

// searchOptions 绑定当前 Profile 的搜索开关、提供商和重试预算。
type searchOptions struct {
	Enabled    bool
	Provider   string
	MaxRetries int
}

// searxngInstance 绑定 SearXNG 实例地址。
type searxngInstance struct {
	BaseURL string `config:"searxng_base_url"`
}

// credentialEntry 绑定密钥列表中的单项凭据。
type credentialEntry struct{ APIKey string }

// Search 从本次调用的配置视图读取搜索选项，仅在启用时读取所选服务的凭据。
func Search(values config.Config) (search.Settings, bool, error) {
	var options searchOptions
	if err := values.Bind(&options); err != nil {
		return search.Settings{}, false, err
	}
	settings := search.Settings{Provider: options.Provider, MaxRetries: options.MaxRetries}
	if !options.Enabled {
		return settings, false, nil
	}
	switch options.Provider {
	case provider.SearXNG:
		var instance searxngInstance
		if err := values.Bind(&instance); err != nil {
			return settings, true, err
		}
		settings.BaseURL = instance.BaseURL
	case provider.Firecrawl, provider.Tavily, provider.DeepSeek, provider.Bing, provider.Serper:
		for _, entry := range values.Objects(options.Provider + "_api_keys") {
			var credential credentialEntry
			if err := entry.Bind(&credential); err != nil {
				return settings, true, err
			}
			settings.Keys = append(settings.Keys, credential.APIKey)
		}
	}
	return settings, true, nil
}
