# 前端组件基础设施迁移方案

> 状态：已完成  
> 完成日期：2026-07-14
> 通用规范：[`frontend-component-development-standard.md`](../standards/frontend-component-development-standard.md)

## 1. 背景

项目技术方向已明确为 `Vite + Vue 3 + TypeScript + shadcn-vue + TailwindCSS`。迁移前实现只接入了 Vite、Vue 3 和 TypeScript，基础交互仍由业务代码和全局 CSS 手写。

迁移前主要偏差：

- 没有 TailwindCSS 构建链。
- 没有 shadcn-vue 配置和 `components/ui/`。
- 没有 Dialog、Button、Input、Select、Checkbox、Skeleton 等基础组件层。
- Skill、Import 和 Marketplace Dialog 分别手写 Teleport、遮罩、焦点和布局。
- Skill Loading 骨架内联在 `SkillDetailDialog.vue`。
- 页面和业务组件直接使用原生交互标签与 `.btn/.modal-*` 等全局 class。
- 没有 Vitest、Vue Testing Library、ESLint 和项目级 Playwright 验收命令。

## 2. 迁移目标

```text
Page
└── Feature Components
    └── App Components
        └── shadcn-vue UI Components
            └── TailwindCSS + semantic tokens + Reka UI
```

迁移后：

1. 页面只负责路由和业务编排。
2. 业务组件只组合 App 组件和 UI 基础组件。
3. 所有 Dialog 共用统一焦点、遮罩、Esc、固定头尾和内容滚动能力。
4. 业务 Skeleton 独立为可测试组件，并使用基础 Skeleton 组装。
5. 新老实现不并存，迁移完成后删除旧基础 UI CSS 和手写焦点管理。

## 3. 非目标

本次不做：

- 不改变信息架构。
- 不重新设计视觉风格。
- 不改变当前 Light/Dark 颜色定义。
- 不改变业务文案、Mock 数据和路由。
- 不接入后端 API。
- 不在迁移过程新增非必要业务功能。

## 4. 视觉保持策略

迁移是实现替换，不是视觉改版。

执行规则：

- 以迁移前页面和 Dialog 截图为视觉基线。
- 保留当前颜色、字号、间距、边框、阴影、宽高和响应式结果。
- 只允许因无障碍和交互正确性产生的必要差异，例如焦点锁定和 Select 键盘导航。
- 任何超出基线阈值的截图差异必须人工审查。
- 不以“shadcn 默认样式”覆盖项目现有视觉。

## 5. 目标目录

```text
frontend/
├── components.json
├── eslint.config.js
├── vitest.config.ts
├── playwright.config.ts
└── src/
    ├── components/
    │   ├── ui/
    │   │   ├── button/
    │   │   ├── input/
    │   │   ├── select/
    │   │   ├── checkbox/
    │   │   ├── dialog/
    │   │   ├── alert-dialog/
    │   │   ├── skeleton/
    │   │   └── badge/
    │   └── app/
    │       ├── AppDialog.vue
    │       ├── AppDialogContent.vue
    │       └── AppFormField.vue
    ├── features/
    │   └── assets/components/
    │       ├── SkillDetailDialog.vue
    │       ├── SkillDetailSkeleton.vue
    │       └── SkillRemoveDialog.vue
    ├── styles/
    │   ├── index.css
    │   ├── tokens.css
    │   └── themes.css
    └── test/
        ├── setup.ts
        └── render.ts
```

## 6. 迁移工作包

### 6.1 构建与测试基线

- 接入 TailwindCSS Vite 插件。
- 初始化 shadcn-vue 配置。
- 增加 Vitest、Vue Testing Library、ESLint 和 Playwright 脚本。
- 建立渲染 helper 和测试 setup。

### 6.2 设计 Token

- 将当前颜色变量映射为 shadcn 语义 token。
- 保留现有变量作为过渡别名，完成迁移后只保留必要兼容项。
- 将 Light/Dark 规则分离到 `themes.css`。

### 6.3 UI 基础组件

首批按当前真实使用范围实现：

- Button
- Input
- Select
- Checkbox
- Dialog
- AlertDialog
- Skeleton
- Badge

其他组件在出现真实业务需求时再加入，不为满足目录完整性而预先生成。

### 6.4 App 组合组件

- AppDialog：统一宽高、遮罩、焦点和开关状态。
- AppDialogContent：唯一默认主滚动容器。
- AppFormField：统一 Label、Description、Error 关联。

AppDialog 采用三行 Grid：

```text
auto
minmax(0, 1fr)
auto
```

因此 Header 和 Footer 固定，只有 Content 滚动。

### 6.5 业务迁移

迁移顺序：

1. SkillDetailDialog 和 SkillDetailSkeleton。
2. SkillRemoveDialog。
3. ImportSkillDialog。
4. MarketplaceSkillDialog 与 Install Dialog。
5. Assets 和 Marketplace 搜索、筛选与分段控件。
6. Overview、TopBar、Sidebar 和剩余按钮。

### 6.6 旧实现清理

删除：

- `useModalFocus.ts`
- `.modal-layer`
- `.modal-shell`
- `.modal-head`
- `.modal-body`
- `.modal-actions`
- `.btn`
- `.icon-btn`
- `.seg-button`
- `.skeleton-line`
- `.skeleton-pill`
- `.skeleton-block`

迁移期间临时保留的业务布局 CSS 不得继续承担基础组件角色；utility-first 迁移完成时必须删除，或进入 CSS 例外登记。

### 6.7 Tailwind utility-first 视觉迁移

组件基础设施完成后，继续将普通视觉实现从“语义 class + 手写 CSS”迁移到 Vue 模板的 Tailwind utility。

