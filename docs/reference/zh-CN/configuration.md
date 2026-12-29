# 配置参考

[English](../en/configuration.md)

## 提供商

- **Firecrawl**：`firecrawl_api_keys`，调用 v2 Search API。
- **Tavily**：`tavily_api_keys`，返回相关内容和可用的原始正文。
- **DeepSeek Search API**：`deepseek_api_keys`，使用独立 Search API，与对话模型选择独立；搜索表达式最多 128 个 Unicode 字符。
- **Bing（SerpApi）**：`bing_api_keys`，填写 SerpApi Key。微软旧 Bing Search API 已退役，本插件使用 SerpApi 的 Bing 引擎。
- **Serper**：`serper_api_keys`，使用 Serper Google Search，平台提供试用额度。
- **SearXNG**：`searxng_base_url`，填写实例基础地址，如 `https://searx.example.org`。实例须开放 JSON 搜索；公共实例是否开放由运营者决定。
- **AnySearch**：`anysearch_api_keys`（可选），调用 AnySearch v1 Search API。留空时省略 `Authorization` 头，直接使用免 Key 匿名免费额度；配置一个或多个 API Key 时使用 Bearer 鉴权并在请求间轮询。

Key 列表中的每行是一个含 `api_key` 的对象。Key 由 Core 的 secret 机制保存。新版 WebUI 编辑已保存列表时，通过一次二次认证读取原始 Key，支持追加、修改和删除。

## Profile 与重试

`enabled`、`provider`、`show_citations` 和 `max_retries` 支持 Profile 覆盖。Key 与 SearXNG 地址在默认插件配置中统一维护。

默认关闭搜索，提供商为 Tavily，开启来源引用，`max_retries=2`。多 Key 在搜索请求间轮询；鉴权与额度错误切换 Key，网络与临时服务错误按同一预算重试。`max_retries` 统计首次请求后的额外尝试，`0` 表示失败直接返回。限流遵循 `Retry-After`，其他临时失败从 1 秒起指数等待；工具调用的取消与期限同时生效。
