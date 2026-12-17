# Skill 路径与管理策略

> 版本：v1.0 ｜ 状态：权威事实库 ｜ 官方事实核验日期：2026-07-17（基线复核：2026-12-17）

## 文档定位

本文是 Skill King 关于 Skill 目录、作用域、扫描和写入行为的唯一权威来源。

本文只定义 Skill。Harness 配置、MCP、Plugin、Instruction、Rule 和 Command 的路径继续参考
[`harness-official-configuration-paths.md`](harness-official-configuration-paths.md) 和
[`docs/03-tech-design.md`](../03-tech-design.md)。若其他文档中的 Skill 路径或管理规则与本文冲突，以本文为准。

- 覆盖：Codex、Claude Code、Cursor、OpenCode、OpenClaw、Antigravity。
- 官方事实核验日期：2026-07-17。
- 产品策略确认日期：2026-07-17。
- 信息来源：各 Harness 官方文档或官方源码仓库。

## 产品边界

Skill King 是用户级 Skill 管理器，管理对象是用户从外部安装、导入或自行编写的 Skill，以及这些 Skill 到各 Harness 的用户级绑定。

项目级 Skill 属于项目源码。它跟随 Git、分支、代码评审和项目维护流程，不进入 Skill King 的全局资产生命周期。项目级 Skill 即使被 Harness 官方支持，也不代表 Skill King 应扫描、接管或写入。

| 作用域 | 典型来源 | Skill King 行为 |
|---|---|---|
| `USER` | 商城安装、外部导入、用户自定义 | 完整管理：扫描、导入、编辑、更新、删除、绑定 |
| `PLUGIN` | Harness Plugin Package 内置 Skill | 识别来源和所有权；更新、启停、卸载跟随 Plugin 生命周期 |
| `REPO` / `WORKSPACE` | 项目或工作区提交的 Skill | 不进入全局管理；默认不扫描、不写入、不接管 |
| `ADMIN` | 管理员、MDM、容器镜像部署 | 不接管、不写入；仅允许独立诊断能力只读检查 |
| `SYSTEM` | Harness 随产品内置 | 只记录 Harness 能力；不扫描用户文件系统 |

## 术语

官方事实与 Skill King 产品行为必须分开表达。

### 官方路径状态

| 状态 | 含义 |
|---|---|
| `推荐` | Harness 官方当前主推的位置 |
| `支持` | Harness 官方明确读取，但不一定是首选 |
| `兼容` | Harness 为兼容其他工具或旧版本而读取 |
| `未公开` | 没有公开稳定契约，不自行猜测 |

### Skill King 行为

| 行为 | 含义 |
|---|---|
| `管理` | 进入 Skill King 资产生命周期 |
| `扫描` | 只读发现，可成为待确认候选项 |
| `写入` | 创建受管目录或指向规范源的受管软连接 |
| `诊断` | 独立检查，不进入普通资产列表 |
| `忽略` | 不扫描、不展示、不写入 |

`推荐`、`支持`、`兼容`描述 Harness；`管理`、`扫描`、`写入`、`诊断`、`忽略`描述 Skill King。两组状态不可互相替代。

## 用户级路径总表

### 原生或推荐路径

| Harness | 用户级路径 | 官方状态 | Skill King 扫描 | Skill King 写入 | 说明 |
|---|---|---|---|---|---|
| Codex | `$HOME/.agents/skills/<name>/SKILL.md` | 推荐 | 是 | 是 | Codex 用户级唯一默认写入目标 |
| Claude Code | `$HOME/.claude/skills/<name>/SKILL.md` | 推荐 | 是 | 是 | Claude Code 用户级唯一默认写入目标 |
| Cursor | `$HOME/.cursor/skills/<name>/SKILL.md` | 推荐 | 是 | 是 | 使用专属目录保持 Cursor 开关独立 |
| Cursor | `$HOME/.agents/skills/<name>/SKILL.md` | 推荐 | 是 | 否 | Cursor 官方一等读取的共享目录；可能由 Codex 绑定拥有 |
| OpenCode | `$HOME/.config/opencode/skills/<name>/SKILL.md` | 推荐 | 是（只读） | 后置 | OpenCode 用户级唯一默认写入目标 |
| OpenClaw | `$HOME/.openclaw/skills/<name>/SKILL.md` | 推荐 | 后置 | 后置 | OpenClaw 用户级唯一默认写入目标 |
| OpenClaw | `$HOME/.agents/skills/<name>/SKILL.md` | 推荐 | 后置 | 否 | 共享目录；可能由 Codex 绑定拥有 |
| Antigravity | `$HOME/.gemini/config/skills/<name>/SKILL.md` | 推荐 | 是 | 是 | Antigravity 用户级专属目录，保持独立开关 |
| Antigravity | `$HOME/.agents/skills/<name>/SKILL.md` | 支持 | 是 | 否 | 共享目录；可能由 Codex 绑定拥有 |

