package config

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/AlonaBot/AlonaBot/sdk/errcode"
)

// Check 拒绝负的重试次数，保留配置文档供 SDK 补齐声明默认值。
func Check(_ context.Context, document json.RawMessage) (json.RawMessage, error) {
	var options searchOptions
	if err := json.Unmarshal(document, &options); err != nil {
		return nil, fmt.Errorf("decode web search configuration: %w", err)
	}
	if options.MaxRetries < 0 {
		return nil, errcode.InvalidArgument.New("max_retries must be non-negative")
	}
	return document, nil
}
