# Skill King · 交互与 UI 设计说明（02-design）

> 版本：v1.0 ｜ 状态：基线对齐（待小李总签核） ｜ 负责人：小李总

| 版本 | 日期 | 变更内容 | 关联 CR |
|---|---|---|---|
| v1.0 | 2026-12-17 | 汇总 Web（Vue 3 + shadcn-vue）与 macOS（SwiftUI Liquid Glass）双端信息架构、核心流程图、页面与 REQ 映射、全状态文案与双端设计门禁 | - |

> **现行主设计稿（权威视觉基线）**：
> - Web 端主原型：[skill-manager-sidebar-v13.html](../output/designs/skill-manager-sidebar-v13.html)
> - macOS 端主原型：[skill-king-macos-liquid-glass.html](../output/designs/skill-king-macos-liquid-glass.html)
> - Web 组件工程规范：[frontend-component-development-standard.md](standards/frontend-component-development-standard.md)
> - 历史原型（V2~V12）已只读归档至 `docs/archive/designs/`。

---

## 1. 信息架构与页面地图（Web + macOS 双端）

Skill King 采用「侧栏主导航 + 详情主画布 + 独立全屏设置工作区」的双端统一架构；Web 端通过 Vue Router 管理路由（`frontend/src/router/index.ts`），macOS 端通过原生 `NavigationSplitView` + `AppStore.selectedSection` / `settingsModeActive` 驱动。

```mermaid
flowchart LR
  Shell["应用壳层 (Web AppShell / macOS NativeSplitWindow)"]
  Shell --> P01["P-01 总览 (/overview)"]
  Shell --> P02["P-02 AI 工具 (/tools)"]
  Shell --> P03["P-03 扩展资产 - Skills (/assets?kind=skills)"]
  Shell --> P04["P-04 扩展资产 - Commands (/assets?kind=slash-commands)"]
  Shell --> P05["P-05 扩展资产 - MCP (/assets?kind=mcp)"]
  Shell --> P06["P-06 Plugins (/plugins & /plugins/:id)"]
  Shell --> P07["P-07 全局规则 Rules (/rules)"]
  Shell --> P08["P-08 Hooks 治理 (/hooks)"]
  Shell --> P09["P-09 扩展商城 (/marketplace)"]
  Shell --> P10["P-10 统一日志与回滚 (/logs)"]
  Shell --> P11["P-11 全屏设置与 Doctor (/settings / Cmd+,)"]

  P03 --> M01["M-01 Skill 详情/编辑/三方合并弹窗"]
  P03 --> M02["M-02 Plan 预览与 Apply 确认弹窗"]
  P06 --> M02
  P09 --> M02
  P10 --> M03["M-03 Rollback Plan 预览弹窗"]
  P07 --> M04["M-04 Rules Diff 预览与未纳管采纳弹窗"]
  P02 --> M05["M-05 AI 工具执行实时流弹窗"]
```

---

## 2. 核心用户流程

### 2.1 Plan / Apply 安全写入与失败自动回滚流程（P0）

```mermaid
flowchart TD
  Start["用户触发写入 (采纳/绑定/编辑/更新/删除/Plugin/回滚)"] --> CreatePlan["POST 创建 Plan (只读预检 + 15min TTL)"]
  CreatePlan --> HasConflict{"存在冲突或不可应用？"}
  HasConflict -- "是 (canApply=false)" --> BlockUI["M-02/M-03 展示冲突路径与阻止原因，Apply 按钮禁用"]
  HasConflict -- "否" --> Preview["展示影响路径、文件变更与风险提示"]
  Preview --> Confirm{"用户确认执行？"}
  Confirm -- "取消" --> Close["关闭弹窗，零文件改动"]
  Confirm -- "确认" --> Apply["POST /api/plans/{planId}/apply"]
  Apply --> LockCheck{"文件锁/哈希/TTL 校验通过？"}
  LockCheck -- "锁冲突 423 / 过期 409/422" --> StaleErr["提示外部修改或并发锁，引导重新扫描生成 Plan"]
  LockCheck -- "通过" --> Backup["自动备份受影响路径至 backups/{opId}"]
  Backup --> Mutate{"原子替换 + 复扫后置校验"}
  Mutate -- "成功" --> Done["写入 SQLite 审计 + Toast 成功 + 刷新视图"]
  Mutate -- "中途失败" --> AutoRB["自动从备份恢复原文件 + 写 rollback_* 事件"]
  AutoRB --> FailUI["展示失败原因与自动回滚结果，可跳转 P-10 查日志"]
```

