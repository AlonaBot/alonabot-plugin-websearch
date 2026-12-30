# Developing Web Search

[简体中文](../zh-CN/README.md)

`plugin.go` registers the tool and citation hook. `internal/agent` handles their callbacks. `internal/provider/provider.go` selects each provider and defines its configuration fields and key requirements. Provider subpackages share request helpers, decoders, and result types from `provider/protocol`. `internal/config` reads the current Profile and selected service settings. `internal/search` executes requests and rotates keys between searches. `internal/retry` handles key changes after failures and backoff.

At the repository root, use the SDK pinned in go.mod:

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

The integration test uses local HTTP fixtures for all seven providers. When adding a provider, update configuration, translations, reference docs and the fixture. Shared skills stay in the template submodule.

[Coding standards](../../standards/en/README.md) · [Release](releasing.md)
