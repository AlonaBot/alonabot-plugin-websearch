// Package retry 决定搜索失败后的密钥切换和退避等待。
package retry

import (
	"context"
	"net/http"
	"time"
)

// State 在单次搜索中共用一次重试预算，失效密钥只在本次搜索中排除。
type State struct {
	keys       []string
	current    int
	blocked    map[string]bool
	retries    int
	maxRetries int
}

// New 从引擎选定的起始密钥开始，首次请求不计入重试预算。
func New(keys []string, current, maxRetries int) State {
	return State{keys: keys, current: current, maxRetries: maxRetries, blocked: make(map[string]bool)}
}

// Key 返回本次请求使用的密钥，无凭据的服务使用空串。
func (s *State) Key() string {
	if len(s.keys) == 0 {
		return ""
	}
	return s.keys[s.current]
}

// Failure 保留影响重试的响应信息，密钥失效由对应提供商判定。
type Failure struct {
	Status         int
	NetworkFailure bool
	KeyFailure     bool
	RetryAfter     time.Duration
}

// temporary 区分临时故障与协议解码错误。
func (f Failure) temporary() bool {
	switch f.Status {
	case http.StatusRequestTimeout, http.StatusTooManyRequests, http.StatusInternalServerError,
		http.StatusBadGateway, http.StatusServiceUnavailable, http.StatusGatewayTimeout:
		return true
	default:
		return f.NetworkFailure
	}
}

// Next 在预算内选择下一次请求的密钥并等待退避。等待被取消时返回上下文错误。
func (s *State) Next(ctx context.Context, f Failure) (bool, error) {
	if s.retries >= s.maxRetries {
		return false, nil
	}
	switch {
	case f.KeyFailure:
		s.blocked[s.Key()] = true
		if !s.rotate() {
			return false, nil
		}
	case f.Status == http.StatusTooManyRequests:
		s.rotate()
	}
	if f.temporary() {
		if err := wait(ctx, f.RetryAfter, s.retries); err != nil {
			return false, err
		}
	} else if !f.KeyFailure {
		return false, nil
	}
	s.retries++
	return true, nil
}

// rotate 按配置顺序查找可用密钥，限流时允许绕回当前密钥。
func (s *State) rotate() bool {
	for offset := 1; offset <= len(s.keys); offset++ {
		candidate := (s.current + offset) % len(s.keys)
		if !s.blocked[s.keys[candidate]] {
			s.current = candidate
			return true
		}
	}
	return false
}
