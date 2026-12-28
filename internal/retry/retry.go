// Package retry 决定搜索失败后的密钥切换和退避等待。
package retry

import "net/http"

// Temporary 报告可按预算重试的状态，不把解码或关闭错误视作网络错误。
func Temporary(status int, networkFailure bool) bool {
	switch status {
	case http.StatusRequestTimeout, http.StatusTooManyRequests, http.StatusInternalServerError,
		http.StatusBadGateway, http.StatusServiceUnavailable, http.StatusGatewayTimeout:
		return true
	default:
		return networkFailure
	}
}

// Next 在额度或鉴权失败时跳过永久失效的 Key，按原顺序查找下一项。
func Next(status int, networkFailure, rotate bool, keys []string, current int, blocked map[string]bool) (int, bool) {
	if rotate {
		blocked[keys[current]] = true
	}
	if rotate || status == http.StatusTooManyRequests {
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
	return current, Temporary(status, networkFailure)
}
