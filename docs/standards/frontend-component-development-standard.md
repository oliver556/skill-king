# 前端组合式组件开发规范

> 版本：v1.0 ｜ 状态：有效（Web 端工程规范，供 `docs/02-design.md §5` 引用） ｜ 最后核验：2026-12-17

## 1. 目的

本规范用于约束基于以下技术栈的前端项目：

- Vite
- Vue 3
- TypeScript
- shadcn-vue
- TailwindCSS

目标是建立一套可组合、可复用、可测试、可持续迭代的组件开发方式，避免在页面和业务组件中重复实现按钮、输入框、弹窗、骨架屏等基础 UI 能力。

本文档只定义通用开发规则。单个项目的技术决策、迁移结果和例外文件必须记录在该项目的架构文档中。

## 2. 规范级别

本文档使用以下关键词：

- **必须**：不得违反，除非有明确记录的技术例外。
- **应该**：默认遵守；偏离时必须说明原因。
- **可以**：根据业务和复杂度选择。

## 3. 核心原则

1. 页面只组织业务，不重新实现基础 UI。
2. 业务组件只组合基础组件和项目级组件。
3. 基础组件不包含业务语义。
4. 业务 Loading 必须与真实内容的结构、尺寸和响应式规则对齐。
5. 可交互元素必须有统一的行为、焦点、键盘和无障碍规则。
6. 深色和浅色主题必须共用语义化 token，不能分别硬编码页面颜色。
7. 组件边界必须清晰：Props 向下，Events 向上，业务状态有唯一来源。
8. 没有通过自动化验证的组件迁移，不算完成。
9. TailwindCSS 必须 utility-first，不得退化为“语义 class + 手写 CSS”。

## 4. 分层模型

```text
页面层 Page
└── 业务组件层 Feature Components
    └── 项目级组合层 App Components
        └── 基础组件层 UI Components
            └── shadcn-vue + TailwindCSS + Reka UI primitives
```

### 4.1 页面层

页面层负责：

- 路由参数和 Query 参数。
- 页面级数据请求与状态组织。
- 业务区域的排布。
- 空状态、错误状态和页面级权限切换。

页面层不得：

- 直接实现 Dialog、Select、Dropdown 等基础交互。
- 写大量基础控件 CSS。
- 将完整业务功能堆入路由页文件。

### 4.2 业务组件层

业务组件包含明确的业务语义，例如：

- `SkillDetailDialog`
- `SkillDetailSkeleton`
- `MarketplaceSkillCard`
- `ImportSkillForm`

业务组件负责：

- 展示业务数据。
- 组合基础组件。
- 管理局部业务状态。
- 将用户操作通过类型化 Events 交给上层。

业务组件不得：

- 重复造 Button、Input、Dialog、Skeleton 等基础能力。
- 直接依赖 Reka UI primitive。
- 通过全局 class 名称隐式获取组件样式。

### 4.3 项目级组合层

项目级组件用基础组件组成全项目通用的交互模式，例如：

- `AppDialog`
- `AppDialogHeader`
- `AppDialogContent`
- `AppDialogFooter`
- `AppFormField`
- `AppEmptyState`
- `AppPageHeader`

项目级组件可以包含项目的布局和设计规则，但不得包含 Skill、Order、User 等具体业务语义。

### 4.4 基础组件层

基础组件是最小可复用 UI 单元，例如：

- `Button`
- `Input`
- `Textarea`
- `Select`
- `Checkbox`
- `Switch`
- `Dialog`
- `AlertDialog`
- `Sheet`
- `Skeleton`
- `Badge`
- `Tabs`
- `Tooltip`
- `DropdownMenu`
- `Separator`

基础组件必须：

- 基于 shadcn-vue 源码管理，允许项目内定制。
- 使用 TailwindCSS 和语义化 token 处理视觉。
- 保留底层 primitive 的无障碍和键盘能力。
- 提供可预期的 variant、size、disabled 和 loading 接口。
- 支持 class 合并，但不允许消费者破坏核心交互约束。

## 5. 目录规范

