package config

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/AlonaBot/AlonaBot/sdk/errcode"
)

// retryBudget 仅解码加载阶段需要校验的重试次数。
type retryBudget struct {
	MaxRetries int `json:"max_retries"`
}

// Check 拒绝负的重试次数，保留配置文档供 SDK 补齐声明默认值。
func Check(_ context.Context, raw json.RawMessage) (json.RawMessage, error) {
	var values retryBudget
	if err := json.Unmarshal(raw, &values); err != nil {
		return nil, fmt.Errorf("decode web search configuration: %w", err)
	}
	if values.MaxRetries < 0 {
		return nil, errcode.InvalidArgument.New("max_retries must be non-negative")
	}
	return raw, nil
}
