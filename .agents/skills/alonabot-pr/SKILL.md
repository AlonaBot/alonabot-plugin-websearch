---
name: alonabot-pr
description: 准备、创建或更新插件的 PR，或诊断其 GitHub Actions 时使用；核对授权、当前 head 的检查和模板，不执行隐含的合并、发布或生产验证。
---

# 交付插件的 PR 与检查 CI

在当前插件的工作区根目录定位资料，不按 `SKILL.md` 的位置推算。先读该仓的 `AGENTS.md`，再从 `docs/agent/index.md` 找对应说明；旧仓没有该索引时，仅按 `AGENTS.md` 中存在的路径读取。

本技能负责 PR 范围与当前提交的证据。阅读目标仓根 `CONTRIBUTING.zh-CN.md`（没有则按 `AGENTS.md` 查找），并核对其 `.github/workflows/`。

## 发布前核对范围

核对仓库、base、head、独立 worktree 与最终 diff，确认只包含该任务和必要的相邻调整。用户未明确要求时不 commit 或 push；创建 PR 的要求授权该 PR 必需的提交与推送，但不授权 merge、tag、release 或生产 secret。

提交消息、PR 标题和 squash 消息使用 `type(scope): 中文摘要`；破坏性变更使用 `type(scope)!:`，正文独立写 `BREAKING CHANGE: 影响及迁移方式`。按目标仓的 `.github/PULL_REQUEST_TEMPLATE.md`填写实际变更、验证与兼容性风险，只勾选事实成立的确认项。用户可见变化同步 `changelog/`。CI 会拒绝个人维护资料和本机工具目录（`.claude/`、`spec/`、`docs/specs/`、`docs/adr/`、`docs/goals/` 等）。

## 创建并读取当前检查

有授权时推送专用分支并创建或更新 PR，不 force-push。用已认证的 `gh` 核对结果 URL 和当前 head SHA：

```sh
gh pr checks PR_NUMBER
gh run view RUN_ID --log-failed
```

`Repository` 检查空白与 main 文件范围；`Component checks` 只在改动 Go、依赖、组件资源或 CI 时运行。没有运行组件检查不等于验证通过。

## 修复 CI 的实际原因

先读 workflow 和它执行的命令，定位首个因果错误及 run、attempt 和 SHA。区分代码失败、环境缺失和基础设施故障；只有改动或明确的基础设施问题才值得重跑。不为了通过 CI 放宽依赖或信任边界。

交付 PR URL、当前检查结果和仍影响合并的事项。