```text
src/
├── components/
│   ├── ui/                       # shadcn-vue 基础组件
│   │   ├── button/
│   │   ├── input/
│   │   ├── dialog/
│   │   └── skeleton/
│   ├── app/                      # 项目级组合组件
│   ├── data/                     # 通用数据展示
│   ├── dialogs/                  # 通用业务无关弹窗
│   └── markdown/                 # Markdown 渲染能力
├── features/
│   └── <feature>/
│       ├── api.ts
│       ├── components/           # 业务组件和业务骨架
│       ├── composables/
│       ├── pages/
│       └── types.ts
├── styles/
│   ├── index.css                 # Tailwind 入口
│   ├── tokens.css                # 语义化 token
│   └── themes.css                # Light/Dark 主题
└── test/
    ├── render.ts
    ├── server.ts
    └── fixtures/
```

## 6. shadcn-vue 与 Reka UI

shadcn-vue 不是一个黑盒组件库。它将组件源码生成到项目中，项目对这些源码负责。

Reka UI 是 shadcn-vue 复杂交互组件常用的无样式 primitive 底层，负责：

- Dialog 的 Portal、焦点锁定和 Esc 行为。
- Select 和 Dropdown Menu 的键盘导航。
- Alert Dialog 的语义和焦点约束。
- ARIA 属性和交互状态。

业务代码不得直接依赖 Reka UI。Reka UI 只能被 `components/ui/` 中的基础组件封装。

## 7. TailwindCSS 与设计 Token

### 7.1 必须使用语义化 Token

正确：

```vue
<div class="border-border bg-background text-foreground" />
```

错误：

```vue
<div class="border-[#2b3340] bg-[#111722] text-[#eef2f7]" />
```

基础 token 至少应包含：

```text
background / foreground
card / card-foreground
popover / popover-foreground
primary / primary-foreground
secondary / secondary-foreground
muted / muted-foreground
accent / accent-foreground
destructive / destructive-foreground
border / input / ring
success / warning / info
```

### 7.2 主题

- Light 和 Dark 必须共用同一套 token 名称。
- 业务组件不得判断当前主题后切换 class。
- 颜色对比度必须满足 WCAG AA 的主要文字和交互要求。
- Focus ring 必须在两种主题下清晰可见。

### 7.3 样式边界

- 基础组件、项目级组件和业务组件必须以 Tailwind utility class 作为普通视觉实现。
- 布局、尺寸、间距、字体、颜色、边框、阴影、响应式和普通状态不得放入语义 class 对应的手写 CSS。
- 复杂动画、第三方内容和无法用 utility 清晰表达的样式，可以使用局部 CSS。
- 不得使用 `.btn`、`.input`、`.modal-shell` 等全局 class 建立第二套组件系统。
- 不得在多个业务文件中复制同一组 Tailwind class。出现稳定重复时应提取组件或 variant。

### 7.4 Utility-first 强制规则

- 不得用 `@apply` 或语义 class 重建一套业务样式表，伪装成 utility-first。
- `styles/index.css` 只允许 Tailwind 入口、全局归一化、`body` 渲染、全局伪元素、降低动效等真正跨组件规则。
- Reset 规则必须放在 `@layer base` 中，不得以 layer 外规则覆盖 `mt-*`、`shadow-*` 等 utility。
- SFC `<style scoped>` 只允许 scrollbar、复杂 pseudo-element、keyframes、第三方内容适配等 utility 不能清晰承担的规则。
- 每个 scoped CSS 例外必须在项目架构文档中记录原因、范围和移除条件。
- Lucide 已提供的界面图标必须使用 `lucide-vue-next`；不得用 Unicode 字符或 CSS 手绘通用箭头、关闭、搜索、布局等图标。产品专属图形应作为明确的品牌资产管理。

### 7.5 Tailwind 初始化与 Layer

- 项目初始化时必须明确是否启用 Tailwind Preflight，并在架构文档记录。
- 存量项目不得在缺少视觉基线时中途切换 Preflight 策略。
- 自定义 Reset 必须放在 `@layer base`，组件和 utility 必须保持可覆盖 Reset。
- CSS Layer 顺序必须固定且文档化，不得依赖偶然的文件导入顺序解决优先级。
- 使用精确尺寸和旧视觉映射时可以使用 arbitrary value，但颜色和主题值仍必须来自语义 token。
- 基础组件必须通过 `cn`、`tailwind-merge` 或等价机制合并默认 class 与消费者 class，避免冲突 utility 同时生效。

## 8. 基础组件规范

### 8.1 Button

