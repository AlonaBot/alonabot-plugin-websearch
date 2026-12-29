# 0.3.0 - 2026-12-29

## Changed

- Citation guidance now uses the new before-request hook. The tool name remains `web_search` and the search parameter remains `query`.

## Removed

- The root package no longer exports `PluginID` or `SearchInput`. Go callers using `tool.Invoke` should supply the full name `alonabot-plugin-websearch/web_search` and a JSON object such as `{"query":"..."}`. ([#14](https://github.com/AlonaBot/alonabot-plugin-websearch/pull/14))
