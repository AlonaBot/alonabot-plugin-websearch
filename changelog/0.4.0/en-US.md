# 0.4.0 - 2026-12-30

## Added

- Select AnySearch and leave `anysearch_api_keys` empty to use the anonymous search quota. If you configure multiple API keys, each search starts with the next key in the list. ([#19](https://github.com/AlonaBot/alonabot-plugin-websearch/pull/19))

## Changed

- Developers can now register a new provider’s client, configuration fields, and API key requirements in `internal/provider/provider.go` without changing the shared search logic. ([#22](https://github.com/AlonaBot/alonabot-plugin-websearch/pull/22))
