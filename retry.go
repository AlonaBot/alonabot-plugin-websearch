package websearch

import (
	"context"
	"net/http"
	"strconv"
	"time"
)

const retryInterval = time.Second

// temporary 报告可按预算重试的状态，不把解码或关闭错误视作网络错误。
func (a attemptOutcome) temporary() bool {
	switch a.status {
	case http.StatusRequestTimeout, http.StatusTooManyRequests, http.StatusInternalServerError,
		http.StatusBadGateway, http.StatusServiceUnavailable, http.StatusGatewayTimeout:
		return true
	default:
		return a.networkFailure
	}
}

// nextAttempt 在额度或鉴权失败时跳过永久失效的 Key，按原顺序查找下一项。
func nextAttempt(selected strategy, outcome attemptOutcome, keys []string, key string, current int, blocked map[string]bool) (int, bool) {
	rotate := selected.keyFailure(outcome.status)
	if rotate {
		blocked[key] = true
	}
	if rotate || outcome.status == http.StatusTooManyRequests {
		for offset := 1; offset <= len(keys); offset++ {
			candidate := (current + offset) % len(keys)
			if !blocked[keys[candidate]] {
				return candidate, true
			}
		}
		if rotate {
			return current, false
		}
	}
	return current, outcome.temporary()
}

// waitForRetry 等候平台建议时长或本地退避，并响应工具调用取消。
func waitForRetry(ctx context.Context, after time.Duration, attempt int) error {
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
		return ctx.Err()
	case <-timer.C:
		return nil
	}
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