### 2.2 Rules 未纳管块采纳与托管区块 Diff 同步流程（P0）

```mermaid
flowchart TD
  Scan["GET /api/rules 扫描 5 端规则文件"] --> Status{"目标端状态？"}
  Status -- "unmanaged" --> Adopt["打开采纳弹窗：选择并入基线/工具专属或保留外部"]
  Adopt --> Diff
  Status -- "drift / missing" --> Diff["GET /api/rules/targets/{id}/diff 预览托管区块 Diff"]
  Status -- "synced" --> Ready["展示已同步徽标"]
  Diff --> ConfirmSync{"确认同步？"}
  ConfirmSync -- "取消" --> EndCancel["不写磁盘"]
  ConfirmSync -- "确认" --> Sync["POST /api/rules/sync (备份 -> 仅重写 SKILL_KING_MANAGED 区块)"]
  Sync --> DoneSync["保留区块外用户内容并刷新各端状态"]
```

### 2.3 macOS Sidecar 握手与断连恢复流程（P0）

```mermaid
flowchart TD
  Launch["Finder 启动 SkillKing.app"] --> Path["解析登录 Shell PATH (Homebrew/nvm/~/.local/bin)"]
  Path --> Token["生成 32B 随机 Token 并经 stdin 传给 skill-king-core"]
  Token --> Handshake{"15s 内收到 stdout JSON 握手？"}
  Handshake -- "是" --> Connected["状态灯变绿 Core :port，加载 Overview"]
  Handshake -- "否 / 进程异常退出" --> FailedView["显示 ContentUnavailableView 故障页 + 错误摘要"]
  FailedView --> Retry["用户点击“重试连接”重新拉起 Sidecar"]
```

---

## 3. 页面说明与需求映射

