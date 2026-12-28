package search

// nextKey 为一次搜索原子选择起始 Key，使并发请求共享轮询顺序。
func (e *Engine) nextKey(provider string, count int) int {
	e.mutex.Lock()
	defer e.mutex.Unlock()
	index := int(e.cursors[provider] % uint64(count))
	e.cursors[provider]++
	return index
}
