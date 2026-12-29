# 0.3.0 - 2026-12-29

## 变更

- 搜索结果的引用提示改用新版请求前钩子。工具仍使用 `web_search` 和 `query` 参数。

## 移除

- 根包已移除 `PluginID` 和 `SearchInput`。Go 调用方使用 `tool.Invoke` 时，请传入完整名称 `alonabot-plugin-websearch/web_search` 和形如 `{"query":"..."}` 的 JSON 参数。 ([#14](https://github.com/AlonaBot/alonabot-plugin-websearch/pull/14))
