# AlonaBot Web Search

[简体中文](README.zh-CN.md)

One `web_search` tool for AI agents. Returns source titles, URLs, summaries and available content through Firecrawl, Tavily, DeepSeek Search API, Bing (SerpApi), Serper or SearXNG.

## Configure and search

Source builds require **component protocol 3.0**. Build the CLI from the SDK pinned in `go.mod`. Upgrade Core and all components together; protocol 2 packages cannot run on this Core.

Install and enable the plugin, turn on web search, select a provider and add its API keys. Updated WebUI versions also expose **Session Profile → AI → Web search**; both entries edit the same plugin configuration.

For Tavily:

```json
{
  "enabled": true,
  "provider": "tavily",
  "tavily_api_keys": [
    {"api_key": "your-tavily-api-key"}
  ]
}
```

Ask your agent: “Search for AlonaBot's latest release, summarize the changes and cite your sources.”

### Providers

- **Firecrawl**: `firecrawl_api_keys`, using the v2 Search API.
- **Tavily**: `tavily_api_keys`, returning relevant content and available raw content.
- **DeepSeek Search API**: `deepseek_api_keys`, using the standalone Search API independently of the chat model. Queries support up to 128 Unicode characters.
- **Bing (SerpApi)**: `bing_api_keys`, containing SerpApi keys. The retired Microsoft Bing Search API is replaced by SerpApi's Bing engine.
- **Serper**: `serper_api_keys`, using Google Search with Serper's trial allowance.
- **SearXNG**: `searxng_base_url`, containing a service base URL such as `https://searx.example.org`. The instance must enable JSON search; public-instance policies vary.

Each key-list row is an object containing `api_key`. Core stores keys using its secret mechanism. The updated WebUI reauthenticates once before editing a saved list, then allows adding, replacing and removing keys.

### Profiles and retries

`enabled`, `provider`, `show_citations` and `max_retries` support Profile overrides. Keys and the SearXNG address are maintained in the default plugin configuration.

Defaults: search disabled, Tavily selected, citations enabled, `max_retries=2`. Keys rotate between searches. Authentication and quota errors switch keys; network and temporary service failures share the same retry budget. `max_retries` counts additional attempts after the first request; `0` returns the first failure. Rate limits honor `Retry-After`; other temporary failures use exponential delays starting at one second. The tool context's cancellation and deadline remain effective.

### Citations

The tool always returns sources. With `show_citations` enabled, a `BeforeRequest` hook injects a fixed rule from the first model request, asking the model to add Markdown source links after supported claims. The rule stays unchanged before and after searching; query-specific data remains in tool results.

## Develop

```fish
git clone --recurse-submodules https://github.com/AlonaBot/alonabot-plugin-websearch.git
cd alonabot-plugin-websearch
go mod download github.com/AlonaBot/AlonaBot
set -l sdk (go list -m -f '{{.Dir}}' github.com/AlonaBot/AlonaBot)
env GOTOOLCHAIN=(go env GOVERSION) go -C "$sdk" install ./cmd/alonabot
alonabot run . --data-dir ./data
```

```fish
go test -race ./...
go vet ./...
golangci-lint run
alonabot check .
alonabot test .
```

Integration tests invoke all six local HTTP provider fixtures through real Core and SDK code, and check the tool catalog and citation hook. Live provider testing uses separate test configurations and credentials.

`New()` is the public entry point. The process entry is `cmd/alonabot-plugin-websearch`; provider strategies and retries are in `internal/search`. Maintenance skills are shared through the `.shared/plugin-template` submodule and the relative `.agents/skills` link.

## License

[MIT](LICENSE)
