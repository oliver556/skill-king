# AI Harness 官方路径与 Skill King 目标对照

> 版本：v1.0 ｜ 状态：权威事实库 ｜ 官方事实核验日期：2026-07-17（基线复核：2026-12-17）
> Skill 目录、作用域、扫描和写入策略统一以 [`skill-path-policy.md`](skill-path-policy.md) 为准。本文中的 Skill 表保留为 Harness 综合资料；发生冲突时不具有优先级。

## 文档定位

本文同时回答两个问题：

1. Harness 官方公开了哪些配置、Skill、MCP、Instruction 和 Command 位置？
2. Skill King 的规范源存放在哪里，实际扫描或投放到哪个官方位置？

详细的 Skill 路径策略以 [`skill-path-policy.md`](skill-path-policy.md) 为准；其他资产的安全写入、托管区块合并、冲突与回滚规则以 [`docs/03-tech-design.md`](../03-tech-design.md) 为准。

- 覆盖：Codex、Claude Code、Cursor、OpenCode、OpenClaw、Gemini CLI。
- P0：Codex、Claude Code、Cursor。
- 后置：OpenCode、OpenClaw。
- 官方事实核验日期：2026-07-12。
- Codex Skills、Plugins 与 Config 补充核验日期：2026-07-15。
- 信息来源：各产品官方文档或官方源码仓库。

## 路径变量与作用域

- `$HOME`：运行 Skill King 和 Harness 的当前操作系统账户主目录。macOS 示例：`/Users/jamison`。它不是仓库根目录。
- `$REPO_ROOT`：当前 Git 仓库或项目的顶层根目录。
- `$CWD`：启动 Harness 时的当前工作目录，可以是 `$REPO_ROOT` 下的子目录。
- `$CODEX_HOME`：Codex 用户配置根目录，默认为 `$HOME/.codex`。
- `$OPENCLAW_WORKSPACE`：OpenClaw Agent Workspace，不是通用 Git 仓库占位符。
- `<SK_DATA>`：Skill King 平台数据根目录。

作用域与文件物理位置必须分开理解：文件位于 `$HOME` 下，不代表其内部所有数据都是 USER 作用域。例如 Claude Code 可以在 `$HOME/.claude.json` 内保存本地项目作用域的 MCP 数据。

## 状态定义

官方状态只使用以下固定值：

- `推荐`：官方当前主推的新配置位置或方式。
- `支持`：官方明确支持，但不一定是首选。
- `实验性`：官方提供，但契约仍可能变化。
- `兼容`：为兼容其他工具或旧版本而读取。
- `已弃用`：仍可使用，但官方建议迁移。
- `未支持`：官方明确没有该位置或能力。
- `未公开`：官方没有公开稳定文件路径，Skill King 不应自行猜测。

Skill King 状态只使用：`P0 写入`、`P0 扫描`、`P0 只读`、`后置`、`不采用`。官方状态和 Skill King 实现状态不得混写在同一单元格。

## Skill King 规范源

### 平台数据根

| 平台 | Skill King 位置 | King 状态 | 说明 |
|---|---|---|---|
| macOS | `$HOME/Library/Application Support/skill-king` | P0 写入 | MVP 主平台 |
| Linux | `${XDG_DATA_HOME:-$HOME/.local/share}/skill-king` | P0 写入 | 遵循 XDG data 目录 |
| Windows | 平台数据目录，尚未固化 | 后置 | 不进入 MVP 写入范围 |

### 规范资产

| 资产 | King 规范源 | King 状态 | 说明 |
|---|---|---|---|
| Skill | `<SK_DATA>/shared/skills/<name>/` | P0 写入 | 受管 Skill 的唯一主副本 |
| MCP | `<SK_DATA>/shared/mcp/servers/<name>.json` | P0 写入 | 规范化 MCP 定义，再投影到 Harness |
| Prompt / Command | `<SK_DATA>/shared/prompts/<name>/source.md` | 后置 | 不盲目软连接到不同格式的 Harness |
| Instruction / Rule | `<SK_DATA>/shared/instructions/<name>/source.md` | P0 只读 | MVP 只扫描和展示，不统一写入 |
| Plugin Package | `<SK_DATA>/plugins/packages/<plugin-id>/<version>/` | P0 只读 | MVP 只读发现和组件所有权识别 |

## 用户级 Skill 快速对照