Button 应统一支持：

```text
variant: default / secondary / outline / ghost / destructive / link
size: default / sm / lg / icon
loading: boolean
disabled: boolean
```

要求：

- 业务代码不得直接写原生 `<button>`。
- 图标按钮必须有可读的 `aria-label`或 Tooltip。
- Loading 时必须保持尺寸稳定，阻止重复提交。
- 主命令、普通命令和危险命令的视觉层级必须统一。

### 8.2 Input、Textarea、Select、Checkbox 和 Switch

要求：

- 必须支持类型化 `v-model`。
- 必须支持 disabled、invalid 和无障碍属性。
- 表单错误必须与控件通过 `aria-describedby` 关联。
- 表单标签、帮助文本和错误文本应由 `AppFormField` 统一组织。
- 不得在业务页面直接使用原生 `<select>` 代替项目 Select 组件。

### 8.3 Badge、Tabs 和 Tooltip

- Badge 的 variant 必须表达语义，不得以颜色名称命名。
- Tabs 和分段切换不得混用。Tabs 表示视图切换，Segmented Control 表示模式或值切换。
- 陌生图标必须提供 Tooltip。
- 图标优先使用 `lucide-vue-next`，不得用文字符号充当产品图标。

## 9. Dialog 规范

### 9.1 基础 Dialog

`components/ui/dialog/` 负责：

- Portal 与 Overlay。
- 焦点锁定和焦点返还。
- Esc 关闭。
- Dialog Title 和 Description 的 ARIA 关联。
- 打开、关闭和阻止关闭合约。

业务代码不得手写 `Teleport + role="dialog"`。

### 9.2 项目级 AppDialog

AppDialog 必须实现统一结构：

```text
AppDialog
├── AppDialogHeader       固定
├── AppDialogContent      唯一主滚动容器
└── AppDialogFooter       固定
```

推荐调用形式：

```vue
<AppDialog v-model:open="open" size="xl">
  <template #header>
    <SkillDetailHeader :skill="skill" />
  </template>

  <SkillDetailContent :skill="skill" />

  <template #footer>
    <SkillDetailActions :skill="skill" />
  </template>
</AppDialog>
```

`AppDialog` 内部必须自动创建唯一的 `AppDialogContent`。业务组件只通过默认 Slot 传入内容，不得再次嵌套 `AppDialogContent`。

统一尺寸：

```text
sm / md / lg / xl / fullscreen
```

- `sm`：确认、短表单。
- `md`：标准表单和导入流程。
- `lg`：信息较多的详情和安装流程。
- `xl`：Skill 等复杂详情。
- `fullscreen`：长文档沉浸阅读。

必须满足：

- Header 和 Footer 不参与内容滚动。
- Content 是唯一默认主滚动容器。
- 内部可以存在 Markdown、Table 等局部滚动区，但必须有明确高度和边界。
- 弹窗尺寸必须通过 `size` 或布局 variant 控制，不得由业务组件复制宽高 CSS。
- 移动端必须考虑 `100dvh`、safe area 和至少 44px 的操作区域。
- 破坏性确认必须使用 AlertDialog，不得在普通 Dialog 内临时改写完整结构。

## 10. Loading 和 Skeleton 规范

### 10.1 基础 Skeleton

`Skeleton` 是无业务语义的视觉占位组件，只负责：

- 占位尺寸。
- 形状。
- Loading 动画。
- `prefers-reduced-motion` 降级。

它不得知道 Skill、User、Order 等业务概念。

```vue
<Skeleton class="h-6 w-52" />
<Skeleton class="h-9 w-24 rounded-md" />
```

### 10.2 业务 Skeleton

业务骨架必须作为独立业务组件：

```text
SkillDetailSkeleton
MarketplaceListSkeleton
SettingsFormSkeleton
```

业务骨架必须：

- 调用基础 `Skeleton` 积木。
- 映射实际业务内容的区域、列宽、行高和操作位置。
- 使用与真实内容相同的响应式断点。
- 在 Loading 切换为内容时尽量保持容器尺寸稳定。
- 在语义上标记 Loading 状态，不让装饰骨架被辅助技术逐个读取。

业务骨架不得内联在大型 Dialog 或 Page 文件中。

## 11. 表单规范

### 11.1 结构

