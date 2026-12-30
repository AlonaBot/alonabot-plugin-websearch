<p align="center">
  <a href="README.md">English</a> · <strong>简体中文</strong>
</p>

<p align="center">
  <img src="assets/icons/websearch.svg" alt="AlonaBot 网页搜索插件图标" width="96">
</p>

<h1 align="center">AlonaBot 网页搜索插件</h1>

<p align="center">让 AlonaBot Agent 联网查资料，返回网页标题、链接和摘要；提供商返回正文时也会一并提供。</p>

<p align="center">
  <a href="https://github.com/AlonaBot/alonabot-plugin-websearch/actions/workflows/ci.yml"><img src="https://github.com/AlonaBot/alonabot-plugin-websearch/actions/workflows/ci.yml/badge.svg?branch=main" alt="Quality gate"></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/License-MIT-blue?style=flat-square" alt="MIT"></a>
  <a href="go.mod"><img src="https://img.shields.io/badge/Go-1.27.5-00ADD8?style=flat-square&amp;logo=go&amp;logoColor=white" alt="Go 1.27.5"></a>
  <a href="go.mod"><img src="https://img.shields.io/badge/AlonaBot-protocol%203.0-22B8CF?style=flat-square" alt="AlonaBot component protocol 3.0"></a>
  <a href="https://hits.sh/github.com/AlonaBot/alonabot-plugin-websearch/"><img src="https://hits.sh/github.com/AlonaBot/alonabot-plugin-websearch.svg?style=flat-square&amp;label=Views&amp;color=22B8CF" alt="Views"></a>
</p>

## 安装

在 WebUI 的 **插件 → 商店** 搜索 **Web Search** 安装，也可以用命令行安装 [GitHub Releases](https://github.com/AlonaBot/alonabot-plugin-websearch/releases) 上的最新正式版：

```sh
alonabot plugin install --source AlonaBot/alonabot-plugin-websearch --yes
```

插件 ID：`alonabot-plugin-websearch`。需要已安装 AlonaBot Agent，并为会话配置可调用工具的模型。此版本需要支持**组件协议 3.0** 的 Core，请成套升级 Core 和全部组件，不能混用协议 2 的包。

## 配置并使用

1. 在插件配置中开启网页搜索。默认关闭搜索，选择 Tavily，但不预置 API Key。
2. 选择提供商并填写凭据。例如 Tavily 填写 `tavily_api_keys`，每项是一个带 `api_key` 的对象。AnySearch 留空 `anysearch_api_keys` 即可免 Key 使用匿名额度，也可按需填写 Key 提高配额；SearXNG 不需要插件 API Key，但必须在 `searxng_base_url` 填入开放 JSON 搜索的实例。
3. 在 Agent 会话中发：“请搜索 AlonaBot 的最新发布，列出三项变化并附上来源。”模型会按需要调用 `web_search`。

在支持该入口的 WebUI 版本中，可通过 **会话 Profile → AI → 网页搜索** 为当前会话覆盖启用状态、提供商、引用和重试次数；API Key 与 SearXNG 地址仍在插件配置中维护。

| 提供商 | 配置项 |
| --- | --- |
| Tavily（默认） | `tavily_api_keys` |
| Firecrawl | `firecrawl_api_keys` |
| DeepSeek Search API（不是对话 API；查询最多 128 个 Unicode 字符） | `deepseek_api_keys` |
| Bing（通过 SerpApi） | `bing_api_keys` |
| Serper（Google Search） | `serper_api_keys` |
| SearXNG | `searxng_base_url` |
| AnySearch（支持免 Key 匿名搜索，可选配置 Key） | `anysearch_api_keys`（可选） |

开启来源引用时（默认开启），插件提示模型附链接，但不保证每条结论都带引用。临时故障默认最多额外尝试 2 次，`max_retries=0` 不重试；重试仍受工具调用的取消和截止时间约束。查询会发给所选服务，请勿把密钥或隐私数据写进要搜索的内容。

[使用](docs/guide/zh-CN/usage.md) · [配置](docs/reference/zh-CN/configuration.md) · [开发](docs/development/zh-CN/README.md) · [MIT 许可证](LICENSE)