| Harness | King 状态 | King 规范源 | King 默认投放 | 官方 USER 位置 | 官方状态 | 差异说明 |
|---|---|---|---|---|---|---|
| Codex | P0 写入 | `<SK_DATA>/shared/skills/<name>/` | `$HOME/.agents/skills/<name>` | `$HOME/.agents/skills/<name>` | 推荐 | 无差异；`$HOME/.codex` 是 Codex 配置根，不是当前推荐 Skill 目录 |
| Claude Code | P0 写入 | 同上 | `$HOME/.claude/skills/<name>` | `$HOME/.claude/skills/<name>` | 推荐 | 无差异 |
| Cursor | P0 写入 | 同上 | `$HOME/.cursor/skills/<name>` | `$HOME/.cursor/skills/<name>` | 推荐 | Cursor 也推荐 `$HOME/.agents/skills/<name>`；King 不把共享目录作为 Cursor 直接投放目标 |
| OpenCode | 后置 | 同上 | `$HOME/.config/opencode/skills/<name>` | `$HOME/.config/opencode/skills/<name>` | 推荐 | 路径无差异；MVP 不写入 |
| OpenClaw | 后置 | 同上 | `$HOME/.openclaw/skills/<name>` | `$HOME/.openclaw/skills/<name>` | 推荐 | 选择 Managed / Local 目录作为直接投放目标；MVP 不写入 |

## Codex

### 主配置

| 作用域 | King 处理 | 官方位置 | 官方状态 | 差异说明 |
|---|---|---|---|---|
| USER | 扫描；MCP 只做结构化局部投影 | `$HOME/.codex/config.toml` | 推荐 | King 不接管或软连接整个配置文件 |
| REPO | 扫描；只在用户选定且信任项目后投影 | `$REPO_ROOT/.codex/config.toml` 到 `$CWD/.codex/config.toml` | 推荐 | Codex 按项目根到 CWD 的层级加载，近处优先 |
| PROFILE | 只读扫描 | `$CODEX_HOME/<profile>.config.toml` | 支持 | 通过 `--profile` 选择，不是 Skill 位置 |

### Skills

| 作用域 | King 规范源 | King 投放 / 扫描 | 官方位置 | 官方状态 | 差异说明 |
|---|---|---|---|---|---|
| USER | `<SK_DATA>/shared/skills/<name>/` | 投放到 `$HOME/.agents/skills/<name>` | `$HOME/.agents/skills/<name>/SKILL.md` | 推荐 | 目标一致；官方明确跟随 Skill 目录软连接 |
| REPO root | 同上 | 用户选定项目后投放到 `$REPO_ROOT/.agents/skills/<name>` | `$REPO_ROOT/.agents/skills/<name>/SKILL.md` | 推荐 | 目标一致 |
| REPO CWD chain | 同上 | 扫描 `$CWD` 到 `$REPO_ROOT` 的 `.agents/skills`；不因 CWD 变化自动写入 | `$CWD/.agents/skills` 逐层到 `$REPO_ROOT/.agents/skills` | 推荐 | 扫描一致；King 写入必须由用户明确选定目标目录 |
| ADMIN | 无 | 只读检测，不写入 | `/etc/codex/skills/<name>/SKILL.md` | 支持 | 管理员或容器级位置，不属于 King 用户资产 |
| SYSTEM | 无 | 不扫描文件系统，只接受 Harness 能力信息 | OpenAI 随 Codex 内置 | 支持 | 无稳定用户文件路径 |

### MCP

| 作用域 | King 规范源 | King 投影 | 官方位置 / 节点 | 官方状态 | 差异说明 |
|---|---|---|---|---|---|
| USER | `<SK_DATA>/shared/mcp/servers/<name>.json` | 局部 upsert `$HOME/.codex/config.toml` | `$HOME/.codex/config.toml` 的 `mcp_servers.<name>` | 推荐 | 不替换整个 TOML 文件 |
| REPO | 同上 | 局部 upsert 用户选定项目的 `.codex/config.toml` | `$REPO_ROOT/.codex/config.toml` 到 `$CWD/.codex/config.toml` 的 `mcp_servers.<name>` | 推荐 | 项目需受信任；不依赖启动 CWD 自动决定写入目标 |

### Plugins

Codex Plugin 必须拆成五层理解。五层不是五个都能软连接的目录：

```text
1. Plugin 源码根目录
   └── 2. 包结构：.codex-plugin/plugin.json、skills/、hooks/、.mcp.json 等
           ↓ 3. Marketplace 注册文件通过 source.path 指向源码根
4. Codex 安装缓存：Codex 安装后复制并从缓存副本加载
           ↓
5. 启用状态：Codex 在 config.toml 保存每个 Plugin 的开关状态
```

