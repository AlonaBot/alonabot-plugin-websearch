# Developing Web Search

[简体中文](../zh-CN/README.md)

`plugin.go` registers the tool and citation hook. `internal/agent` handles the tool and citation hook. Under `internal/`, `config` reads Profile settings and global credentials, `search` selects the provider and executes requests, and `retry` handles key rotation after failures and backoff. Each service has its own subpackage under `provider/` and shares the parent package’s protocol helpers and result format.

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
