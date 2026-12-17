# AlonaBot 网页搜索插件

[English](README.md)

为 AI Agent 提供一个 `web_search` 工具，返回网页标题、URL、摘要及提供商已有正文。支持 Firecrawl、Tavily、DeepSeek Search API、Bing（SerpApi）、Serper 和 SearXNG。

## 配置并使用

从源码构建的插件仅支持**组件协议 3.0**。请用 `go.mod` 锁定的 SDK 构建 CLI，并成套升级 Core 和全部组件，不能混用协议 2 的包。

安装并启用插件后，在插件配置中开启网页搜索、选择提供商并添加 API Key。支持新版 WebUI 的 **会话 Profile → AI → 网页搜索** 入口，两处共用同一配置。

例如使用 Tavily：

```json
{
  "enabled": true,
  "provider": "tavily",
  "tavily_api_keys": [
    {"api_key": "your-tavily-api-key"}
  ]
}
```

然后向 Agent 提问：“请先搜索 AlonaBot 的最新发布信息，再总结主要变化并附上来源。”

### 提供商

- **Firecrawl**：`firecrawl_api_keys`，调用 v2 Search API。
- **Tavily**：`tavily_api_keys`，返回相关内容和可用的原始正文。
- **DeepSeek Search API**：`deepseek_api_keys`，使用独立 Search API，与对话模型选择独立；搜索表达式最多 128 个 Unicode 字符。
- **Bing（SerpApi）**：`bing_api_keys`，填写 SerpApi Key。微软旧 Bing Search API 已退役，本插件使用 SerpApi 的 Bing 引擎。
- **Serper**：`serper_api_keys`，使用 Serper Google Search，平台提供试用额度。
- **SearXNG**：`searxng_base_url`，填写实例基础地址，如 `https://searx.example.org`。实例须开放 JSON 搜索；公共实例是否开放由运营者决定。

Key 列表中的每行是一个含 `api_key` 的对象。Key 由 Core 的 secret 机制保存。新版 WebUI 编辑已保存列表时，通过一次二次认证读取原始 Key，支持追加、修改和删除。

### Profile 与重试

`enabled`、`provider`、`show_citations` 和 `max_retries` 支持 Profile 覆盖。Key 与 SearXNG 地址在默认插件配置中统一维护。

默认关闭搜索，提供商为 Tavily，开启来源引用，`max_retries=2`。多 Key 在搜索请求间轮询；鉴权与额度错误切换 Key，网络与临时服务错误按同一预算重试。`max_retries` 统计首次请求后的额外尝试，`0` 表示失败直接返回。限流遵循 `Retry-After`，其他临时失败从 1 秒起指数等待；工具调用的取消与期限同时生效。

### 来源引用

工具始终返回来源。开启 `show_citations` 时，插件通过 `BeforeRequest` 在首个模型请求起注入固定引用规则，让模型在采用信息的句子后附上 Markdown 来源链接。规则在搜索前后保持一致，查询和来源留在工具结果中。

## 开发

```fish
git clone --recurse-submodules https://github.com/AlonaBot/alonabot-plugin-websearch.git
cd alonabot-plugin-websearch
go mod download github.com/AlonaBot/AlonaBot
set -l sdk (go list -m -f '{{.Dir}}' github.com/AlonaBot/AlonaBot)
env GOTOOLCHAIN=(go env GOVERSION) go -C "$sdk" install ./cmd/alonabot
alonabot run . --data-dir ./data
```

验证：

```fish
go test -race ./...
go vet ./...
golangci-lint run
alonabot check .
alonabot test .
```

集成测试通过真实 Core 与 SDK 调用六种提供商的本地 HTTP fixture，并验证工具目录与引用 Hook。真实平台联调使用独立测试配置及各提供商的测试凭据。

公开入口是 `New()`，进程入口是 `cmd/alonabot-plugin-websearch`，搜索策略和重试位于 `internal/search`。共享维护技能通过 `.shared/plugin-template` 子模块和 `.agents/skills` 相对链接继承。

## 许可证

[MIT](LICENSE)
