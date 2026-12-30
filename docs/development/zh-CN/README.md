# 开发网页搜索插件

[English](../en/README.md)

`plugin.go` 注册工具和引用 Hook，`internal/agent` 处理两者的回调。`internal/` 下，`config` 读取 Profile 配置和全局凭据，`search` 选择提供商并执行请求，`retry` 负责失败后的密钥切换与退避。各服务在 `provider/` 下使用独立子包，复用父包的协议处理函数与结果格式。

在仓库根目录使用 go.mod 锁定的 SDK：

```sh
go mod download
go test -mod=readonly -race ./...
go vet -mod=readonly ./...
golangci-lint run
go run github.com/AlonaBot/AlonaBot/scripts/commentcheck .
go -C "$(go list -m -f '{{.Dir}}' github.com/AlonaBot/AlonaBot)" install ./cmd/alonabot
alonabot check .
alonabot test .
```

七种提供商的集成测试仅使用本地 HTTP fixture。新增提供商时同步配置、翻译、参考文档与 fixture。技能继续由模板子模块维护。

[编码规范](../../standards/zh-CN/README.md) · [发布](releasing.md)
