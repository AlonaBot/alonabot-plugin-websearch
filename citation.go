package websearch

import (
	"github.com/AlonaBot/AlonaBot/sdk"
	"github.com/AlonaBot/AlonaBot/sdk/agent/hook"
	"github.com/AlonaBot/alonabot-plugin-websearch/internal/config"
)

const (
	// citationHook 标识请求级引用提示。
	citationHook = "websearch_citations"
	// citationPrompt 指定来源标注规则。
	citationPrompt = "When using web search results to answer, cite the supporting source immediately after the relevant claim using a Markdown link. Use the source title and URL returned by the web search tool. Cite only sources that support the claim."
)

// injectCitations 在启用引用时为本次请求更新来源标注规则。
func injectCitations(c *sdk.AgentHookContext, _ hook.RequestInput) (hook.RequestPatch, error) {
	var options config.Citations
	if err := c.Config().Bind(&options); err != nil {
		return hook.RequestPatch{}, err
	}
	if !options.Enabled || !options.ShowCitations {
		return hook.RequestPatch{}, nil
	}
	return hook.RequestPatch{Injections: []hook.InjectionChange{{Op: hook.Upsert, Key: citationHook, Scope: hook.Request, Text: citationPrompt}}}, nil
}
