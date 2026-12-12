// Package search 执行提供商策略、并发安全的 Key 轮询和有界重试。
package search

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	// Firecrawl 选择 Firecrawl Search API。
	Firecrawl = "firecrawl"
	// Tavily 选择 Tavily Search API。
	Tavily = "tavily"
	// DeepSeek 选择 DeepSeek 独立 Search API。
	DeepSeek = "deepseek"
	// Bing 选择 SerpApi 的 Bing 引擎。
	Bing = "bing"
	// Serper 选择 Serper Google Search API。
	Serper = "serper"
	// SearXNG 选择开放 JSON 搜索的 SearXNG 实例。
	SearXNG          = "searxng"
	retryInterval    = time.Second
	retryAfterHeader = "Retry-After"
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

// Settings 指定搜索提供商、全局凭据和首次请求后的重试预算。
type Settings struct {
	Provider   string
	Keys       []string
	BaseURL    string
	MaxRetries int
}

// Engine 共享 HTTP 连接，并通过 mutex 保护各提供商的轮询游标。
type Engine struct {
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

// New 创建独立轮询状态，HTTP 客户端的期限由调用上下文控制。
func New(client *http.Client) *Engine {
	return &Engine{client: client, cursors: make(map[string]uint64)}
}

// Search 在同一预算中处理 Key 切换和临时错误，部分结果与错误一起返回。
func (e *Engine) Search(ctx context.Context, settings Settings, query string) (Response, error) {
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
	if settings.Provider != SearXNG {
		if len(settings.Keys) == 0 {
			return result, fmt.Errorf("%s API keys are not configured", settings.Provider)
		}
		for _, key := range settings.Keys {
			if strings.TrimSpace(key) == "" {
				return result, fmt.Errorf("%s API keys must not be blank", settings.Provider)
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
		response, err := e.client.Do(request)
		networkFailure := err != nil
		status := 0
		after := time.Duration(0)
		if err == nil {
			status = response.StatusCode
			body, readErr := io.ReadAll(response.Body)
			networkFailure = readErr != nil
			closeErr := response.Body.Close()
			decoded, decodeErr := selected.decode(body)
			result.Results, result.Warning = decoded.Results, decoded.Warning
			if result.Results == nil {
				result.Results = []Result{}
			}
			for index := range result.Results {
				result.Results[index].Index = index + 1
			}
			err = errors.Join(readErr, closeErr, decodeErr)
			if status < http.StatusOK || status >= http.StatusMultipleChoices {
				err = errors.Join(fmt.Errorf("%s search HTTP %d: %s", settings.Provider, status, body), err)
			}
			after = retryAfter(response.Header.Get(retryAfterHeader))
		}
		if err == nil {
			return result, nil
		}
		failures = append(failures, fmt.Errorf("%s search attempt %d: %w", settings.Provider, attempt+1, &safeError{cause: err, keys: settings.Keys}))
		if ctx.Err() != nil {
			return result, errors.Join(append(failures, ctx.Err())...)
		}
		if len(result.Results) > 0 || attempt >= settings.MaxRetries {
			return result, errors.Join(failures...)
		}
		rotate := selected.keyFailure(status)
		temporary := networkFailure || status == http.StatusRequestTimeout || status == http.StatusTooManyRequests || status == http.StatusInternalServerError || status == http.StatusBadGateway || status == http.StatusServiceUnavailable || status == http.StatusGatewayTimeout
		if rotate {
			blocked[key] = true
		}
		if rotate || status == http.StatusTooManyRequests {
			found := false
			for offset := 1; offset <= len(settings.Keys); offset++ {
				candidate := (current + offset) % len(settings.Keys)
				if !blocked[settings.Keys[candidate]] {
					current, found = candidate, true
					break
				}
			}
			if !found && rotate {
				return result, errors.Join(failures...)
			}
		}
		if !rotate && !temporary {
			return result, errors.Join(failures...)
		}
		if temporary {
			if after == 0 {
				after = retryInterval
				for count := 0; count < attempt; count++ {
					after *= 2
				}
			}
			timer := time.NewTimer(after)
			select {
			case <-ctx.Done():
				timer.Stop()
				return result, errors.Join(append(failures, ctx.Err())...)
			case <-timer.C:
			}
		}
	}
}

// nextKey 为一次搜索原子选择起始 Key，使并发请求共享轮询顺序。
func (e *Engine) nextKey(provider string, count int) int {
	e.mutex.Lock()
	defer e.mutex.Unlock()
	index := int(e.cursors[provider] % uint64(count))
	e.cursors[provider]++
	return index
}

// retryAfter 读取服务建议的等待秒数或 HTTP 日期；无有效建议时使用执行层的重试间隔。
func retryAfter(value string) time.Duration {
	if seconds, err := strconv.ParseInt(value, 10, 64); err == nil && seconds > 0 {
		return time.Duration(seconds) * time.Second
	}
	if date, err := http.ParseTime(value); err == nil {
		return max(time.Until(date), 0)
	}
	return 0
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
