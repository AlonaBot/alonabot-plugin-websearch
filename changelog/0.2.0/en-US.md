## [0.2.0] - 2026-12-26

### Changed

- **Requires Core v0.7.0**: this release uses component protocol 3.0 and must be upgraded together with Core and the other components. Back up your data first. Older Core versions cannot load this package, and Core v0.7.0 cannot load older packages. ([#10](https://github.com/AlonaBot/alonabot-plugin-websearch/pull/10))
- Built with Go 1.27.5, which includes upstream security fixes in the standard library.

### Fixed

- Failed searches state the reason, such as a missing API key, an invalid key, or an unreachable service. Previously the Agent only saw that the search failed. ([#9](https://github.com/AlonaBot/alonabot-plugin-websearch/pull/9))
