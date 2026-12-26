package websearch

import (
	"encoding/json"
	"fmt"
)

// source 读取六种提供商实际返回的来源字段。
type source struct {
	Title       string `json:"title"`
	URL         string `json:"url"`
	Link        string `json:"link"`
	Snippet     string `json:"snippet"`
	Summary     string `json:"summary"`
	Description string `json:"description"`
	Content     string `json:"content"`
	Markdown    string `json:"markdown"`
	RawContent  string `json:"raw_content"`
}

// sources 保留摘要与正文的不同语义，避免 providerTavily 内容同时重复出现在两处。
func sources(entries []source) Response {
	response := Response{Results: make([]Result, 0, len(entries))}
	for _, entry := range entries {
		address := entry.URL
		if address == "" {
			address = entry.Link
		}
		snippet := entry.Summary
		if snippet == "" {
			snippet = entry.Snippet
		}
		if snippet == "" {
			snippet = entry.Description
		}
		content := entry.Markdown
		if content == "" {
			content = entry.RawContent
		}
		if snippet == "" {
			snippet = entry.Content
		} else if content == "" {
			content = entry.Content
		}
		response.Results = append(response.Results, Result{Title: entry.Title, URL: address, Snippet: snippet, Content: content})
	}
	return response
}

// apiError 保留成功 HTTP 状态下提供商返回的业务错误全文。
func apiError(provider string, raw json.RawMessage, body []byte) error {
	if len(raw) == 0 || string(raw) == "null" || string(raw) == `""` {
		return nil
	}
	return fmt.Errorf("%s search API error: %s", provider, body)
}
