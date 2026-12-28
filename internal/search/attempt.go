package search

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/AlonaBot/alonabot-plugin-websearch/internal/provider"
	"github.com/AlonaBot/alonabot-plugin-websearch/internal/retry"
)

const retryAfterHeader = "Retry-After"

// attemptOutcome 区分网络失败与收到平台响应后的读取或解码失败。
type attemptOutcome struct {
	results        []provider.Result
	warning        string
	hasResponse    bool
	status         int
	after          time.Duration
	networkFailure bool
	err            error
}

// execute 读取、关闭并解码一次响应，同时保留非成功状态的部分结果。
func (e *Engine) execute(request *http.Request, selected provider.Strategy, name string) (outcome attemptOutcome) {
	response, err := e.client.Do(request)
	networkFailure := err != nil
	status := 0
	after := time.Duration(0)
	if err == nil {
		outcome.hasResponse = true
		status = response.StatusCode
		body, readErr := io.ReadAll(response.Body)
		networkFailure = readErr != nil
		closeErr := response.Body.Close()
		decoded, decodeErr := selected.Decode(body)
		outcome.results, outcome.warning = decoded.Results, decoded.Warning
		if outcome.results == nil {
			outcome.results = []provider.Result{}
		}
		for index := range outcome.results {
			outcome.results[index].Index = index + 1
		}
		err = errors.Join(readErr, closeErr, decodeErr)
		if status < http.StatusOK || status >= http.StatusMultipleChoices {
			err = errors.Join(fmt.Errorf("%s search HTTP %d: %s", name, status, body), err)
		}
		after = retry.After(response.Header.Get(retryAfterHeader))
	}

	outcome.status, outcome.after, outcome.networkFailure, outcome.err = status, after, networkFailure, err
	return outcome
}
