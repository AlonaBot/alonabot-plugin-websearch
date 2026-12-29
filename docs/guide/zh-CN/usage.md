# 使用网页搜索

[English](../en/usage.md)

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

### 来源引用

工具始终返回来源。同时开启 `enabled` 和 `show_citations` 时，插件通过 `BeforeAgentRequest()` 注册钩子，从第一次模型请求起为每次请求注入固定的引用规则，让模型在采用信息的句子后附上 Markdown 来源链接。规则在搜索前后保持一致，查询和来源留在工具结果中。

[配置参考](../../reference/zh-CN/configuration.md)
