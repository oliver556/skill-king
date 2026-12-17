# AI 工具官方安装渠道

> 版本：v1.0 ｜ 状态：权威事实库 ｜ 官方渠道核验日期：2026-07-17（基线复核：2026-12-17，现行注册表已扩展至 12 项，详见 `internal/aitool/registry.go`）

核验日期：2026-07-17。

| Tool | Channel | Package ID | Ownership query | Latest query | Install | Update | Repair | Uninstall | Elevation | Official source |
|---|---|---|---|---|---|---|---|---|---|---|
| Codex CLI | npm | `@openai/codex` | `npm list -g --depth=0 --json` | `npm view @openai/codex version --json` | `npm install -g @openai/codex@<version>` | 同安装命令，版本为 `latest` | 重装当前或目标版本 | `npm uninstall -g @openai/codex` | 取决于 npm prefix 权限；不自动使用 sudo | [OpenAI Codex README](https://github.com/openai/codex/blob/main/README.md) |
| Codex CLI | Homebrew cask | `codex` | `brew list --cask --versions codex` | `brew info --cask --json=v2 codex` | `brew install --cask codex` | `brew upgrade --cask codex` | `brew reinstall --cask codex` | `brew uninstall --cask codex` | Homebrew 正常配置下不需要 | [Homebrew Codex cask](https://formulae.brew.sh/cask/codex) |
| Claude Code CLI | npm | `@anthropic-ai/claude-code` | `npm list -g --depth=0 --json` | `npm view @anthropic-ai/claude-code version --json` | `npm install -g @anthropic-ai/claude-code@<version>` | `npm install -g @anthropic-ai/claude-code@latest` | 重装当前或目标版本 | `npm uninstall -g @anthropic-ai/claude-code` | 官方明确禁止 sudo npm；权限错误应修复 npm prefix | [Claude Code setup](https://code.claude.com/docs/en/setup) |
| Claude Code CLI | Homebrew cask | `claude-code` | `brew list --cask --versions claude-code` | `brew info --cask --json=v2 claude-code` | `brew install --cask claude-code` | `brew upgrade --cask claude-code` | `brew reinstall --cask claude-code` | `brew uninstall --cask claude-code` | Homebrew 正常配置下不需要 | [Homebrew Claude Code cask](https://formulae.brew.sh/cask/claude-code) |

只有表中完整、官方、可拆分为 executable + argv 的渠道可以进入 `supportedChannels`。官方安装脚本需要 shell 管道，不进入首批自动执行范围。
