package retry

import (
	"context"
	"net/http"
	"strconv"
	"time"
)

const retryInterval = time.Second

// wait 等候平台建议时长或本地退避，并响应工具调用取消。
func wait(ctx context.Context, after time.Duration, attempt int) error {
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

// After 读取服务建议的等待秒数或 HTTP 日期；无有效建议时使用执行层的重试间隔。
func After(value string) time.Duration {
	if seconds, err := strconv.ParseInt(value, 10, 64); err == nil && seconds > 0 {
		return time.Duration(seconds) * time.Second
	}
	if date, err := http.ParseTime(value); err == nil {
		return max(time.Until(date), 0)
	}
	return 0
}
