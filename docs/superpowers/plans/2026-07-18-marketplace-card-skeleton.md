# Marketplace Card Skeleton Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** 商城每张 Skill 卡片等待 Logo 时显示整卡 shimmer 骨架，Logo 成功或失败后再展示完整卡片。

**Architecture:** `MarketplaceSkillLogo` 把图片成功和失败统一上报为 `settled`。`MarketplaceSkillList` 使用 `item.id + repository` 作为加载身份，逐卡记录完成态；真实内容保持挂载以触发图片加载，但在完成前不可见，并由复用共享 `Skeleton` 的绝对定位骨架覆盖。

**Tech Stack:** Vue 3、TypeScript、Tailwind CSS、Vitest、Testing Library Vue。

---

### Task 1: 用测试定义 Logo 完成协议

**Files:**
- Modify: `frontend/src/features/marketplace/components/__tests__/MarketplaceSkillList.spec.ts`
- Modify: `frontend/src/features/marketplace/components/MarketplaceSkillLogo.vue`

- [x] **Step 1: 写失败测试**

在列表测试中断言初始卡片具有 `data-loading="true"` 且显示共享骨架；触发 Logo `load` 后，断言 `data-loading="false"`，骨架消失，真实内容可见。

```ts
const rendered = renderList("card");
const card = rendered.container.querySelector<HTMLElement>("[data-marketplace-skill-card]")!;
expect(card).toHaveAttribute("data-loading", "true");
expect(card.querySelector('[data-slot="skeleton"]')).toBeInTheDocument();

await fireEvent.load(screen.getByRole("img", { name: "vue-best-practices logo" }));

expect(card).toHaveAttribute("data-loading", "false");
expect(card.querySelector('[data-slot="skeleton"]')).not.toBeInTheDocument();
```

- [x] **Step 2: 验证测试因缺少加载协议而失败**

Run: `cd frontend && npm run test:unit -- src/features/marketplace/components/__tests__/MarketplaceSkillList.spec.ts`

Expected: FAIL，卡片没有 `data-loading` 或骨架。

- [x] **Step 3: 给 Logo 增加最小事件协议**

```ts
const emit = defineEmits<{ settled: [] }>();

function handleError() {
  failed.value = true;
  emit("settled");
}
```

图片绑定 `@load="emit('settled')"` 和 `@error="handleError"`。`repository` 变化仍重置 `failed`。

### Task 2: 实现整卡骨架和逐卡完成态

**Files:**
- Modify: `frontend/src/features/marketplace/components/MarketplaceSkillList.vue`
- Test: `frontend/src/features/marketplace/components/__tests__/MarketplaceSkillList.spec.ts`

- [x] **Step 1: 写独立完成与失败回退测试**

渲染两个条目。只触发第一张 Logo 的 `load`，断言第一张卡完成、第二张仍加载；触发第二张 `error`，断言第二张结束加载并出现 `SK` fallback。

- [x] **Step 2: 验证测试正确失败**

Run: `cd frontend && npm run test:unit -- src/features/marketplace/components/__tests__/MarketplaceSkillList.spec.ts`

Expected: FAIL，卡片尚未独立记录完成态。

- [x] **Step 3: 写最小加载状态实现**

```ts
import { shallowRef } from "vue";
import { Skeleton } from "@/components/ui/skeleton";

const settledLogos = shallowRef<ReadonlySet<string>>(new Set());
const logoKey = (item: MarketplaceSkillSummaryDto) => `${item.id}:${item.repository}`;
const isLogoSettled = (item: MarketplaceSkillSummaryDto) => settledLogos.value.has(logoKey(item));

function markLogoSettled(item: MarketplaceSkillSummaryDto) {
  settledLogos.value = new Set(settledLogos.value).add(logoKey(item));
}
```

每张 `article` 增加 `data-marketplace-skill-card`、`:data-loading="!isLogoSettled(item)"` 和 `relative overflow-hidden`。真实内容包裹层在加载时使用 `invisible`，完成时使用 `animate-in fade-in duration-150 motion-reduce:animate-none`。`MarketplaceSkillLogo` 的 `settled` 调用 `markLogoSettled(item)`。

加载覆盖层使用共享 `Skeleton`，分别匹配 Logo、标题、仓库、描述、安装数和按钮位置；卡片与列表两种布局保持原有 `min-height` 和断点。

- [x] **Step 4: 验证定向测试通过**

Run: `cd frontend && npm run test:unit -- src/features/marketplace/components/__tests__/MarketplaceSkillList.spec.ts`

Expected: PASS。

### Task 3: 回归和视觉验证

**Files:**
- Verify: `frontend/src/features/marketplace/components/MarketplaceSkillLogo.vue`
- Verify: `frontend/src/features/marketplace/components/MarketplaceSkillList.vue`
- Verify: `frontend/src/features/marketplace/components/__tests__/MarketplaceSkillList.spec.ts`

- [x] **Step 1: 运行完整前端验证**

Run: `cd frontend && npm run test:unit`

Run: `cd frontend && npm run build`

Run: `cd frontend && npm run lint`

Run: `git diff --check`

Expected: 全部退出码 `0`，无失败和警告。

- [x] **Step 2: 浏览器验证**

在桌面和 390px 移动端检查商城列表/卡片布局。通过网络节流或阻断 GitHub 头像请求验证加载、成功、失败三态；检查深浅主题、无布局跳动、无控制台错误；确认 reduced motion 下无 shimmer 和淡入动画。

- [x] **Step 3: 检查变更范围**

Run: `git status --short && git diff -- frontend/src/features/marketplace docs/superpowers/specs/2026-07-18-marketplace-card-skeleton-design.md docs/superpowers/plans/2026-07-18-marketplace-card-skeleton.md`

Expected: 仅包含本需求文件和工作区原有未提交改动；不 commit、不 push。