| 页面 ID 与名称 | 覆盖的 REQ | Web 路由 / macOS 视图 | 核心区块与交互规则 | 设计稿链接 / 原型版本 |
|---|---|---|---|---|
| P-01 总览页 | REQ-001, REQ-004, REQ-020 | `/overview` · `OverviewPage.vue` / `MainWindowView.overviewContent` | 4 张核心指标卡（唯一资产去重计数）、待处理中心队列（点击直达对应筛选项）、AI 工具状态、最近操作与本地服务健康度；单模块降级提示不阻塞整页 | `skill-manager-sidebar-v13.html` / `skill-king-macos-liquid-glass.html` |
| P-02 AI 工具页 | REQ-018, REQ-019, REQ-020 | `/tools` · `ToolsPage.vue` / `ToolsViews.swift` | 12 项注册表分组展示（6 受管 CLI + 6 只读桌面端）；CLI 更新单击直发、卸载二次弹窗确认且默认保留配置；支持打开 npm 镜像源与自动回退配置 | `skill-manager-sidebar-v13.html` |
| P-03 扩展资产 - Skills | REQ-005, REQ-006, REQ-007, REQ-008, REQ-009, REQ-010 | `/assets?kind=skills` · `SkillWorkspace.vue` / `SkillsViews.swift` | 顶部分段切换「使用中 / 待确认」；按来源可折叠分组；支持按 Harness 独立开关绑定、导入文件夹、批量采纳与进入 M-01 详情 | `skill-manager-sidebar-v13.html` |
| P-04 扩展资产 - Commands | REQ-011 | `/assets?kind=slash-commands` · `CommandsWorkspace` / `CommandsViews.swift` | 五端 `.md` 命令列表、同步/漂移状态标签、编辑器（含未保存离开拦截）及带备份同步/删除操作 | `skill-manager-sidebar-v13.html` |
| P-05 扩展资产 - MCP | REQ-012 | `/assets?kind=mcp` · `McpWorkspace` / `MCPViews.swift` | 五端 MCP 列表、`stdio`/`http` 筛选、健康/问题统计、`maskedEnv` 只读掩码展示与 `broken_path` 一键修复 | `skill-manager-sidebar-v13.html` |
| P-06 Plugins 页与详情 | REQ-021, REQ-022, REQ-010 | `/plugins`, `/plugins/:id` · `PluginsPage.vue` / `PluginsViews.swift` | 来源分组展示已安装 Codex Plugin 与可更新筛选；详情页展示注册链证据、包含组件列表（标 `origin_plugin_id`）及启停/更新/卸载 Plan 入口 | `skill-manager-sidebar-v13.html` |
| P-07 Rules 全局规则页 | REQ-023, REQ-024 | `/rules` · `RulesPage.vue` / `RulesViews.swift` | 三段切换「通用基线 / 工具专属 / 各端生效状态」；支持拖拽或按钮调整全局/单端排序、未纳管块采纳与 Diff 预览后同步 | `skill-manager-sidebar-v13.html` |
| P-08 Hooks 治理页 | REQ-025 | `/hooks` · `HooksPage.vue` / `HooksViews.swift` | 五类 Hook 源扫描清单；僵尸 Hook 置顶高亮；Antigravity 插件 Hook 禁用勾选并标“只读插件保护”；支持批量带备份清理 | `skill-manager-sidebar-v13.html` |
| P-09 扩展商城页 | REQ-013, REQ-014, REQ-010 | `/marketplace` · `MarketplacePage.vue` / `MarketplaceViews.swift` | `skills.sh` 热门流与 ≥ 2 字符搜索、无限滚动与骨架屏；详情展示 GitHub 仓库/revision/安全校验，点击安装生成 InstallIntent 走 M-02 | `skill-manager-sidebar-v13.html` |
| P-10 统一日志与回滚页 | REQ-015, REQ-016 | `/logs` · `LogsPage.vue` / `LogsViews.swift` | 顶部分段切换「应用日志（SSE 实时流）/ 操作日志（Skill + Plugin + AI Tool 聚合筛选）」；带备份且未回滚的历史操作提供“回滚”按钮进入 M-03 | `skill-manager-sidebar-v13.html` |
| P-11 全屏设置与 Doctor | REQ-003, REQ-017, REQ-026 | `/settings` · `SettingsPage.vue` / `SettingsView.swift` | 左侧分组导航（通用、Harness 与工具源、存储与备份、环境诊断 Doctor）+ 关键词即时过滤；macOS 支持 `Cmd+,` 切入、`ESC` 返回；自动备份开关锁定只读启用；Doctor 支持一键复制脱敏诊断报告 | `skill-king-macos-liquid-glass.html` |
| M-01~M-05 核心弹窗组 | REQ-006~REQ-010, REQ-016, REQ-018, REQ-024 | `SkillDetailDialog`、`RollbackPlanDialog` 等 / macOS `.sheet` | 统一承载编辑与三方合并（M-01）、写入 Plan 预览确认（M-02）、手动回滚预览（M-03）、Rules Diff/采纳（M-04）、AI CLI 实时输出流（M-05，关闭即销毁） | `skill-manager-sidebar-v13.html` |

---

## 4. 全状态与边界值设计

