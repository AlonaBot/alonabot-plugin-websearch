// Package citation 为 Agent 请求注入搜索来源标注规则。
package citation

import (
	"github.com/AlonaBot/AlonaBot/sdk"
	"github.com/AlonaBot/AlonaBot/sdk/agent/hook"
	"github.com/AlonaBot/alonabot-plugin-websearch/internal/config"
)

const (
	// Hook 标识请求级引用提示。
	Hook = "websearch_citations"
	// Prompt 指定来源标注规则。
	Prompt = "When using web search results to answer, cite the supporting source immediately after the relevant claim using a Markdown link. Use the source title and URL returned by the web search tool. Cite only sources that support the claim."
)

// BeforeRequest 在启用引用时为本次请求更新来源标注规则。
func BeforeRequest(c *sdk.AgentHookContext, _ hook.RequestInput) (hook.RequestPatch, error) {
	var options config.Citations
	if err := c.Config().Bind(&options); err != nil {
		return hook.RequestPatch{}, err
	}
	if !options.Enabled || !options.ShowCitations {
		return hook.RequestPatch{}, nil
	}
	return hook.RequestPatch{Injections: []hook.InjectionChange{{Op: hook.Upsert, Key: Hook, Scope: hook.Request, Text: Prompt}}}, nil
}
