## [0.2.0] - 2026-12-26

### 变更

- **需要 Core v0.7.0**：使用组件协议 3.0，须与 Core 和其他组件一起升级。升级前请备份数据；旧版 Core 不能加载本版本，新版 Core 也不能加载旧包。 ([#10](https://github.com/AlonaBot/alonabot-plugin-websearch/pull/10))
- 使用 Go 1.27.5 构建，包含上游对标准库的安全修复。

### 修复

- 搜索失败时说明具体原因，例如没有填写 API Key、Key 失效或服务连不上。此前 Agent 只能看到搜索出错。 ([#9](https://github.com/AlonaBot/alonabot-plugin-websearch/pull/9))
