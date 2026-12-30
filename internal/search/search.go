// Package search 编排网页搜索并管理每个插件实例的轮询状态。
package search

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"sync"

	"github.com/AlonaBot/AlonaBot/sdk/errcode"
	"github.com/AlonaBot/alonabot-plugin-websearch/internal/provider"
	"github.com/AlonaBot/alonabot-plugin-websearch/internal/provider/protocol"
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
func (e *Engine) Search(ctx context.Context, settings Settings, query string) (protocol.Response, error) {
	result := protocol.Response{Provider: settings.Provider, Query: query, Results: []protocol.Result{}}
	if strings.TrimSpace(query) == "" {
		return result, errors.New("query must not be blank")
	}
	selected, err := provider.Select(settings.Provider, settings.BaseURL)
	if err != nil {
		return result, err
	}
	if err := settings.validate(selected.RequiresKey); err != nil {
		return result, err
	}
	current := 0
	if len(settings.Keys) > 0 {
		current = e.nextKey(settings.Provider, len(settings.Keys))
	}
	run := execution{
		client:   e.client,
		strategy: selected.Strategy,
		result:   result,
		keys:     settings.Keys,
		retry:    retry.New(settings.Keys, current, settings.MaxRetries),
	}
	err = run.search(ctx)
	return run.result, err
}

// validate 在轮询游标推进前检查预算和所选服务需要的凭据。
func (settings Settings) validate(requiresKey bool) error {
	if settings.MaxRetries < 0 {
		return errors.New("max_retries must be non-negative")
	}
	if requiresKey && len(settings.Keys) == 0 {
		return errcode.FailedPrecondition.Errorf("%s API keys are not configured", settings.Provider)
	}
	for _, key := range settings.Keys {
		if strings.TrimSpace(key) == "" {
			return errcode.FailedPrecondition.Errorf("%s API keys must not be blank", settings.Provider)
		}
	}
	return nil
}
