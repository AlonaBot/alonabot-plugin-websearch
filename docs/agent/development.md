# 开发网页搜索插件

在仓库根目录执行，Go 版本遵循 `go.mod`，本地由 asdf 管理。与 CI 一样，用 `go get github.com/AlonaBot/AlonaBot@latest` 更新 SDK，再用选定 SDK 构建 CLI。

## 实现入口

- `plugin.go`：创建独立实例，登记唯一搜索工具、配置校验和来源引用 Hook。
- `internal/search/`：提供商 HTTP 策略、响应转换、多 Key 轮询和重试。
- `cmd/alonabot-plugin-websearch/`：运行插件进程。
- `plugin_config_schema.json`、`plugin.yaml`、`i18n/`：配置、身份与双语字段。
- `plugin_test.go`：通过真实 Core、SDK 工具调用和 Hook RPC 驱动六种 HTTP fixture。

新增提供商时实现搜索策略，并同步配置候选、secret Key 字段、翻译、README 和对应的主路径集成场景。保持查询、摘要、正文及错误的实际含义；来源数据留在工具结果中。

## 验证改动

```fish
go test -race ./...
go vet ./...
golangci-lint run
go run github.com/AlonaBot/AlonaBot/scripts/commentcheck .
alonabot check .
alonabot test .
```

仅提交主路径集成测试。单元、边界和临时回归测试放在忽略的 `*_local_test.go`，一次性脚本放在 `tmp/test/`。真实提供商联调使用专用配置和凭据，分别记录 fixture 与实际 API 的验证结果。

CI 在开始时解析 SDK latest，并使用该版本完成检查、CLI 构建、离线加载和五平台构建。发布按[发布指南](releasing.md)和明确授权执行。

## 共享维护技能

`.shared/plugin-template` 跟踪模板仓库 main，`.agents/skills` 为相对链接。克隆使用 `--recurse-submodules`；已有克隆执行 `git submodule update --init --recursive`。更新模板后审查 gitlink、技能与 CI 的实际引用。

## 规范

遵循[编码规范](coding-standards.md)和[贡献指南](../../CONTRIBUTING.zh-CN.md)。文档核对内容、链接和空白；代码检查按受影响行为运行，已有证据持续有效时复用。
