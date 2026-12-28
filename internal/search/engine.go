// Package search 编排网页搜索并管理每个插件实例的轮询状态。
package search

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"sync"

	"github.com/AlonaBot/AlonaBot/sdk/errcode"
	"github.com/AlonaBot/alonabot-plugin-websearch/internal/provider"
	"github.com/AlonaBot/alonabot-plugin-websearch/internal/retry"
)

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

// New 创建独立轮询状态，HTTP 客户端的期限由调用上下文控制。
func New(client *http.Client) *Engine {
	return &Engine{client: client, cursors: make(map[string]uint64)}
}

// Search 在同一预算中处理 Key 切换和临时错误，部分结果与错误一起返回。
func (e *Engine) Search(ctx context.Context, settings Settings, query string) (provider.Response, error) {
	// 1. 在工具输入与配置边界确认实际可执行的提供商。
	result := provider.Response{Provider: settings.Provider, Query: query, Results: []provider.Result{}}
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
	if settings.Provider != provider.SearXNG {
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
		request, err := selected.Request(ctx, query, key)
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
		next, ok := retry.Next(outcome.status, outcome.networkFailure, selected.KeyFailure(outcome.status), settings.Keys, current, blocked)
		if !ok {
			return result, failed(settings.Provider, outcome, failures)
		}
		current = next
		if retry.Temporary(outcome.status, outcome.networkFailure) {
			if err := retry.Wait(ctx, outcome.after, attempt); err != nil {
				return result, errors.Join(append(failures, err)...)
			}
		}
	}
}