### 兼容或迁移路径

| Harness | 用户级路径 | 官方状态 | Skill King 行为 | 说明 |
|---|---|---|---|---|
| Codex | `$HOME/.codex/skills/<name>/SKILL.md` | 未公开为当前 Skill 位置 | 只读扫描，不写入 | Skill King 将其作为既有安装和迁移候选项，不宣称为当前官方路径 |
| Cursor | `$HOME/.claude/skills/<name>/SKILL.md` | 兼容 | 只读扫描，不写入 | 可能由 Claude Code 绑定拥有 |
| Cursor | `$HOME/.codex/skills/<name>/SKILL.md` | 兼容 | 只读扫描，不写入 | 可能是旧 Codex 安装 |
| OpenCode | `$HOME/.claude/skills/<name>/SKILL.md` | 兼容 | 只读扫描，不写入 | 可能由 Claude Code 绑定拥有 |
| OpenCode | `$HOME/.agents/skills/<name>/SKILL.md` | 兼容 | 只读扫描，不写入 | 可能由 Codex 绑定拥有 |
| Antigravity | `$HOME/.agents/skills/<name>/SKILL.md` | 兼容 | 只读扫描，不写入 | 可能由 Codex 绑定拥有 |

兼容路径只形成“Harness 可以发现”的观察关系，不形成该 Harness 的直接受管绑定。删除某个 Harness 的专属绑定后，兼容路径仍可能让该 Harness 继续发现同一 Skill。

## 每个 Harness 的读取边界

### Codex

Codex 官方读取四类 Skill：

| 作用域 | 路径 | Skill King 策略 |
|---|---|---|
| `USER` | `$HOME/.agents/skills` | 扫描、管理、写入 |
| `REPO` | 从 `$CWD/.agents/skills` 向上到 `$REPO_ROOT/.agents/skills` 的每一层 | 忽略；由项目和 Git 管理 |
| `ADMIN` | `/etc/codex/skills` | 普通资产扫描忽略；独立诊断可只读检查 |
| `SYSTEM` | OpenAI 随 Codex 内置 | 不扫描文件系统 |

`/etc/codex/skills` 由管理员、MDM、自动化脚本或容器镜像部署，不是普通用户安装 Skill 的默认位置，也不是 Codex 内置 Skill 的稳定文件目录。

### Claude Code

| 作用域 | 路径 | 官方状态 | Skill King 策略 |
|---|---|---|---|
| `USER` | `$HOME/.claude/skills` | 推荐 | 扫描、管理、写入 |
| `REPO` | `$REPO_ROOT/.claude/skills` | 推荐 | 忽略；由项目和 Git 管理 |
| nested `REPO` | 子目录 `.claude/skills` | 支持 | 忽略；由项目和 Git 管理 |
| `PLUGIN` | `<plugin-root>/skills` | 支持 | 跟随 Plugin 生命周期 |

### Cursor

| 作用域 | 路径 | 官方状态 | Skill King 策略 |
|---|---|---|---|
| `USER` dedicated | `$HOME/.cursor/skills` | 推荐 | 扫描、管理、写入 |
| `USER` shared | `$HOME/.agents/skills` | 推荐 | 只读扫描，不写入 |
| `USER` compatibility | `$HOME/.claude/skills` | 兼容 | 只读扫描，不写入 |
| `USER` compatibility | `$HOME/.codex/skills` | 兼容 | 只读扫描，不写入 |
| `REPO` | `.cursor/skills`、`.agents/skills` 及兼容项目目录 | 推荐或兼容 | 忽略；由项目和 Git 管理 |

Cursor 将 `.agents/skills` 与 `.cursor/skills` 并列为自动加载位置；只有 `.claude/skills` 和 `.codex/skills` 被官方明确称为兼容目录。Skill King 仍只向 `.cursor/skills` 写入，原因是绑定所有权和独立开关，不代表 `.agents/skills` 官方地位较低。

### OpenCode

| 作用域 | 路径 | 官方状态 | Skill King 策略 |
|---|---|---|---|
| `USER` dedicated | `$HOME/.config/opencode/skills` | 推荐 | 当前只读扫描；管理和写入后置 |
| `USER` compatibility | `$HOME/.claude/skills` | 兼容 | 当前只读扫描，不写入 |
| `USER` compatibility | `$HOME/.agents/skills` | 兼容 | 当前只读扫描，不写入 |
| `REPO` dedicated | `.opencode/skills` | 推荐 | 忽略；由项目和 Git 管理 |
| `REPO` compatibility | `.claude/skills`、`.agents/skills` | 兼容 | 忽略；由项目和 Git 管理 |

OpenCode 官方从当前工作目录向 Git worktree 根逐层查找项目目录。这是 Harness 读取能力，不改变 Skill King 不管理项目级 Skill 的产品边界。

### OpenClaw

