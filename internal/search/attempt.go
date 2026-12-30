package search

import (
	"errors"
	"fmt"
	"io"
	"net/http"

	"github.com/AlonaBot/alonabot-plugin-websearch/internal/provider/protocol"
	"github.com/AlonaBot/alonabot-plugin-websearch/internal/retry"
)

const retryAfterHeader = "Retry-After"

// execute 仅在收到响应时更新结果，非成功状态也保留已解码的来源和警告。
func (r *execution) execute(request *http.Request) (retry.Failure, error) {
	response, err := r.client.Do(request)
	if err != nil {
		return retry.Failure{NetworkFailure: true}, err
	}
	body, readErr := io.ReadAll(response.Body)
	closeErr := response.Body.Close()
	decoded, decodeErr := r.strategy.Decode(body)
	r.result.Results, r.result.Warning = decoded.Results, decoded.Warning
	if r.result.Results == nil {
		r.result.Results = []protocol.Result{}
	}
	for index := range r.result.Results {
		r.result.Results[index].Index = index + 1
	}
	status := response.StatusCode
	err = errors.Join(readErr, closeErr, decodeErr)
	if status < http.StatusOK || status >= http.StatusMultipleChoices {
		err = errors.Join(fmt.Errorf("%s search HTTP %d: %s", r.result.Provider, status, body), err)
	}
	if err == nil {
		return retry.Failure{}, nil
	}
	return retry.Failure{
		Status:         status,
		NetworkFailure: readErr != nil,
		KeyFailure:     r.strategy.KeyFailure(status),
		RetryAfter:     retry.After(response.Header.Get(retryAfterHeader)),
	}, err
}
