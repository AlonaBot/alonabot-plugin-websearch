<p align="center">
  <strong>English</strong> · <a href="README.zh-CN.md">简体中文</a>
</p>

<p align="center">
  <img src="assets/icons/websearch.svg" alt="AlonaBot Web Search plugin icon" width="96">
</p>

<h1 align="center">AlonaBot Web Search</h1>

<p align="center">Give AlonaBot Agent access to web search results with page titles, links, summaries, and full text when supplied by the provider.</p>

<p align="center">
  <a href="https://github.com/AlonaBot/alonabot-plugin-websearch/actions/workflows/ci.yml"><img src="https://github.com/AlonaBot/alonabot-plugin-websearch/actions/workflows/ci.yml/badge.svg?branch=main" alt="Quality gate"></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/License-MIT-blue?style=flat-square" alt="MIT"></a>
  <a href="go.mod"><img src="https://img.shields.io/badge/Go-1.27.5-00ADD8?style=flat-square&amp;logo=go&amp;logoColor=white" alt="Go 1.27.5"></a>
  <a href="go.mod"><img src="https://img.shields.io/badge/AlonaBot-protocol%203.0-22B8CF?style=flat-square" alt="AlonaBot component protocol 3.0"></a>
  <a href="https://hits.sh/github.com/AlonaBot/alonabot-plugin-websearch/"><img src="https://hits.sh/github.com/AlonaBot/alonabot-plugin-websearch.svg?style=flat-square&amp;label=Views&amp;color=22B8CF" alt="Views"></a>
</p>

## Install

Install **Web Search** from **Plugins → Store** in WebUI, or install the latest [GitHub Release](https://github.com/AlonaBot/alonabot-plugin-websearch/releases) from the command line:

```sh
alonabot plugin install --source AlonaBot/alonabot-plugin-websearch --yes
```

Plugin ID: `alonabot-plugin-websearch`. Install AlonaBot Agent and configure a model that supports tool calls for the session. This version requires Core with **component protocol 3.0**; upgrade Core and all components together, because protocol 2 packages cannot run on this Core.

## Configure and search

1. Enable web search in the plugin settings. Search is off by default; Tavily is selected but no API key is bundled.
2. Choose a provider and configure it. For Tavily, add an object with an `api_key` to the `tavily_api_keys` list. AnySearch works without an API key using anonymous free quota and optionally accepts `anysearch_api_keys` for higher limits. SearXNG doesn't need a plugin API key, but `searxng_base_url` must point to an instance that allows JSON search.
3. Ask Agent: “Search for the latest AlonaBot release, list three changes, and cite the sources.” The model can call `web_search` when it needs it.

If your WebUI version includes **Session Profile → AI → Web search**, use it to override the enabled state, provider, citations, and retry count for the current session. API keys and the SearXNG URL stay in the plugin settings.

| Provider | Setting |
| --- | --- |
| Tavily (default) | `tavily_api_keys` |
| Firecrawl | `firecrawl_api_keys` |
| DeepSeek Search API (separate from chat; queries up to 128 Unicode characters) | `deepseek_api_keys` |
| Bing (via SerpApi) | `bing_api_keys` |
| Serper (Google Search) | `serper_api_keys` |
| SearXNG | `searxng_base_url` |
| AnySearch (keyless anonymous access; optional API keys) | `anysearch_api_keys` (optional) |

Citations are on by default: the plugin asks the model to link its sources, but not every claim is guaranteed a citation. Temporary failures get up to two retries by default; `max_retries=0` disables retries. Tool cancellation and deadlines still apply. Search queries go to the selected service, so leave secrets and personal data out of them.

[Usage](docs/guide/en/usage.md) · [Configuration](docs/reference/en/configuration.md) · [Development](docs/development/en/README.md) · [MIT License](LICENSE)