| 层 | 类型 | Skill King 位置 / 做法 | Codex 官方位置 | 官方状态 | 实际含义 |
|---|---|---|---|---|---|
| 1 | Plugin 源码根目录 | 规范包为 `<SK_DATA>/plugins/packages/<plugin-id>/<version>/`；P0 只读发现，不创建安装 | 位置可自定；官方个人示例为 `$HOME/.codex/plugins/<plugin-name>/`，仓库示例为 `$REPO_ROOT/plugins/<plugin-name>/` | 支持 | 这两处是推荐整理示例，不是强制目录；Codex 不会仅因文件夹放在 `$CODEX_HOME` 下就自动安装 |
| 2 | Plugin 包结构 | P0 解析 manifest 及其声明的组件相对路径 | 必需入口 `<plugin-root>/.codex-plugin/plugin.json`；`skills/`、`hooks/`、`assets/`、`.mcp.json`、`.app.json` 位于 `<plugin-root>/` | 支持 | `.codex-plugin/` 内只放 `plugin.json`；manifest 路径描述包内部结构，不是安装目录 |
| 3 | Repo Marketplace 注册 | P0 只读解析 catalog；不把“已注册”当成“已安装” | `$REPO_ROOT/.agents/plugins/marketplace.json` | 支持 | `plugins[].source.path` 指向 Plugin 源码根，路径相对 Marketplace root、以 `./` 开头且不得越出 root |
| 3 | Repo Marketplace 兼容注册 | P0 只读解析 catalog | `$REPO_ROOT/.claude-plugin/marketplace.json` | 兼容 | Codex 为兼容旧 Marketplace 布局读取该文件 |
| 3 | Personal Marketplace 注册 | P0 只读解析 catalog；不整文件软连接 | `$HOME/.agents/plugins/marketplace.json` | 支持 | 个人 Plugin 从这里进入可浏览、可安装列表；一个 Marketplace 可注册多个 Plugin |
| 4 | Plugin 安装缓存 | P0 只读发现，证据状态记为 `cached`；不得把缓存当 Skill King 规范源 | `$CODEX_HOME/plugins/cache/$MARKETPLACE_NAME/$PLUGIN_NAME/$VERSION/` | 支持 | 本地 Plugin 的 `$VERSION` 为 `local`；安装后 Codex 从缓存副本加载，不直接从 Marketplace 指向的源码根加载 |
| 5 | Plugin 启用状态 | P0 只读；P2 才通过 Codex adapter 管理启停，不软连接整个文件 | `$CODEX_HOME/config.toml` | 支持 | Codex 支持每个 Plugin 单独开关；官方只公开状态文件，本文不猜测未公开或可能变化的具体 TOML key |

以 `superpowers` 为例，个人源码可按官方示例整理为：

```text
$HOME/.codex/plugins/superpowers/
├── .codex-plugin/
│   └── plugin.json
├── skills/
├── scripts/
└── ...
```

对应五层实际路径：

```text
源码根：      $HOME/.codex/plugins/superpowers/
Manifest：    $HOME/.codex/plugins/superpowers/.codex-plugin/plugin.json
注册文件：    $HOME/.agents/plugins/marketplace.json
source.path： ./.codex/plugins/superpowers
安装缓存：    $CODEX_HOME/plugins/cache/<marketplace-name>/superpowers/local/
启用状态：    $CODEX_HOME/config.toml
```

`$HOME/.agents/plugins/marketplace.json` 中的最小注册项可写成：

```json
{
  "name": "personal-local",
  "plugins": [
    {
      "name": "superpowers",
      "source": {
        "source": "local",
        "path": "./.codex/plugins/superpowers"
      },
      "policy": {
        "installation": "AVAILABLE",
        "authentication": "ON_INSTALL"
      },
      "category": "Productivity"
    }
  ]
}
```

若源码仍放在 `$HOME/.codex/superpowers/`，它只能算自定义或历史源码位置。Marketplace 可以显式指向 `./.codex/superpowers`，但它不是 Codex 官方示例源码目录，也不是安装缓存目录。官方文档中的 `$CODEX_HOME/computer-use/config.toml` 是 Computer Use 旧版 allow-list 路径，当前会迁移到新的设置；它更不能据此推导“所有 Plugin 都安装在 `$CODEX_HOME` 顶层”。