```text
Form
└── AppFormField
    ├── FormLabel
    ├── Input / Select / Checkbox / Switch
    ├── FormDescription
    └── FormMessage
```

### 11.2 状态

每个可提交表单至少必须设计：

- Default
- Focus
- Filled
- Invalid
- Disabled
- Submitting
- Submit success
- Submit error

### 11.3 行为

- 提交期间必须防止重复提交。
- 错误信息必须告知用户原因和可执行的修复方式。
- 可回复的用户输入不应因请求失败丢失。
- 危险操作必须有独立的确认阶段。
- 表单逻辑和 API mutation 应位于业务层，基础组件不得调用业务 API。

## 12. Vue 组件约束

- 默认使用 Vue 3 Composition API、`<script setup lang="ts">`。
- Props 和 Emits 必须显式定义类型。
- 源状态应保持最小，可推导值使用 `computed`。
- Watch 只用于副作用，不作为普通数据派生方式。
- 一个文件同时承担状态编排和多个大型视觉区域时，必须拆分。
- 一个组件出现 3 个以上独立 UI 区域时，应重新评估边界。
- 可复用的有状态逻辑和 DOM 副作用应提取为 composable。
- 不得为单次使用的简单逻辑过度抽象。

## 13. 响应式和稳定布局

- 不得根据视口宽度缩放全局字号。
- 固定格式组件必须有稳定尺寸约束，例如 `minmax`、`aspect-ratio`、固定行高或容器级约束。
- 长文本、路径、代码和按钮文案必须在所有支持的视口下可用。
- 移动端应重排信息和操作顺序，不得只做整体缩小。
- 不得出现无意义的水平滚动、文字重叠或控件错位。

## 14. 无障碍和键盘规范

- 所有交互必须可用键盘完成。
- 焦点样式必须清晰可见。
- 图标按钮必须有可读名称。
- Dialog 打开后焦点必须进入 Dialog，关闭后必须返回触发器。
- 禁用状态不得只依赖颜色表达。
- 动态状态必须在必要时使用 `aria-live`、`aria-busy` 或适当的 role。
- 应使用自动化无障碍检查，但不得用自动检查代替键盘实测。

## 15. 基础层边界管理

应通过 ESLint 和代码搜索建立约束：

- `features/` 和 `pages/` 禁止直接导入 Reka UI。
- 业务代码禁止直接实现 `<button>`、`<input>`、`<select>`、`<textarea>`。
- 业务代码禁止手写 `Teleport + role="dialog"`。
- 禁止新增全局 `.btn`、`.input`、`.modal-*`、`.skeleton-*` 类组件样式。
- 跨 feature 导入必须通过明确的公开边界，不得引用另一 feature 的内部组件。

允许的例外：

- `components/ui/` 内部可以使用原生交互标签。
- `<form>`、`<label>`、`<fieldset>` 等语义容器可以在业务表单中使用。
- 隐藏的 file input 必须被明确的上层组件封装。
- `article`、`section`、`table` 等非交互语义标签不受限制。

每个例外必须有代码注释或文档记录，不得以方便为理由绕过基础组件。

## 16. 测试规范

### 16.1 必须提供的命令

```bash
npm run typecheck
npm run lint
npm run test:unit
npm run test:e2e
npm run build
```

CI 中任意一项失败，均不得合并。

### 16.2 基础组件测试

基础组件至少应覆盖：

- 默认渲染。
- variant 和 size。
- disabled、loading、invalid。
- Props、Events 和 `v-model`。
- 键盘交互。
- ARIA 名称和关联。

### 16.3 业务组件测试

业务组件至少应覆盖：

- Loading、Empty、Error、Success 和 Disabled 状态。
- 业务分支和用户操作事件。
- 长文本、空值和边界数据。
- 业务 Skeleton 的独立渲染。

### 16.4 Dialog E2E

Playwright 必须验证：

- 触发器打开 Dialog。
- Close、Overlay 和 Esc 的关闭行为。
- 焦点进入、循环和返回。
- Header 和 Footer 在内容滚动时保持位置。
- 长内容滚动边界正确。
- 移动端无水平溢出。
- Skeleton 切换为真实内容时容器不发生不可接受的跳变。

### 16.5 视觉回归

必须覆盖至少以下矩阵：

