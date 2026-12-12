---
name: alonabot-develop
description: 实现、诊断、重构或设计插件的代码时使用；先确定所有者、调用者与兼容性，再做最小而完整的修改，不夹带无关重构。
---

# 开发插件

在当前插件的工作区根目录定位资料，不按 `SKILL.md` 的位置推算。先读该仓的 `AGENTS.md`，再从 `docs/agent/index.md` 找对应说明；旧仓没有该索引时，仅按 `AGENTS.md` 中存在的路径读取。

按当前插件的编码规范、开发指南和贡献流程落实变更。SDK 用法见[组件开发文档](https://alonabot.github.io/)。

## 确定责任和完成条件

读取需求、受影响实现、调用者、已有测试与当前 diff，确认分支和基线；Git 写操作使用独立 worktree。从 `plugin.go` 和 `cmd/` 核对公开入口，沿实际注册代码找到处理器，不假定每个插件都有命令或同一套目录。

对 Bug 先追踪输入、责任层和可复现失败；对新行为明确使用者、可观察结果和兼容性影响。需要 Core 或 SDK 配合的改动先在 Core 仓库确认方向，不在本仓绕过 SDK 或复制 Core 的逻辑。

## 在一个所有者内完成修改

遵循 Google Go Style Guide 与当前插件的编码规范。只在信任边界校验，优先 SDK 已有能力、具体类型与标准库，声明就近放在所属包。若有生成资产或 `go:generate` 指令，按本仓流程同步；修改内部契约时核对所有调用方和已发布格式。

本次触及的包文档、类型字段和函数阶段按[注释技能](../alonabot-code-commenting/SKILL.md)补齐。新依赖须先说明必要性与替代方案并取得维护者批准；新增限额、重试或降级须有现行行为或可复现故障依据。

## 验证并交付

按[测试技能](../alonabot-test/SKILL.md)选择最小有效证据，同步受影响的调用者、资源、使用文档和 changelog。较大改动按[审查技能](../alonabot-review/SKILL.md)检查最终 diff。

交付说明位置、实际行为、命令结果和未运行项。实现完成不等于已获 commit、push、PR 或 merge 授权；创建 PR 时再使用 [PR 技能](../alonabot-pr/SKILL.md)。
