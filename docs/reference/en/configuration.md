# Configuration reference

[简体中文](../zh-CN/configuration.md)

## Providers

- **Firecrawl**: `firecrawl_api_keys`, using the v2 Search API.
- **Tavily**: `tavily_api_keys`, returning relevant content and available raw content.
- **DeepSeek Search API**: `deepseek_api_keys`, using the standalone Search API independently of the chat model. Queries support up to 128 Unicode characters.
- **Bing (SerpApi)**: `bing_api_keys`, containing SerpApi keys. The retired Microsoft Bing Search API is replaced by SerpApi's Bing engine.
- **Serper**: `serper_api_keys`, using Google Search with Serper's trial allowance.
- **SearXNG**: `searxng_base_url`, containing a service base URL such as `https://searx.example.org`. The instance must enable JSON search; public-instance policies vary.
- **AnySearch**: `anysearch_api_keys` (optional), using the AnySearch v1 Search API. When left empty, the plugin omits the `Authorization` header and uses anonymous free quota; when one or more keys are configured, requests authenticate with Bearer tokens and rotate across searches.

Each key-list row is an object containing `api_key`. Core stores keys using its secret mechanism. The signed-in WebUI loads saved keys when you open the configuration form. Each row is masked by default. Use its eye icon to show or hide that key. You can also add, replace and remove keys.

## Profiles and retries

`enabled`, `provider`, `show_citations` and `max_retries` support Profile overrides. Keys and the SearXNG address are maintained in the default plugin configuration.

Defaults: search disabled, Tavily selected, citations enabled, `max_retries=2`. Keys rotate between searches. Authentication and quota errors switch keys; network and temporary service failures share the same retry budget. `max_retries` counts additional attempts after the first request; `0` returns the first failure. Rate limits honor `Retry-After`; other temporary failures use exponential delays starting at one second. The tool context's cancellation and deadline remain effective.