| 视口 | Light | Dark |
|---|---:|---:|
| 1440 x 900 | 必须 | 必须 |
| 1024 x 768 | 必须 | 必须 |
| 390 x 844 | 必须 | 必须 |

视觉验收必须检查：

- 文字不截断、不重叠。
- 交互控件不错位。
- 两种主题层级清晰。
- 固定尺寸元素不因动态内容跳动。
- 无意外水平滚动。
- 弹窗的 Header、Content 和 Footer 结构符合规范。

### 16.6 实现迁移验收

样式、组件底层或图标系统迁移时，必须：

1. 在改代码前生成核心页面和交互状态的 baseline。
2. 先添加源码策略测试，拦截禁用原生控件、直接 primitive 导入、字符图标和未登记 scoped CSS。
3. 按可独立验证的区域迁移，每个区域完成后删除对应旧实现。
4. 视觉差异超过项目阈值时必须人工审查；未获批准时不得更新 baseline。
5. 必须验证 Light/Dark、支持的桌面/平板/移动视口、长内容、滚动、Console、横向溢出和高等级无障碍问题。

## 17. 迁移完成定义

当且仅当以下条件全部满足时，基础设施迁移才算完成：

1. TailwindCSS 已正常接入构建链。
2. shadcn-vue 已初始化，`components.json` 和 `components/ui/` 存在。
3. Light/Dark 已统一使用语义化 token。
4. 当前项目所有基础交互已迁移到基础组件。
5. 所有 Dialog 均通过 AppDialog 组织固定 Header、滚动 Content 和固定 Footer。
6. 所有业务 Skeleton 均已独立，并且调用基础 Skeleton。
7. 业务代码不再直接创建基础交互控件。
8. 旧的 `.btn`、`.input`、`.modal-*`、`.skeleton-*` 系统已删除。
9. Typecheck、Lint、Unit Test、E2E 和 Build 全部通过。
10. 主要页面和 Dialog 已通过三种视口、两种主题的视觉回归。
11. 浏览器 Console 无错误。
12. 自动化无障碍检查无 serious 和 critical 问题。
13. 普通组件视觉样式已迁移为 Tailwind utility，scoped CSS 只剩已记录例外。
14. 通用字符图标和 CSS 手绘图标已替换为 Lucide。
15. 视觉 baseline 不包含未获批准的差异。
16. 所有剩余全局 CSS 和 scoped CSS 均已进入项目例外登记。

## 18. Code Review 检查表

### 分层

- [ ] Page 是否仅负责页面编排？
- [ ] 业务组件是否通过基础组件组合 UI？
- [ ] 基础组件是否没有业务语义？
- [ ] 跨层依赖是否符合边界？

### 组件

- [ ] 是否重复实现了已存在的基础控件？
- [ ] Props、Events 和 `v-model` 是否类型明确？
- [ ] disabled、loading、invalid 和 error 状态是否完整？
- [ ] 动态内容是否导致布局跳动？

### Dialog

- [ ] 是否使用 AppDialog？
- [ ] Header 和 Footer 是否固定？
- [ ] Content 是否是唯一默认主滚动区？
- [ ] Esc、Overlay、焦点锁定和焦点返还是否正确？
- [ ] 危险确认是否使用 AlertDialog？

### Skeleton

- [ ] 业务骨架是否是独立组件？
- [ ] 是否使用基础 Skeleton 组装？
- [ ] 是否与真实内容结构对齐？
- [ ] 切换时是否有明显布局跳动？

### 验证

- [ ] Typecheck、Lint、Unit Test、E2E 和 Build 是否通过？
- [ ] Light/Dark 是否均验证？
- [ ] Desktop、Tablet、Mobile 是否均验证？
- [ ] 是否无 Console error 和高等级无障碍问题？
- [ ] 普通样式是否使用 Tailwind utility，而非新增语义 class 和 scoped CSS？
- [ ] 新增图标是否使用 Lucide，而非字符或 CSS 手绘？

## 19. 例外管理

必须偏离本规范时，应在代码或架构文档中记录：

```text
例外内容：
为什么必须偏离：
影响范围：
预计移除时间：
负责人：
```

项目必须在架构文档中维护唯一例外登记。开发规范只定义允许例外的类型和审批要求，不记录单个项目的文件路径。

未记录的偏离视为技术债，不得以“先做出来”或“页面能用”作为默认理由。
