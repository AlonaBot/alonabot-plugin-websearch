package search

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/url"
	"strings"

	"github.com/AlonaBot/AlonaBot/sdk/errcode"
)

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
