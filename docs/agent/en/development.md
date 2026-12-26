# Developing Web Search

[简体中文](../zh-CN/development.md)

The root New in plugin.go registers the tool and citation hook. In the root package, search.go orchestrates requests, attempt.go executes an HTTP attempt, retry.go decides key rotation and wait periods, provider_*.go maps wire protocols, and sources.go normalizes results.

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

The integration test uses local HTTP fixtures for all six providers. When adding a provider, update configuration, translations, reference docs and the fixture. Shared skills stay in the template submodule.

[Coding standards](coding-standards.md) · [Release](releasing.md)