因此，Plugin 页面开关不能照搬独立 Skill 的“创建 / 删除目录软连接”：安装动作由 Marketplace 解析和 Codex 缓存安装完成，启停动作写入 Codex 自己的 Plugin 状态；Skill King P0 只读展示五层证据，P2 才实现官方 Plugin 安装与独立启停 adapter。

### Instructions、Rules 与 Custom Prompts

| 类型 | 作用域 | King 做法 | 官方位置 | 官方状态 | 差异说明 |
|---|---|---|---|---|---|
| Instructions | USER | P0 只读扫描 | `$CODEX_HOME/AGENTS.md` 或 `$CODEX_HOME/AGENTS.override.md` | 推荐 | 不默认写入用户指令 |
| Instructions | REPO | P0 只读扫描 | `$REPO_ROOT/AGENTS.md` 到 `$CWD/AGENTS.md`，同层可用 `AGENTS.override.md` | 推荐 | 不替换团队文件 |
| Rules | USER / REPO | P0 只读扫描 | 对应 `.codex/rules/*.rules` | 实验性 | 不在 MVP 写入实验性契约 |
| Custom Prompts | USER | 只扫描和迁移提示，新资产使用 Skill | `$CODEX_HOME/prompts/*.md` | 已弃用 | 官方建议迁移到 Skills |
| Custom Prompts | REPO | 不采用 | 无项目级 Custom Prompts 路径 | 未支持 | 不自行创建 `.codex/prompts` 契约 |

### 官方来源

