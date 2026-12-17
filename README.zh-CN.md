<h1 align="center">Skill King</h1>

[English](README.md) · [文档导航中心](DOCS.md) · [产品需求文档](docs/01-prd.md)

<p align="center">
  <strong>本地优先的 AI 编程工具资产控制面 —— 一核双壳（Go 核心 + Vue Web UI + macOS SwiftUI 原生客户端）。</strong><br />
  统一管理 Skills、Rules、Hooks、MCP Server、Slash Commands、Codex Plugins 与本机 AI 工具，内置 Plan/Apply 预览、强制自动备份与历史一键回滚。
</p>

<p align="center">
  <a href="https://www.gnu.org/licenses/agpl-3.0.html">
    <img src="https://img.shields.io/badge/license-AGPL--3.0-111827?style=flat-square" alt="License: AGPL-3.0" />
  </a>
</p>

## 为什么做 Skill King

Codex、Claude Code、Cursor、OpenCode、OpenClaw、Antigravity 等 AI 编程工具的扩展与配置分散在各自目录中，手工维护极易漂移或写坏。Skill King 在严格**纯本地、零遥测**前提下提供统一治理工作台：

- **一核双壳架构**：Go 单二进制（`cmd/skill-king`）统一承载扫描、Plan/Apply、跨进程锁、自动备份、审计与回滚；Vue 3 Web 端（`frontend/`）与 macOS 26 SwiftUI 原生端（`macos/`）保持薄壳，通过 `api/openapi.yaml` 消费唯一核心，严禁直写宿主配置。
- **安全写入闭环**：写入前先生成只读 Plan 预览影响路径与风险，执行前强制跨进程锁与内容哈希复核，自动备份（不可关闭），中途失败自动回滚，并支持在操作历史中发起手动回滚。
- **零遥测与本地隐私**：默认仅绑定 `127.0.0.1`（Sidecar 模式强制 32 字节 stdin Bearer Token 与 EOF 自动退出），MCP 环境变量严格脱敏，Doctor 报告自动脱敏 `$HOME`。

## 当前已落地能力（v0.1.0 基线）

- **总览与环境诊断（Doctor）**：全资产唯一去重统计、7 类待处理队列（单模块异常降级隔离）、本地服务健康状态及环境/路径/权限逐项诊断（`skill-king doctor` / `/api/doctor`）。
- **Skill 全生命周期**：6 大 Harness 只读扫描、多管理器来源归因与分组、统一共享库存采纳与按工具独立软链启停、受管 Skill 编辑与目录级三方合并更新、`skills.sh` 发现与不可变 GitHub revision 单次获取安装。
- **跨工具配置治理**：
  - **Rules 全局规则**：五端扫描、未纳管块去重采纳、全局/单端排序、Diff 预览与 `SKILL_KING_MANAGED_START/END` 托管区块安全合并。
  - **Hooks 治理**：五类 Hook 源扫描、僵尸 Hook 置顶诊断、只读插件 Hook 保护与按文件聚合备份清理。
  - **MCP Server**：五端扫描、`maskedEnv` 敏感值脱敏与断链路径一键修复。
  - **Slash Commands**：五端 `.md` 命令漂移检测与带备份同步/删除。
- **Codex Plugin 与 AI 工具管理**：Codex Plugin 发现、来源分组、注册链完全接管及启停/更新/非破坏卸载；12 项 AI 工具注册表（6 受管 CLI + 6 只读桌面端）检测、npm 镜像源与自动回退官方源。
- **统一日志、手动回滚与全屏设置**：应用日志 SSE 实时流、三类操作聚合筛选、操作历史手动回滚 Plan/Apply，以及 Web/macOS 双端全屏设置工作区（macOS `Cmd+,` 切入、`ESC` 返回）。

## 本地开发与构建

```sh
# 1. 编译 Go 核心二进制
go build -o skill-king ./cmd/skill-king

# 2. 运行本地环境诊断
./skill-king doctor

# 3. 启动本地 Web 开发栈
npm run dev

# 4. 构建本地 macOS SwiftUI 开发包（需 macOS 26+）
bash packaging/macos/build-dev-app.sh
```

## 沙盒测试与规范校验

所有自动化测试与冒烟脚本均在临时沙盒中运行，严禁读写本机真实 `$HOME`：

```sh
# 隔离沙盒一键验证（Go 单测 + Vue 单测/类型检查 + Swift 单测 + 真实 HTTP 冒烟）
bash scripts/smoke-test.sh

# 大厂规范一致性校验（PRD / 追溯矩阵 / 测试用例 / 提交规范 / OpenAPI / DOCS.md）
bash scripts/check.sh
```

更多工程文档请见 [文档导航中心（DOCS.md）](DOCS.md)，AI 协作与变更协议请见 [AGENTS.md](AGENTS.md)。