执行顺序：

1. 先生成核心页面、Dialog、Light/Dark 和移动抽屉的视觉基线。
2. 按 Shell → 通用页面 → Assets → Marketplace → Dialog 的顺序迁移。
3. 将布局、尺寸、间距、字体、颜色、边框、阴影、响应式和状态改为 utility class。
4. 每完成一个区域，立即删除对应的旧 CSS selector，不保留双轨实现。
5. 将 Unicode 交互图标和 CSS 手绘箭头替换为 `lucide-vue-next`。
6. 将 Reset 放在 `@layer base` 内，避免 layer 外规则覆盖 `mt-*`、`shadow-*` 等 utility。
7. 视觉快照发生差异时修正 utility 映射，不通过更新 baseline 隐藏未批准差异。

### 6.8 CSS 例外登记

迁移后只允许下列 CSS：

- `styles/index.css`：Tailwind 入口、全局归一化、`body` 渲染、全局伪元素和 `prefers-reduced-motion`。
- `styles/tokens.css`：设计 token。
- `styles/themes.css`：Light/Dark 语义 token 取值。
- `SkillDocumentPanel.vue`：3 条 `::-webkit-scrollbar*` 规则，Tailwind utility 无法完整表达。

除上述登记项外，不得新增 scoped CSS 或全局业务样式 selector。新例外必须先修改本登记。

## 7. 测试门槛

必须通过：

```bash
npm run typecheck
npm run lint
npm run test:unit
npm run test:e2e
npm run build
```

核心测试：

- Button variant、size、disabled 和 loading。
- Input、Select 和 Checkbox 的 `v-model`。
- AppDialog 的 open/close、Esc、Overlay、焦点和头尾固定。
- SkillDetailSkeleton 独立渲染。
- Skill Detail 的 Loading、Detail、Reading 和 Remove 流程。
- Marketplace Detail 和 Install 流程。
- Light/Dark 和 1440 x 900、1024 x 768、390 x 844 视觉回归。

## 8. 完成定义

以下条件全部满足，迁移才算完成：

- 当前项目的基础交互均使用 `components/ui/`。
- 所有 Dialog 均使用 AppDialog 或 AlertDialog。
- 所有业务 Skeleton 均是独立组件。
- 业务代码不再手写原生 Button、Input、Select、Checkbox 和 Dialog。
- 旧基础 UI class 和手写 Dialog 焦点逻辑已删除。
- 普通视觉样式已迁移为 Tailwind utility，不再由语义 class 隐式获取。
- 通用 Unicode 图标和 CSS 手绘图标已替换为 Lucide。
- 剩余 CSS 均已进入例外登记。
- 视觉回归未发现未批准差异。
- 自动化命令全部通过，浏览器 Console 无错误。

## 9. 已落实的技术决定

- TailwindCSS 4 通过 `@tailwindcss/vite` 接入。
- 未启用 Tailwind Preflight，避免迁移时全局 Reset 改变 v10 视觉。
- CSS Layer 顺序固定为 `theme, base, components, utilities`。
- shadcn-vue 组件源码位于 `components/ui/`，项目直接维护。
- Reka UI 只作为 shadcn-vue primitive 实现细节，业务层禁止直接导入。
- `AppDialog` 内部统一创建唯一滚动 Content；业务层只传 Header、默认内容和 Footer Slot。
- `AppDialog` 统一提供 `sm / md / lg / xl / fullscreen` 五种尺寸。
- Skill、Import、Marketplace Dialog 已迁移到共享 Dialog 层。
- Skill Remove 使用独立 AlertDialog。
- Skill Detail Skeleton 已独立，并只组合基础 Skeleton。
- ESLint 禁止 `features/`、`shell/` 使用原生基础交互控件或直接导入 Reka UI。
- Playwright 覆盖桌面、平板、移动端，Light/Dark、Dialog 滚动边界、Console、横向溢出和 Axe serious/critical 问题。
- 普通布局、尺寸、间距、颜色、响应式和状态样式已迁移到 Vue 模板 Tailwind utility。
- Unicode 交互图标和 CSS 手绘箭头已迁移到 `lucide-vue-next`。

## 10. 迁移结果

已完成：

- Page → Feature → App Components → UI Components 分层。
- Button、Input、Select、Checkbox、Badge、Skeleton、Dialog、AlertDialog 基础组件。
- `AppDialog`、`AppDialogContent`、`AppFormField` 项目级组件。
- 固定 Header、固定 Footer、Content 唯一主滚动区。
- 删除旧 `.btn`、`.icon-btn`、`.seg-button`、`.modal-*` 与手写焦点管理。
- 保留 v10 信息结构、尺寸、间距、Light/Dark 和响应式结果。
- `styles/index.css` 从 508 行降到 75 行，只保留 Tailwind 入口和全局基础规则。
- SFC scoped CSS 从 18 个降到 1 个，只剩 `SkillDocumentPanel` 的 3 条 WebKit scrollbar 规则。
- 9 张基准快照覆盖 Assets、Marketplace、Overview、Settings、Skill Detail、Marketplace Detail、Light/Dark 和移动抽屉。

验收命令：

```bash
npm run test:unit
npm run test:e2e
npm run typecheck
npm run lint
npm run build
```

2026-07-14 最终结果：

- Unit Test：7 个测试文件，16 个测试通过。
- E2E：5 个场景通过，包含 9 张视觉快照、Axe serious/critical 扫描、Console 和横向溢出检查。
- Typecheck：通过。
- ESLint：通过，0 warning。
- Production Build：通过。
- 业务层旧控件、旧 Dialog class、`useModalFocus`、直接 `reka-ui` 导入和禁用字符图标扫描：0 命中。
