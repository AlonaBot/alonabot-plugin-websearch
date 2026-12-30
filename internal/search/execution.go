package search

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"github.com/AlonaBot/alonabot-plugin-websearch/internal/provider"
	"github.com/AlonaBot/alonabot-plugin-websearch/internal/provider/protocol"
	"github.com/AlonaBot/alonabot-plugin-websearch/internal/retry"
)

// execution 隔离单次搜索的结果和失败记录，密钥列表只读，供错误脱敏使用。
type execution struct {
	client   *http.Client
	strategy provider.Strategy
	result   protocol.Response
	keys     []string
	failures []error
	retry    retry.State
}

// search 立即返回构造错误，只有已发起的请求才参与重试。
func (r *execution) search(ctx context.Context) error {
	for {
		request, err := r.strategy.Request(ctx, r.result.Query, r.retry.Key())
		if err != nil {
			return fmt.Errorf("build %s search request: %w", r.result.Provider, err)
		}
		failure, err := r.execute(request)
		if err == nil {
			return nil
		}
		r.recordFailure(err)
		if err := r.retryOrFail(ctx, failure); err != nil {
			return err
		}
	}
}

// retryOrFail 优先保留取消原因，已有部分结果时停止重试。
func (r *execution) retryOrFail(ctx context.Context, f retry.Failure) error {
	if err := ctx.Err(); err != nil {
		return errors.Join(append(r.failures, err)...)
	}
	if len(r.result.Results) > 0 {
		return r.failed(f)
	}
	next, err := r.retry.Next(ctx, f)
	if err != nil {
		return errors.Join(append(r.failures, err)...)
	}
	if !next {
		return r.failed(f)
	}
	return nil
}
