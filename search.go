package websearch

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"sync"

	"github.com/AlonaBot/AlonaBot/sdk/errcode"
)

const (
	// providerFirecrawl 选择 providerFirecrawl Search API。
	providerFirecrawl = "firecrawl"
	// providerTavily 选择 providerTavily Search API。
	providerTavily = "tavily"
	// providerDeepSeek 选择 providerDeepSeek 独立 Search API。
	providerDeepSeek = "deepseek"
	// providerBing 选择 SerpApi 的 providerBing 引擎。
	providerBing = "bing"
	// providerSerper 选择 providerSerper Google Search API。
	providerSerper = "serper"
	// providerSearXNG 选择开放 JSON 搜索的 providerSearXNG 实例。
	providerSearXNG = "searxng"
)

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

// searchSettings 指定搜索提供商、全局凭据和首次请求后的重试预算。
type searchSettings struct {
	Provider   string
	Keys       []string
	BaseURL    string
	MaxRetries int
}

// searchEngine 共享 HTTP 连接，并通过 mutex 保护各提供商的轮询游标。
type searchEngine struct {
	client  *http.Client
	mutex   sync.Mutex
	cursors map[string]uint64
}

// strategy 将提供商的 HTTP 请求和结果协议接入统一执行层。
type strategy interface {
	request(context.Context, string, string) (*http.Request, error)
	decode([]byte) (Response, error)
	keyFailure(int) bool
}

// newSearchEngine 创建独立轮询状态，HTTP 客户端的期限由调用上下文控制。
func newSearchEngine(client *http.Client) *searchEngine {
	return &searchEngine{client: client, cursors: make(map[string]uint64)}
}

// Search 在同一预算中处理 Key 切换和临时错误，部分结果与错误一起返回。
func (e *searchEngine) Search(ctx context.Context, settings searchSettings, query string) (Response, error) {
	// 1. 在工具输入与配置边界确认实际可执行的提供商。
	result := Response{Provider: settings.Provider, Query: query, Results: []Result{}}
	if strings.TrimSpace(query) == "" {
		return result, errors.New("query must not be blank")
	}
	selected, err := selectStrategy(settings)
	if err != nil {
		return result, err
	}
	if settings.MaxRetries < 0 {
		return result, errors.New("max_retries must be non-negative")
	}
	if settings.Provider != providerSearXNG {
		if len(settings.Keys) == 0 {
			return result, errcode.FailedPrecondition.Errorf("%s API keys are not configured", settings.Provider)
		}
		for _, key := range settings.Keys {
			if strings.TrimSpace(key) == "" {
				return result, errcode.FailedPrecondition.Errorf("%s API keys must not be blank", settings.Provider)
			}
		}
	}
	current := 0
	if len(settings.Keys) > 0 {
		current = e.nextKey(settings.Provider, len(settings.Keys))
	}
	blocked := make(map[string]bool)
	var failures []error

	// 2. 每次失败消耗同一个预算；永久 Key 错误只切换，临时错误按服务提示等待。
	for attempt := 0; ; attempt++ {
		key := ""
		if len(settings.Keys) > 0 {
			key = settings.Keys[current]
		}
		request, err := selected.request(ctx, query, key)
		if err != nil {
			return result, fmt.Errorf("build %s search request: %w", settings.Provider, err)
		}
		outcome := e.execute(request, selected, settings.Provider)
		if outcome.hasResponse {
			result.Results, result.Warning = outcome.results, outcome.warning
		}
		err = outcome.err
		if err == nil {
			return result, nil
		}
		failures = append(failures, fmt.Errorf("%s search attempt %d: %w", settings.Provider, attempt+1, &safeError{cause: err, keys: settings.Keys}))
		if ctx.Err() != nil {
			return result, errors.Join(append(failures, ctx.Err())...)
		}
		if len(result.Results) > 0 || attempt >= settings.MaxRetries {
			return result, failed(settings.Provider, outcome, failures)
		}
		next, ok := nextAttempt(selected, outcome, settings.Keys, key, current, blocked)
		if !ok {
			return result, failed(settings.Provider, outcome, failures)
		}
		current = next
		if outcome.temporary() {
			if err := waitForRetry(ctx, outcome.after, attempt); err != nil {
				return result, errors.Join(append(failures, err)...)
			}
		}
	}
}

// failed 将全部尝试的脱敏原因写入日志，并附上可告知调用方的概要；概要不含服务返回的正文。
func failed(provider string, outcome attemptOutcome, failures []error) error {
	cause := errors.Join(failures...)
	slog.Error("web search failed", "provider", provider, "error", cause)
	summary := errcode.Unavailable.Errorf("%s returned an unexpected response", provider)
	if outcome.networkFailure {
		summary = errcode.Unavailable.Errorf("connection to %s failed", provider)
	} else if outcome.status < http.StatusOK || outcome.status >= http.StatusMultipleChoices {
		summary = errcode.Unavailable.Errorf("%s returned HTTP %d", provider, outcome.status)
	}
	return errors.Join(summary, cause)
}

// nextKey 为一次搜索原子选择起始 Key，使并发请求共享轮询顺序。
func (e *searchEngine) nextKey(provider string, count int) int {
	e.mutex.Lock()
	defer e.mutex.Unlock()
	index := int(e.cursors[provider] % uint64(count))
	e.cursors[provider]++
	return index
}

// safeError 保留可解包的原始错误，并在常规格式化与日志输出中隐藏凭据。
type safeError struct {
	cause error
	keys  []string
}

// Error 返回仅将凭据替换为脱敏标记的完整错误文本。
func (e *safeError) Error() string {
	message := e.cause.Error()
	for _, key := range e.keys {
		message = strings.ReplaceAll(message, url.QueryEscape(key), "[redacted]")
		encoded, _ := json.Marshal(key)
		message = strings.ReplaceAll(message, string(encoded[1:len(encoded)-1]), "[redacted]")
		message = strings.ReplaceAll(message, key, "[redacted]")
	}
	return message
}

// Unwrap 保留网络与上下文错误的分类能力。
func (e *safeError) Unwrap() error { return e.cause }
