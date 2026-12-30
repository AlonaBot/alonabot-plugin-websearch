// Package protocol 提供各搜索服务共用的 HTTP 请求、响应解码和结果格式。
package protocol

// Result 保留一个来源的搜索摘要和提供商已返回的正文。
type Result struct {
	Index   int    `json:"index"`
	Title   string `json:"title"`
	URL     string `json:"url"`
	Snippet string `json:"snippet"`
	Content string `json:"content,omitempty"`
}

// Response 返回按提供商顺序排列的来源，Warning 保留服务给出的部分成功说明。
type Response struct {
	Provider string   `json:"provider"`
	Query    string   `json:"query"`
	Results  []Result `json:"results"`
	Warning  string   `json:"warning,omitempty"`
}