| 作用域 | 路径 | 官方状态 | Skill King 策略 |
|---|---|---|---|
| `USER` managed | `$HOME/.openclaw/skills` | 推荐 | 后置扫描、管理、写入 |
| `USER` shared | `$HOME/.agents/skills` | 推荐 | 后置只读扫描，不写入 |
| `WORKSPACE` | `$OPENCLAW_WORKSPACE/skills` | 推荐 | 忽略；由 Workspace 管理 |
| `WORKSPACE` agent | `$OPENCLAW_WORKSPACE/.agents/skills` | 推荐 | 忽略；由 Workspace 管理 |
| `EXTRA` | `skills.load.extraDirs` | 支持 | 默认忽略，不进入全局管理 |
| `SYSTEM` | OpenClaw 随产品内置 | 支持 | 不扫描文件系统 |

### Antigravity

| 作用域 | 路径 | 官方状态 | Skill King 策略 |
|---|---|---|---|
| `USER` dedicated | `$HOME/.gemini/config/skills` | 推荐 | 扫描、管理、写入 |
| `USER` compatibility | `$HOME/.agents/skills` | 兼容 | 只读扫描，不写入 |
| `REPO` | `.agents/skills`（及 `.agent/` 等工作区目录） | 推荐 | 忽略；由项目和 Git 管理 |
| `SYSTEM` | `$HOME/.gemini/antigravity/builtin/skills` | 支持 | 不扫描文件系统 |

## 写入规则

Skill King 只向以下用户级目标写入：

| Harness | 默认写入目标 |
|---|---|
| Codex | `$HOME/.agents/skills/<name>` |
| Claude Code | `$HOME/.claude/skills/<name>` |
| Cursor | `$HOME/.cursor/skills/<name>` |
| OpenCode | `$HOME/.config/opencode/skills/<name>` |
| OpenClaw | `$HOME/.openclaw/skills/<name>` |
| Antigravity | `$HOME/.gemini/config/skills/<name>` |

写入必须遵守：

1. 真实内容先进入 `<SK_DATA>/shared/skills/<name>/` 规范源。
2. Harness 目标只创建受管目录或指向规范源的受管软连接。
3. 不向兼容目录主动写入。
4. 不向项目、Workspace、ADMIN 或 SYSTEM 位置写入。
5. 同一物理 Skill 可产生多个 Harness 发现关系，但只能记录一次资产来源。
6. 删除绑定只删除能证明由 Skill King 拥有的目标，不删除其他管理器或项目拥有的内容。

## 扫描与页面语义

默认发现只扫描用户级路径。页面必须区分：

- `受管资产`：已进入 Skill King 规范源。
- `待确认候选项`：从用户级原生、共享或兼容目录发现，但尚未接管。
- `Plugin Component`：由 Plugin Package 提供，生命周期归 Plugin。
- `可被 Harness 发现`：来自原生、共享或兼容目录的实际可用性。
- `Skill King 直接绑定`：Skill King 对目标路径拥有可证明的写入所有权。

项目级、Workspace、ADMIN 和 SYSTEM Skill 不进入上述默认列表。未来若增加项目审计或管理员诊断，应使用独立入口和独立状态，不复用用户级“管理”语义。

## 当前实现状态

当前代码已按本文收口：

- 普通扫描只生成用户级 roots，不生成项目级 roots，也不扫描 `/etc/codex/skills`。
- `/skills/scan` 只接受空请求并扫描 USER Skill，响应不再返回 `projectContext`。
- 新建 bind 只允许 USER scope。已有 REPO binding 只能按 manifest 中可证明的所有权解绑；无唯一匹配时拒绝操作。
- `ProjectContext` 仍保留在 Plan 持久化结构中，用于兼容既有 Plan 数据；它不再扩大普通 Skill 扫描范围，也不允许新建 REPO binding。
- Cursor scanner 中 `.agents/skills` 的 `compatible` 是 Skill King 所有权关系，不是 Cursor 官方路径等级；页面文案不得混淆两种语义。
- OpenCode 用户级根目录当前参与只读扫描，绑定和写入仍后置；OpenClaw adapter 整体后置。

## 官方来源

- [Codex: Build skills](https://learn.chatgpt.com/docs/build-skills#where-to-save-skills)
- [Claude Code: Extend Claude with skills](https://code.claude.com/docs/en/skills)
- [Cursor: Skills](https://cursor.com/docs/skills)
- [OpenCode: Skills](https://opencode.ai/docs/skills/)
- [OpenClaw: Skills](https://docs.openclaw.ai/tools/skills)

## 维护规则

1. 新增或升级 Harness 前，先核对官方一手来源。
2. 官方读取能力与 Skill King 管理策略分别更新，不混用状态。
3. 新增用户级写入目标必须有官方稳定路径和明确所有权边界。
4. 项目级读取能力可以记录，但不得自动扩大为 Skill King 管理范围。
5. 其他文档不得复制本文完整路径矩阵，只能引用本文。