- [Build skills](https://learn.chatgpt.com/docs/build-skills#where-to-save-skills)
- [Build plugins：Plugin structure](https://learn.chatgpt.com/docs/build-plugins#plugin-structure)
- [Build plugins：Marketplace metadata](https://learn.chatgpt.com/docs/build-plugins#marketplace-metadata)
- [Build plugins：How the ChatGPT desktop app uses marketplaces](https://learn.chatgpt.com/docs/build-plugins#how-the-chatgpt-desktop-app-uses-marketplaces)
- [Config basics](https://learn.chatgpt.com/docs/config-file/config-basic)
- [AGENTS.md](https://learn.chatgpt.com/docs/agent-configuration/agents-md)
- [MCP](https://learn.chatgpt.com/docs/extend/mcp)
- [Rules](https://learn.chatgpt.com/docs/agent-configuration/rules)
- [Custom Prompts](https://learn.chatgpt.com/docs/custom-prompts)

## Claude Code

### 主配置

| 作用域 | King 处理 | 官方位置 | 官方状态 | 差异说明 |
|---|---|---|---|---|
| USER | 只读扫描 settings；MCP 另按命名项投影 | `$HOME/.claude/settings.json` | 推荐 | King 不接管整个 settings 文件 |
| REPO shared | 只读扫描 | `$REPO_ROOT/.claude/settings.json` | 推荐 | 团队共享文件，King 不默认写入 |
| REPO local | 只读扫描 | `$REPO_ROOT/.claude/settings.local.json` | 推荐 | 当前用户的项目覆盖，通常不提交 |
| APP state | 只对受管 MCP 命名项做结构化写入 | `$HOME/.claude.json` | 支持 | 文件可同时容纳 USER 和 LOCAL PROJECT 逻辑作用域 |

### Skills

| 作用域 | King 规范源 | King 投放 / 扫描 | 官方位置 | 官方状态 | 差异说明 |
|---|---|---|---|---|---|
| USER | `<SK_DATA>/shared/skills/<name>/` | 投放到 `$HOME/.claude/skills/<name>` | `$HOME/.claude/skills/<name>/SKILL.md` | 推荐 | 目标一致；官方明确支持 Skill 目录软连接 |
| REPO | 同上 | 用户选定项目后投放到 `$REPO_ROOT/.claude/skills/<name>` | `$REPO_ROOT/.claude/skills/<name>/SKILL.md` | 推荐 | 目标一致 |
| nested REPO | 同上 | 只扫描已存在子目录；写入必须显式选择 | `$CWD/.claude/skills/<name>/SKILL.md` | 支持 | 不因 CWD 变化自动创建 |
| PLUGIN | 所属 Plugin Package | 先做 Plugin ownership 扫描，组件不创建独立安装记录 | `<plugin-root>/skills/<name>/SKILL.md` | 支持 | Plugin Skill 的更新和卸载由 Plugin Installation 控制 |

### MCP

| 作用域 | King 规范源 | King 投影 | 官方位置 / 节点 | 官方状态 | 差异说明 |
|---|---|---|---|---|---|
| USER | `<SK_DATA>/shared/mcp/servers/<name>.json` | 局部 upsert `$HOME/.claude.json` | `$HOME/.claude.json` 顶层 `mcpServers.<name>` | 推荐 | 通过 `claude mcp add --scope user` 可产生同等官方结果 |
| REPO shared | 同上 | 局部 upsert `$REPO_ROOT/.mcp.json` | `$REPO_ROOT/.mcp.json` 顶层 `mcpServers.<name>` | 推荐 | 团队共享；首次连接需用户确认 |
| LOCAL PROJECT | 同上 | 局部 upsert `$HOME/.claude.json` 中的项目记录 | `$HOME/.claude.json` 对应项目的 `mcpServers.<name>` | 推荐 | 物理文件在 `$HOME`，逻辑作用域仍是 LOCAL PROJECT |

### Plugins

| 类型 | 作用域 | King 做法 | 官方位置 | 官方状态 | 差异说明 |
|---|---|---|---|---|---|
| Plugin manifest | PACKAGE | P0 只读解析 | `<plugin-root>/.claude-plugin/plugin.json` | 推荐 | strict Plugin 的默认 Skill 目录为 `<plugin-root>/skills/` |
| Marketplace catalog | USER | P0 只读解析，证据状态只记为 `catalog` | `$HOME/.claude/plugins/known_marketplaces.json` | 支持 | Marketplace checkout 不证明其中 Plugin 已安装 |
| Plugin cache | USER | P0 只读发现，证据状态只记为 `cached` | `$HOME/.claude/plugins/cache/<marketplace>/<plugin>/<revision>/` | 支持 | cache 存在不证明启用；不得直接形成 active ownership |
| Plugin installation index | USER | 不猜测安装状态 | 无公开稳定路径 | 未公开 | 后续可接官方只读 CLI 查询；第五步不从 cache 反推 |

### Instructions、Rules 与 Commands

| 类型 | 作用域 | King 做法 | 官方位置 | 官方状态 | 差异说明 |
|---|---|---|---|---|---|
| Instructions | USER | P0 只读扫描 | `$HOME/.claude/CLAUDE.md` | 推荐 | 不默认写入用户指令 |
| Instructions | REPO | P0 只读扫描 | `$REPO_ROOT/CLAUDE.md` 或 `$REPO_ROOT/.claude/CLAUDE.md` | 推荐 | 不替换团队文件 |
| Instructions | LOCAL PROJECT | P0 只读扫描 | `$REPO_ROOT/CLAUDE.local.md` | 推荐 | 不默认写入 |
| Rules | USER | P0 只读扫描 | `$HOME/.claude/rules/*.md` | 推荐 | MVP 不做跨 Harness 规则转换 |
| Rules | REPO | P0 只读扫描 | `$REPO_ROOT/.claude/rules/*.md` | 推荐 | 同上 |
| Commands | USER | 只扫描和迁移提示，新内容优先 Skill | `$HOME/.claude/commands/*.md` | 兼容 | Custom Commands 已并入 Skills |
| Commands | REPO | 只扫描和迁移提示，新内容优先 Skill | `$REPO_ROOT/.claude/commands/*.md` | 兼容 | Custom Commands 已并入 Skills |

### 官方来源

- [Settings](https://code.claude.com/docs/en/settings)
- [Skills](https://code.claude.com/docs/en/skills)
- [MCP](https://code.claude.com/docs/en/mcp)
- [Memory and CLAUDE.md](https://code.claude.com/docs/en/memory)
- [.claude directory](https://code.claude.com/docs/en/claude-directory)

## Cursor

### 主配置

| 作用域 | King 处理 | 官方位置 | 官方状态 | 差异说明 |
|---|---|---|---|---|
| USER | 不猜测或写入通用主配置 | 无单一公开通用配置文件 | 未公开 | Skill、MCP、Rules 分别使用官方公开位置 |
| REPO | 不猜测或写入通用主配置 | 无单一公开通用配置文件 | 未公开 | 同上 |

### Skills

| 作用域 | King 规范源 | King 投放 / 扫描 | 官方位置 | 官方状态 | 差异说明 |
|---|---|---|---|---|---|
| USER dedicated | `<SK_DATA>/shared/skills/<name>/` | 直接投放到 `$HOME/.cursor/skills/<name>` | `$HOME/.cursor/skills/<name>/SKILL.md` | 推荐 | 目标一致；软连接语义发布前必须实测 |
| USER shared | 同上 | 只计算间接发现，不作为 Cursor 直接投放目标 | `$HOME/.agents/skills/<name>/SKILL.md` | 推荐 | 这里可能是 Codex 直接绑定；Cursor UI 必须显示实际发现来源 |
| REPO dedicated | 同上 | 用户选定项目后投放到 `$REPO_ROOT/.cursor/skills/<name>` | `$REPO_ROOT/.cursor/skills/<name>/SKILL.md` | 推荐 | 目标一致 |
| REPO shared | 同上 | 只计算间接发现，不默认直接投放 | `$REPO_ROOT/.agents/skills/<name>/SKILL.md` | 推荐 | 避免一个共享绑定被误当成多个 Harness 独立绑定 |
| USER compatibility | 同上 | 只读扫描 | `$HOME/.claude/skills/` 和 `$HOME/.codex/skills/` | 兼容 | 不对兼容目录新建 Cursor 绑定 |
| REPO compatibility | 同上 | 只读扫描 | `$REPO_ROOT/.claude/skills/` 和 `$REPO_ROOT/.codex/skills/` | 兼容 | 同上 |

### MCP、Rules 与 Commands

| 类型 | 作用域 | King 做法 | 官方位置 | 官方状态 | 差异说明 |
|---|---|---|---|---|---|
| MCP | USER | 局部 upsert 受管命名项 | `$HOME/.cursor/mcp.json` 的 `mcpServers.<name>` | 推荐 | 不替换整个 JSON 文件 |
| MCP | REPO | 局部 upsert 受管命名项 | `$REPO_ROOT/.cursor/mcp.json` 的 `mcpServers.<name>` | 推荐 | 同上 |
| Project Rules | REPO | P0 只读扫描 | `$REPO_ROOT/.cursor/rules/*.mdc` | 推荐 | 普通 `.md` 不按 Project Rule 处理 |
| AGENTS.md | REPO chain | P0 只读扫描 | `$REPO_ROOT/AGENTS.md` 到 `$CWD/AGENTS.md` | 推荐 | 不替换团队指令 |
| User Rules | USER | 只记录检测结果，不猜测文件 | Customize → Rules | 支持 | 官方未公开稳定文件路径 |
| Team Rules | TEAM | 只记录 Harness 能力，不扫描本地路径 | Cursor Dashboard | 支持 | 不是本地文件投放面 |
| Commands | USER / REPO | 不向 `.cursor/commands` 写入，新工作流使用 Skill | 无稳定公开的 Markdown Command 目录 | 未公开 | 不自行创建文件契约 |

### Plugins

| 类型 | 作用域 | King 做法 | 官方位置 | 官方状态 | 差异说明 |
|---|---|---|---|---|---|
| Plugin cache root | USER | 只检测根存在，不遍历推断 ownership | `$HOME/.cursor/plugins` | 支持 | 官方管理块称其为 Plugin cache，但子目录与安装状态契约未公开 |
| Plugin manifest | PACKAGE | 第五步不建立 ownership claim | 无公开稳定路径 | 未公开 | 返回 `plugin_contract_unpublished` 诊断，不把缓存 Skill 误记为 Plugin Component |
| Plugin installation index | USER | 不猜测安装或启用 | 无公开稳定路径 | 未公开 | 独立 Skill 仍按 Cursor Skills 官方目录扫描 |

### 官方来源

- [Skills](https://cursor.com/docs/skills)
- [MCP](https://cursor.com/docs/mcp)
- [Rules](https://cursor.com/docs/rules)
- [CLI slash commands](https://cursor.com/docs/cli/reference/slash-commands)

## OpenCode（后置）

### 配置、Skills 与 MCP

| 类型 | 作用域 | King 做法 | 官方位置 | 官方状态 | 差异说明 |
|---|---|---|---|---|---|
| 主配置 | USER | 后置；当前只读发现 | `$HOME/.config/opencode/opencode.json` | 推荐 | 支持 JSON 和 JSONC |
| 主配置 | REPO | 后置；当前只读发现 | `$REPO_ROOT/opencode.json` | 推荐 | 从 CWD 向上定位 Git 根 |
| 自定义配置 | USER / REPO | 后置 | `$OPENCODE_CONFIG` 或 `$OPENCODE_CONFIG_DIR` | 支持 | 实现 adapter 时必须纳入解析 |
| Skill | USER | 后置投放到专属目录 | `$HOME/.config/opencode/skills/<name>/SKILL.md` | 推荐 | 软连接语义需实测 |
| Skill | REPO | 后置投放到专属目录 | `$REPO_ROOT/.opencode/skills/<name>/SKILL.md` | 推荐 | 软连接语义需实测 |
| Skill 兼容 | USER | 只读计算间接发现 | `$HOME/.claude/skills/` 和 `$HOME/.agents/skills/` | 兼容 | 不在兼容目录新建 OpenCode 直接绑定 |
| Skill 兼容 | REPO | 只读计算间接发现 | `$REPO_ROOT/.claude/skills/` 和 `$REPO_ROOT/.agents/skills/` | 兼容 | 同上 |
| MCP | USER | 后置；局部投影 `mcp.<name>` | `$HOME/.config/opencode/opencode.json` 的 `mcp.<name>` | 推荐 | 不替换整个配置文件 |
| MCP | REPO | 后置；局部投影 `mcp.<name>` | `$REPO_ROOT/opencode.json` 的 `mcp.<name>` | 推荐 | 同上 |

### Instructions 与 Commands

| 类型 | 作用域 | King 做法 | 官方位置 | 官方状态 | 差异说明 |
|---|---|---|---|---|---|
| Instructions | USER | 后置只读扫描 | `$HOME/.config/opencode/AGENTS.md` | 推荐 | 不默认写入 |
| Instructions | REPO | 后置只读扫描 | `$REPO_ROOT/AGENTS.md` | 推荐 | 不默认写入 |
| Instructions 兼容 | USER / REPO | 后置只读扫描 | `$HOME/.claude/CLAUDE.md` 或 `$REPO_ROOT/CLAUDE.md` | 兼容 | 仅在对应 `AGENTS.md` 不存在时回退 |
| Commands | USER | 后置渲染受管文件 | `$HOME/.config/opencode/commands/*.md` | 推荐 | Command 格式不与其他 Harness 盲目软连接 |
| Commands | REPO | 后置渲染受管文件 | `$REPO_ROOT/.opencode/commands/*.md` | 推荐 | 同上 |

### 官方来源

- [Config](https://opencode.ai/docs/config/)
- [Skills](https://opencode.ai/docs/skills/)
- [MCP servers](https://opencode.ai/docs/mcp-servers/)
- [Rules](https://opencode.ai/docs/rules/)
- [Commands](https://opencode.ai/docs/commands/)

## OpenClaw（后置）

### 配置与 Workspace

| 类型 | 作用域 | King 做法 | 官方位置 | 官方状态 | 差异说明 |
|---|---|---|---|---|---|
| 主配置 | USER / Gateway | 后置；未来只做结构化局部投影 | `$HOME/.openclaw/openclaw.json` | 推荐 | 必须是普通文件；不软连接整个配置 |
| 默认 Workspace | USER | 后置只读发现 | `$HOME/.openclaw/workspace` | 推荐 | Agent 默认工作目录 |
| Profile Workspace | USER | 后置只读发现 | `$HOME/.openclaw/workspace-<profile>` | 支持 | 非 default Profile 的默认值 |
| 自定义 Workspace | USER | 后置只读发现 | `$OPENCLAW_WORKSPACE_DIR` 或 `agents.defaults.workspace` | 支持 | 需解析环境变量或配置覆盖 |

### Skills

| 优先级 | 作用域 | King 规范源 | King 投放 / 扫描 | 官方位置 | 官方状态 | 差异说明 |
|---|---|---|---|---|---|---|
| 1 | WORKSPACE | `<SK_DATA>/shared/skills/<name>/` | 后置；只在用户明确选定 Workspace 后投放 | `$OPENCLAW_WORKSPACE/skills/<name>/SKILL.md` | 推荐 | 软连接跳出 Workspace 时需配置信任根 |
| 2 | WORKSPACE agent | 同上 | 后置只读扫描 | `$OPENCLAW_WORKSPACE/.agents/skills/<name>/SKILL.md` | 推荐 | 不作为 King 默认直接投放位置 |
| 3 | USER shared | 同上 | 只计算间接发现 | `$HOME/.agents/skills/<name>/SKILL.md` | 推荐 | 可能来自 Codex 直接绑定 |
| 4 | USER managed | 同上 | 后置默认投放到 `$HOME/.openclaw/skills/<name>` | `$HOME/.openclaw/skills/<name>/SKILL.md` | 推荐 | King 选择此位置作为 OpenClaw 直接绑定 |
| 5 | SYSTEM bundled | 无 | 不扫描用户文件系统 | OpenClaw 安装包内置 | 支持 | 不是 King 可管资产 |
| 6 | EXTRA | 同上 | 后置只读扫描 | `skills.load.extraDirs` | 支持 | 需解析配置的额外目录 |

### MCP 与 Workspace Instructions

| 类型 | 作用域 | King 做法 | 官方位置 | 官方状态 | 差异说明 |
|---|---|---|---|---|---|
| MCP | USER / Gateway | 后置；局部投影受管命名项 | `$HOME/.openclaw/openclaw.json` 的 `mcp.servers.<name>` | 推荐 | 不替换整个 JSON5 文件 |
| MCP | PROJECT | 不采用 | 无独立项目级 MCP 文件 | 未支持 | 不自行创建非官方契约 |
| Instructions | WORKSPACE | 后置只读扫描 | `$OPENCLAW_WORKSPACE/AGENTS.md` | 推荐 | 其他 Workspace 文件使用同样策略 |
| Commands | USER / WORKSPACE | 新工作流使用 Skill，不自建 Markdown Command 目录 | Gateway 内置、Plugin 或 Skill 命令 | 支持 | 官方没有独立普通 Markdown Command 目录 |

OpenClaw Workspace 还可包含 `SOUL.md`、`USER.md`、`IDENTITY.md`、`TOOLS.md`、`HEARTBEAT.md`、`BOOT.md`、`BOOTSTRAP.md` 和 `MEMORY.md`。King 对这些文件的当前状态均为“后置只读扫描”，不进行默认写入。

### 官方来源

- [Configuration](https://docs.openclaw.ai/gateway/configuration)
- [Agent workspace](https://docs.openclaw.ai/concepts/agent-workspace)
- [Skills](https://docs.openclaw.ai/tools/skills)
- [MCP](https://docs.openclaw.ai/cli/mcp)
- [Slash commands](https://docs.openclaw.ai/tools/slash-commands)

## Gemini CLI

### 主配置与 MCP

| 类型 | 作用域 | King 做法 | 官方位置 | 官方状态 | 差异说明 |
|---|---|---|---|---|---|
| 主配置 | USER | 只读扫描，MCP 仅做结构化局部投影 | `$HOME/.gemini/settings.json` | 推荐 | 严禁整文件软链或破坏同文件内 `theme`、`hooks`、`tools`、`selectedAuthType` 等无关配置 |
| MCP | USER | P0 写入；局部 upsert `mcpServers.<name>` | `$HOME/.gemini/settings.json` 的 `mcpServers.<name>` | 推荐 | `stdio` 映射 `command`/`args`/`env`/`cwd`/`timeout`；`http` 映射 `httpUrl`（兼容读取 `url`）/`headers` |

### 官方来源

- [Gemini CLI Configuration & MCP](https://github.com/google-gemini/gemini-cli/blob/main/docs/tools/mcp-server.md)

## 跨 Harness 间接发现

| 实际目录 | King 直接投放对象 | 官方状态 | 会读取的 Harness | King 差异处理 |
|---|---|---|---|---|
| `$HOME/.agents/skills/` | Codex | Codex / OpenClaw：推荐；Cursor：推荐；OpenCode：兼容 | Codex、Cursor、OpenCode、OpenClaw | 一份物理资产记录多个 Harness 发现关系，不重复计数 |
| `$HOME/.claude/skills/` | Claude Code | Claude Code：推荐；Cursor / OpenCode：兼容 | Claude Code、Cursor、OpenCode | 其他 Harness 标记为间接可用，不冒充直接绑定 |
| `$HOME/.cursor/skills/` | Cursor | 推荐 | Cursor | 只影响 Cursor 直接绑定 |
| `$HOME/.config/opencode/skills/` | OpenCode | 推荐 | OpenCode | MVP 只读，后置写入 |
| `$HOME/.openclaw/skills/` | OpenClaw | 推荐 | OpenClaw | MVP 只读，后置写入 |

UI 必须分开显示“King 直接投放位置”和“Harness 实际发现位置”。删除某个 Harness 的受管直接绑定，不代表该 Harness 已经不能从兼容目录发现同一 Skill。

## 持续复核要求

- 新增 Harness adapter 或升级 Harness 大版本前，必须重新核对官方来源。
- 官方只公开目录、不明确软连接语义时，不得把“本机测试可用”写成“官方支持”。
- 每行路径必须保留独立官方状态，状态附加条件必须放入“差异说明”，不得混入状态值。
- 用户主目录统一写为 `$HOME`，不得使用 shell 的主目录缩写。
