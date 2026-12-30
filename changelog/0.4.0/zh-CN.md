# 0.4.0 - 2026-12-30

## 新增

- 选择 AnySearch 作为搜索服务后，留空 `anysearch_api_keys` 即可使用匿名额度搜索。配置多个 API Key 后，每次搜索会按列表顺序轮换起始密钥。 ([#19](https://github.com/AlonaBot/alonabot-plugin-websearch/pull/19))

## 变更

- 开发者接入新的搜索服务时，可以在 `internal/provider/provider.go` 中统一声明客户端、配置字段和密钥要求，无需修改通用搜索流程。 ([#22](https://github.com/AlonaBot/alonabot-plugin-websearch/pull/22))
