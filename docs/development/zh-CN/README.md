# 开发网页搜索插件

[English](../en/README.md)

`plugin.go` 注册工具和引用 Hook，`internal/agent` 处理两者的回调。`internal/provider/provider.go` 统一接入各提供商，声明配置字段和密钥要求。各服务子包复用 `provider/protocol` 的请求、解码和结果类型。`internal/config` 读取当前 Profile 和所选服务的配置，`internal/search` 执行搜索并轮询密钥，`internal/retry` 负责失败后的密钥切换与退避。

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