| 页面 / 组件 | 状态类型 | 展示规则与精确文案 | 用户可执行动作 |
|---|---|---|---|
| 全局列表（Skills / Plugins / MCP / Commands / Rules / Hooks） | 空态（Empty） | 居中图标 + 明确场景文案（如“当前无待确认 Skill，所有本地能力均已同步” / “暂无操作记录”）+ 主引导按钮 | 点击“重新扫描本机”或跳转商城/新建规则 |
| 总览 / 资产列表 / 商城卡片 | 加载态（Loading） | 固定高度骨架屏（Web `Skeleton.vue` / macOS `SkeletonViews.swift`），保持布局零抖动 | 禁止重复提交写操作，允许切换其他侧栏导航 |
| API 失败 / Sidecar 断连 | 错误态（Error） | 顶部错误条或 `ContentUnavailableView` 展示明确错误码与可读原因（如“Go Core Sidecar 启动失败” / “部分模块加载降级”） | 点击“重试连接”或“重新扫描” |
| 离线 / 只读权限异常 | 无权限 / 离线态 | 商城显示“无法连接 skills.sh 或 GitHub，本地资产管理不受影响”；Doctor 对只读目录标红并给出精确 `chmod u+rwX "<path>"` 修复命令 | 继续使用本地离线功能，或复制修复命令后复检 |
| 写入确认弹窗（M-02 / M-03 / M-04） | **风险与影响路径预览态**（Skill King 专属） | 强制列出每一条受影响绝对路径、操作类型（新增/修改/删除/恢复备份）、是否将自动备份及风险摘要；未加载完预览前确认按钮禁用 | 审阅路径与 Diff 后点击“确认执行”或“取消” |
| 写入确认弹窗（M-02 / M-03） | **冲突 / Plan 过期阻止态**（Skill King 专属） | 检出同名内容冲突、三方合并重叠冲突、`external_modification` 或 15 分钟 TTL 过期时，红色警告区列出冲突文件路径，“确认执行”按钮锁定禁用 | 关闭弹窗并点击“重新扫描”或手动处理外部变更后重新生成 Plan |
| 长路径 / 0 值 / 小屏（390px）/ 暗色模式 | 边界值 | 路径与名称使用 `truncate` + Tooltip 完整展示；数字统计统一 `tabular-nums`；Web 390px 窄屏侧栏自动折叠为抽屉；双端支持浅色/深色/跟随系统 | 悬停查看全路径；窄屏通过顶栏菜单按钮展开导航 |

---

## 5. 双端设计规范引用与门禁自检

### 5.1 Web 端规范（Vue 3 + shadcn-vue + TailwindCSS）
- 严格遵循 `docs/standards/frontend-component-development-standard.md`：shadcn-vue 基础原语 + TailwindCSS utility-first + `lucide-vue-next` 图标库 + `AppDialog` / `AlertDialog` 统一弹窗基座。
- 每次 UI 结构变更须满足：Vitest 单测通过、Playwright Axe 无障碍零严重违规、视觉基线快照受控更新（桌面 1440px 与移动端 390px）。

### 5.2 macOS 端规范（macOS 26 Liquid Glass 双层纪律）
- **功能层（允许玻璃）**：顶部工具栏分段控制器（`.glassEffect(.regular, in: .capsule)`）、工具栏按钮胶囊、侧栏与悬浮反馈胶囊。
- **内容层（严禁玻璃）**：列表卡片、Markdown 文档、代码与 Diff 预览、表单输入区与日志流严禁使用玻璃材质，确保高对比度可读性。
- **无障碍与快捷键**：自动响应系统 Reduce Transparency / Increase Contrast / Reduce Motion；全局支持 `Cmd+,`（打开设置）、`ESC`（退出设置或关闭弹层）、`Cmd+R`（重新扫描）、`Cmd+K`（命令面板）、`Cmd+F`（展开搜索）。
- **双壳同步差异说明**：Web 端支持完整 390px 移动辅助布局与桌面浏览器访问；macOS 端额外提供原生 Finder `NSOpenPanel` 目录导入与 `SidecarSupervisor` 引擎状态灯，二者共用同一 Go Core HTTP 契约。

- **第 2 阶段出口门禁**：
  - [x] PRD 全部 26 条 REQ（含所有 P0）均映射到具体页面/弹窗与核心流程
  - [x] 核心写入、Rules 同步与 Sidecar 握手流程均用 Mermaid 覆盖正常与异常回退分支
  - [x] 全状态（含 Skill King 专属写入风险预览态与冲突/过期阻止态）及边界值已落盘
  - [x] 双端设计规范与主原型链接明确，待随基线评审写入 `docs/reviews.md` 供小李总签核
