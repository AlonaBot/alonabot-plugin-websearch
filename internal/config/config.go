// Package config 校验插件配置并从当前 Profile 读取搜索选项。
package config

import (
	"github.com/AlonaBot/AlonaBot/sdk/config"
	"github.com/AlonaBot/alonabot-plugin-websearch/internal/provider"
	"github.com/AlonaBot/alonabot-plugin-websearch/internal/search"
)

const (
	enabledField        = "enabled"
	providerField       = "provider"
	citationsField      = "show_citations"
	retriesField        = "max_retries"
	keysSuffix          = "_api_keys"
	keyField            = "api_key"
	searxngAddressField = "searxng_base_url"
)

// Enabled 读取当前 Profile 的搜索开关。
func Enabled(values config.Config) bool { return values.Bool(enabledField) }

// ShowCitations 仅在搜索启用时读取引用开关。
func ShowCitations(values config.Config) bool { return Enabled(values) && values.Bool(citationsField) }

// Provider 返回当前 Profile 选择的搜索服务。
func Provider(values config.Config) string { return values.String(providerField) }

// Settings 读取当前 Profile 的搜索选项和全局凭据列表。
func Settings(values config.Config) search.Settings {
	selected := Provider(values)
	result := search.Settings{Provider: selected, MaxRetries: int(values.Int(retriesField))}
	switch selected {
	case provider.SearXNG:
		result.BaseURL = values.String(searxngAddressField)
	case provider.Firecrawl, provider.Tavily, provider.DeepSeek, provider.Bing, provider.Serper:
		for _, entry := range values.Objects(selected + keysSuffix) {
			result.Keys = append(result.Keys, entry.String(keyField))
		}
	}
	return result
}
