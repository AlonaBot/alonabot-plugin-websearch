## [0.1.0] - 2026-12-22

### 新增

- 为 AI Agent 提供统一的网页搜索工具，支持 Firecrawl、Tavily、DeepSeek Search API、Bing（SerpApi）、Serper 和 SearXNG。
- 支持多 Key 轮询、可配置重试次数、Profile 覆盖和固定请求级来源引用提示。
- 需要支持组件协议 3 的 Core；Core v0.6.1 及更早版本会拒绝安装，请先升级 Core。
- 通过 Core 的 secret 配置保存 API Key，并与 WebUI 的 Profile AI 搜索设置共用配置。

### 修复

- 修复从 GitHub 源码归档安装插件时，因归档包含符号链接而被拒绝的问题。（#4）
