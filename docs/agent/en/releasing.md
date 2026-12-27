# Packaging and releases

[简体中文](../zh-CN/releasing.md)

Run the [development checks](development.md), confirm the source and version in plugin.yaml, and prepare both changelogs. With maintainer approval, a matching version tag triggers the [Release workflow](../../../.github/workflows/release.yml), which uses [release.sh](../../../scripts/release.sh) to build archives for five targets. Confirm release notes before sharing the release. Diagnose failed runs before retrying.

The workflow verifies all five targets and installs and activates the Linux amd64 archive in a temporary Core. Once checks pass and the draft is ready, `FlanChanXwO` approves publication in `release-approval`.
