# Coding standards

[简体中文](../zh-CN/coding-standards.md)

Follow the [Core coding standards](https://github.com/AlonaBot/AlonaBot/blob/main/docs/agent/standards/README.md). Keep SDK registration in plugin.go and provider contracts beside their decoder and request builder. Use gofmt, Chinese responsibility comments and English diagnostics. Preserve partial results and cancellation. Exercise provider contracts through local fixtures; keep real credentials, scratch tests and runtime state out of commits.
