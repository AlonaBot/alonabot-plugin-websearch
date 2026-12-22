## [0.1.0] - 2026-12-22

### Added

- Added one web search tool for AI agents with Firecrawl, Tavily, DeepSeek Search API, Bing (SerpApi), Serper and SearXNG providers.
- Added rotating API keys, configurable retries, Profile overrides and stable request-level citation instructions.
- Requires a Core with component protocol 3. Core v0.6.1 and earlier reject the installation; upgrade Core first.
- Stored API keys through Core secret configuration, shared with the WebUI Profile AI search settings.

### Fixed

- Fixed a plugin installation failure caused by a symbolic link in the GitHub source archive. (#4)
