<script setup lang="ts">
import { useQuery, useQueryClient } from "@tanstack/vue-query";
import { computed, reactive, ref, shallowRef } from "vue";

import AppDialog from "@/components/app/AppDialog.vue";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Textarea } from "@/components/ui/textarea";
import HarnessIcon from "@/features/assets/components/HarnessIcon.vue";
import type { SkillHarness } from "@/features/assets/types";

import {
  adoptRuleBlocks,
  deleteRule,
  getRulesSnapshot,
  previewRuleDiff,
  reorderRules,
  saveRule,
  setTargetRuleOrder,
  syncRules,
  type AdoptDecision,
  type DiscoveredRuleBlock,
  type RuleItem,
  type RuleTargetStatus,
  type TargetDiffPreview,
} from "../api";

const HARNESS_IDS = ["codex", "antigravity", "claude", "cursor", "opencode"] as const;

function toSkillHarness(id: string): SkillHarness {
  if (id === "claude") return "claude_code";
  if (id === "antigravity" || id === "cursor" || id === "opencode" || id === "openclaw") return id;
  return "codex";
}

function targetKindLabel(id: string): string {
  return id === "antigravity" || id === "cursor" ? "桌面应用" : "AI CLI";
}

const queryClient = useQueryClient();
const snapshotQuery = useQuery({ queryKey: ["rules", "snapshot"], queryFn: getRulesSnapshot });

const activeTab = shallowRef<"base" | "harness" | "targets">("base");
const busy = shallowRef(false);
const notice = shallowRef("");
const errorMessage = shallowRef("");

function formatError(err: unknown, fallback: string): string {
  if (err instanceof Error && err.message.trim()) return err.message;
  if (typeof err === "string" && err.trim()) return err;
  return fallback;
}

type RuleViewMode = "preview" | "source" | "split";
const ruleViewModes = reactive<Record<string, RuleViewMode>>({});
const expandedRules = reactive<Record<string, boolean>>({});
const draggingRuleId = shallowRef<string | null>(null);
const dragOverRuleId = shallowRef<string | null>(null);

function handleRuleDragLeave(id: string) {
  if (dragOverRuleId.value === id) {
    dragOverRuleId.value = null;
  }
}

function clearRuleDrag() {
  draggingRuleId.value = null;
  dragOverRuleId.value = null;
}

// --- Per-Target Effective Order Dialog ---
const targetOrderOpen = shallowRef(false);
const targetOrderTarget = shallowRef<RuleTargetStatus | null>(null);
const targetOrderDraft = ref<RuleItem[]>([]);
const targetOrderDragId = shallowRef<string | null>(null);
const targetOrderOverId = shallowRef<string | null>(null);

function openTargetOrderModal(t: RuleTargetStatus) {
  errorMessage.value = "";
  targetOrderTarget.value = t;
  const byId = new Map(rules.value.map((r) => [r.id, r]));
  const ids = t.effectiveOrder ?? [];
  const ordered: RuleItem[] = [];
  for (const id of ids) {
    const r = byId.get(id);
    if (r) ordered.push(r);
  }
  for (const r of rules.value) {
    if (r.targets?.[t.id] && !ordered.some((o) => o.id === r.id)) {
      ordered.push(r);
    }
  }
  targetOrderDraft.value = ordered;
  targetOrderOpen.value = true;
}

function moveTargetOrderItem(idx: number, delta: number) {
  const next = idx + delta;
  if (next < 0 || next >= targetOrderDraft.value.length) return;
  const list = [...targetOrderDraft.value];
  const [moved] = list.splice(idx, 1);
  if (!moved) return;
  list.splice(next, 0, moved);
  targetOrderDraft.value = list;
}

function handleTargetOrderDragLeave(id: string) {
  if (targetOrderOverId.value === id) {
    targetOrderOverId.value = null;
  }
}

function clearTargetOrderDrag() {
  targetOrderDragId.value = null;
  targetOrderOverId.value = null;
}

function dropTargetOrderOn(targetId: string) {
  const srcId = targetOrderDragId.value;
  clearTargetOrderDrag();
  if (!srcId || srcId === targetId) return;
  const list = [...targetOrderDraft.value];
  const fromIdx = list.findIndex((r) => r.id === srcId);
  const toIdx = list.findIndex((r) => r.id === targetId);
  if (fromIdx < 0 || toIdx < 0) return;
  const [moved] = list.splice(fromIdx, 1);
  if (!moved) return;
  list.splice(toIdx, 0, moved);
  targetOrderDraft.value = list;
}

async function saveTargetOrder(resetToDefault = false) {
  if (!targetOrderTarget.value) return;
  busy.value = true;
  errorMessage.value = "";
  try {
    const ids = resetToDefault ? [] : targetOrderDraft.value.map((r) => r.id);
    await setTargetRuleOrder(targetOrderTarget.value.id, ids);
    targetOrderOpen.value = false;
    await reload();
    flash(resetToDefault ? `已恢复 ${targetOrderTarget.value.label} 默认规则顺序` : `已保存 ${targetOrderTarget.value.label} 生效顺序`);
  } catch (err) {
    errorMessage.value = formatError(err, `保存 ${targetOrderTarget.value.label} 生效顺序失败`);
  } finally {
    busy.value = false;
  }
}

async function moveRuleByOffset(index: number, delta: number) {
  const list = filteredRules.value;
  const target = index + delta;
  if (target < 0 || target >= list.length || activeTab.value === "targets") return;
  const ids = list.map((r) => r.id);
  const [moved] = ids.splice(index, 1);
  if (!moved) return;
  ids.splice(target, 0, moved);
  busy.value = true;
  errorMessage.value = "";
  try {
    await reorderRules(activeTab.value, ids);
    await reload();
  } catch (err) {
    errorMessage.value = formatError(err, "调整规则顺序失败");
  } finally {
    busy.value = false;
  }
}

async function dropRuleOn(targetId: string) {
  const srcId = draggingRuleId.value;
  draggingRuleId.value = null;
  dragOverRuleId.value = null;
  if (!srcId || srcId === targetId || activeTab.value === "targets") return;
  const ids = filteredRules.value.map((r) => r.id);
  const fromIdx = ids.indexOf(srcId);
  const toIdx = ids.indexOf(targetId);
  if (fromIdx < 0 || toIdx < 0) return;
  const [moved] = ids.splice(fromIdx, 1);
  if (!moved) return;
  ids.splice(toIdx, 0, moved);
  busy.value = true;
  errorMessage.value = "";
  try {
    await reorderRules(activeTab.value, ids);
    await reload();
  } catch (err) {
    errorMessage.value = formatError(err, "调整规则顺序失败");
  } finally {
    busy.value = false;
  }
}

function getRuleViewMode(id: string): RuleViewMode {
  return ruleViewModes[id] ?? "preview";
}

function setRuleViewMode(id: string, mode: RuleViewMode) {
  ruleViewModes[id] = mode;
}

function isRuleLong(body: string): boolean {
  return body.split("\n").length > 6 || body.length > 260;
}

function ruleLineCount(body: string): number {
  return body.split("\n").length;
}

function escapeHtml(s: string): string {
  return s
    .replace(/&/g, "&amp;")
    .replace(/</g, "&lt;")
    .replace(/>/g, "&gt;")
    .replace(/"/g, "&quot;");
}

function renderInlineMarkdown(raw: string): string {
  let out = escapeHtml(raw);
  out = out.replace(/`([^`]+)`/g, '<code class="rounded bg-[var(--panel-2)] px-1 py-0.5 font-[var(--font-mono)] text-[11px] text-[var(--accent)]">$1</code>');
  out = out.replace(/\*\*([^*]+)\*\*/g, '<strong class="font-semibold text-[var(--ink)]">$1</strong>');
  out = out.replace(/\*([^*]+)\*/g, '<em class="italic">$1</em>');
  return out;
}

function renderMarkdown(md: string, withLineNumbers = false): string {
  const lines = (md || "").split("\n");
  const html: string[] = [];
  let inCode = false;

  const wrapLine = (idx: number, contentHtml: string) => {
    if (!withLineNumbers) return contentHtml;
    return `<div class="flex items-baseline gap-2.5"><span class="w-6 shrink-0 text-right font-[var(--font-mono)] text-[11px] text-[var(--subtle)]/70 select-none">${idx + 1}</span><div class="min-w-0 flex-1">${contentHtml}</div></div>`;
  };

  for (let i = 0; i < lines.length; i++) {
    const rawLine = lines[i] ?? "";
    const t = rawLine.trim();
    if (t.startsWith("```")) {
      inCode = !inCode;
      html.push(wrapLine(i, `<div class="font-[var(--font-mono)] text-[11px] text-[var(--subtle)]">${escapeHtml(t)}</div>`));
      continue;
    }
    if (inCode) {
      html.push(wrapLine(i, `<div class="font-[var(--font-mono)] text-[11px] text-[var(--muted)] whitespace-pre-wrap">${escapeHtml(rawLine) || "&nbsp;"}</div>`));
      continue;
    }
    if (!t) {
      html.push(wrapLine(i, '<div class="h-4"></div>'));
      continue;
    }
    if (/^<!--.*-->$/.test(t)) {
      html.push(wrapLine(i, `<div class="font-[var(--font-mono)] text-[11px] text-[var(--subtle)]">${escapeHtml(t)}</div>`));
    } else if (/^---+$/.test(t)) {
      html.push(wrapLine(i, '<hr class="my-1.5 border-[var(--border)]" />'));
    } else if (t.startsWith("### ")) {
      html.push(wrapLine(i, `<h4 class="text-xs font-bold leading-6 text-[var(--ink)]">${renderInlineMarkdown(t.slice(4))}</h4>`));
    } else if (t.startsWith("## ")) {
      html.push(wrapLine(i, `<h3 class="text-[13px] font-bold leading-6 text-[var(--ink)]">${renderInlineMarkdown(t.slice(3))}</h3>`));
    } else if (t.startsWith("# ")) {
      html.push(wrapLine(i, `<h2 class="text-sm font-bold leading-6 text-[var(--ink)]">${renderInlineMarkdown(t.slice(2))}</h2>`));
    } else if (/^[-*]\s+/.test(t)) {
      const indent = rawLine.search(/\S/) >= 2 ? "pl-4" : "pl-1";
      html.push(wrapLine(i, `<div class="flex gap-1.5 ${indent} text-xs leading-6 text-[var(--muted)]"><span class="text-[var(--subtle)]">•</span><span class="flex-1">${renderInlineMarkdown(t.replace(/^[-*]\s+/, ""))}</span></div>`));
    } else if (/^\d+\.\s+/.test(t)) {
      const m = t.match(/^(\d+\.)\s+(.*)$/);
      html.push(wrapLine(i, `<div class="flex gap-1.5 pl-1 text-xs leading-6 text-[var(--muted)]"><span class="font-semibold text-[var(--subtle)]">${m?.[1] ?? ""}</span><span class="flex-1">${renderInlineMarkdown(m?.[2] ?? t)}</span></div>`));
    } else {
      html.push(wrapLine(i, `<p class="text-xs leading-6 text-[var(--muted)]">${renderInlineMarkdown(t)}</p>`));
    }
  }
  return html.join("");
}

function splitRuleLines(body: string): string[] {
  return (body || "").split("\n");
}

const rules = computed(() => snapshotQuery.data.value?.rules ?? []);
const targets = computed(() => snapshotQuery.data.value?.targets ?? []);
const driftCount = computed(() => targets.value.filter((t) => t.needsSync).length);
const filteredRules = computed(() => rules.value.filter((r) => r.scope === activeTab.value));

function flash(msg: string) {
  notice.value = msg;
  window.setTimeout(() => {
    if (notice.value === msg) notice.value = "";
  }, 3000);
}

async function reload() {
  await queryClient.invalidateQueries({ queryKey: ["rules", "snapshot"] });
}

// --- Rule Editor Dialog ---
const editorOpen = shallowRef(false);
const editorDraft = reactive({
  id: "",
  scope: "base" as "base" | "harness",
  harness: "",
  title: "",
  body: "",
  targets: { codex: true, antigravity: true, claude: true, cursor: true, opencode: true } as Record<string, boolean>,
});

function openEditor(rule?: RuleItem) {
  errorMessage.value = "";
  editorDraft.id = rule?.id ?? "";
  editorDraft.scope = rule?.scope ?? (activeTab.value === "harness" ? "harness" : "base");
  editorDraft.harness = rule?.harness ?? "";
  editorDraft.title = rule?.title ?? "";
  editorDraft.body = rule?.body ?? "";
  editorDraft.targets = {
    codex: rule ? Boolean(rule.targets?.codex) : true,
    antigravity: rule ? Boolean(rule.targets?.antigravity) : true,
    claude: rule ? Boolean(rule.targets?.claude) : true,
    cursor: rule ? Boolean(rule.targets?.cursor) : true,
    opencode: rule ? Boolean(rule.targets?.opencode) : true,
  };
  editorOpen.value = true;
}

async function submitEditor() {
  if (!editorDraft.title.trim()) return;
  busy.value = true;
  errorMessage.value = "";
  try {
    await saveRule({
      id: editorDraft.id || undefined,
      scope: editorDraft.scope,
      harness: editorDraft.harness,
      title: editorDraft.title.trim(),
      body: editorDraft.body.trim(),
      targets: { ...editorDraft.targets },
    });
    editorOpen.value = false;
    await reload();
    flash(`已保存规则「${editorDraft.title.trim()}」`);
  } catch (err) {
    errorMessage.value = formatError(err, `保存规则「${editorDraft.title.trim()}」失败`);
  } finally {
    busy.value = false;
  }
}

async function toggleRuleTarget(rule: RuleItem, hid: string) {
  const next = { ...(rule.targets ?? {}), [hid]: !rule.targets?.[hid] };
  busy.value = true;
  errorMessage.value = "";
  try {
    await saveRule({ ...rule, targets: next });
    await reload();
  } catch (err) {
    errorMessage.value = formatError(err, `更新规则「${rule.title}」在 ${hid} 的状态失败`);
  } finally {
    busy.value = false;
  }
}

const deletingRule = shallowRef<RuleItem | null>(null);

function requestDeleteRule(rule: RuleItem) {
  deletingRule.value = rule;
}

async function confirmDeleteRule() {
  const rule = deletingRule.value;
  if (!rule) return;
  busy.value = true;
  errorMessage.value = "";
  try {
    await deleteRule(rule.id);
    deletingRule.value = null;
    await reload();
    flash(`已删除规则「${rule.title}」`);
  } catch (err) {
    deletingRule.value = null;
    errorMessage.value = formatError(err, `删除规则「${rule.title}」失败`);
  } finally {
    busy.value = false;
  }
}

// --- WebStorm 3-Pane Reverse Adopt Merge Workbench ---
interface MergeLine {
  text: string;
  picked: boolean;
}

interface MergeBlockState {
  id: string;
  title: string;
  status: DiscoveredRuleBlock["status"];
  choice: AdoptDecision["choice"];
  localLines: MergeLine[];
  baseLines: MergeLine[];
  mergedText: string;
}

const adoptOpen = shallowRef(false);
const adoptTarget = shallowRef<RuleTargetStatus | null>(null);
const mergeBlocks = ref<MergeBlockState[]>([]);
const activeBlockId = shallowRef("");

const activeMergeBlock = computed(() => mergeBlocks.value.find((b) => b.id === activeBlockId.value) ?? mergeBlocks.value[0] ?? null);
const selectedAdoptCount = computed(() => mergeBlocks.value.filter((b) => b.choice !== "ignore").length);
const discardCount = computed(() => mergeBlocks.value.filter((b) => b.choice === "discard").length);

function recomputeMerged(b: MergeBlockState) {
  const left = b.localLines.filter((l) => l.picked).map((l) => l.text);
  const right = b.baseLines.filter((l) => l.picked).map((l) => l.text);
  b.mergedText = [...left, ...right].join("\n");
}

function toggleBlockCheck(b: MergeBlockState) {
  if (b.choice === "ignore") {
    b.choice = "base";
    b.localLines.forEach((l) => (l.picked = true));
    b.baseLines.forEach((l) => (l.picked = false));
    recomputeMerged(b);
  } else {
    b.choice = "ignore";
    b.localLines.forEach((l) => (l.picked = false));
    b.baseLines.forEach((l) => (l.picked = false));
    b.mergedText = "";
  }
}

function toggleAllBlocks() {
  const shouldSelect = selectedAdoptCount.value < mergeBlocks.value.length;
  for (const b of mergeBlocks.value) {
    if (shouldSelect) {
      if (b.choice === "ignore") {
        b.choice = "base";
        b.localLines.forEach((l) => (l.picked = true));
        b.baseLines.forEach((l) => (l.picked = false));
        recomputeMerged(b);
      }
    } else {
      b.choice = "ignore";
      b.localLines.forEach((l) => (l.picked = false));
      b.baseLines.forEach((l) => (l.picked = false));
      b.mergedText = "";
    }
  }
}

function openAdoptModal(target: RuleTargetStatus) {
  errorMessage.value = "";
  adoptTarget.value = target;
  mergeBlocks.value = (target.discoveredBlocks ?? []).map((blk) => {
    const localLines = (blk.localText || "").split("\n").filter((l) => l.trim() !== "").map((text) => ({
      text,
      picked: false,
    }));
    const baseLines = (blk.baseText || "").split("\n").filter((l) => l.trim() !== "").map((text) => ({
      text,
      picked: false,
    }));
    return {
      id: blk.id,
      title: blk.title,
      status: blk.status,
      choice: "ignore",
      localLines,
      baseLines,
      mergedText: "",
    };
  });
  const firstConflict = mergeBlocks.value.find((b) => b.status === "conflict") ?? mergeBlocks.value[0];
  activeBlockId.value = firstConflict?.id ?? "";
  adoptOpen.value = true;
}

function toggleLine(side: "left" | "right", idx: number) {
  const b = activeMergeBlock.value;
  if (!b) return;
  const arr = side === "left" ? b.localLines : b.baseLines;
  if (arr[idx]) arr[idx].picked = !arr[idx].picked;
  if (b.choice === "ignore") b.choice = "base";
  recomputeMerged(b);
}

function pickAllLines(mode: "left" | "right" | "both") {
  const b = activeMergeBlock.value;
  if (!b) return;
  if (mode === "left") {
    b.localLines.forEach((l) => (l.picked = true));
    b.baseLines.forEach((l) => (l.picked = false));
    b.choice = "base";
  } else if (mode === "right") {
    b.localLines.forEach((l) => (l.picked = false));
    b.baseLines.forEach((l) => (l.picked = true));
    b.choice = "use_base";
  } else {
    b.localLines.forEach((l) => (l.picked = true));
    b.baseLines.forEach((l) => (l.picked = true));
    b.choice = "base";
  }
  recomputeMerged(b);
}

function setBlockChoice(choice: AdoptDecision["choice"]) {
  const b = activeMergeBlock.value;
  if (!b) return;
  b.choice = choice;
  if (choice === "ignore") {
    b.localLines.forEach((l) => (l.picked = false));
    b.baseLines.forEach((l) => (l.picked = false));
    b.mergedText = "";
  } else if (choice === "discard") {
    b.localLines.forEach((l) => (l.picked = false));
    b.baseLines.forEach((l) => (l.picked = false));
    b.mergedText = b.localLines.map((l) => l.text).join("\n");
  } else if (choice === "use_base") {
    b.localLines.forEach((l) => (l.picked = false));
    b.baseLines.forEach((l) => (l.picked = true));
    recomputeMerged(b);
  } else if (!b.localLines.some((l) => l.picked) && !b.baseLines.some((l) => l.picked)) {
    b.localLines.forEach((l) => (l.picked = true));
    recomputeMerged(b);
  }
}

async function confirmAdopt(skipBackup = false) {
  if (!adoptTarget.value || selectedAdoptCount.value === 0) return;
  busy.value = true;
  errorMessage.value = "";
  try {
    const targetId = adoptTarget.value.id;
    const count = selectedAdoptCount.value;
    const discarded = discardCount.value;
    const decisions: AdoptDecision[] = mergeBlocks.value.map((b) => ({
      blockId: b.id,
      title: b.title,
      choice: b.choice,
      mergedText: b.choice === "discard" ? b.localLines.map((l) => l.text).join("\n") : b.mergedText,
    }));
    await adoptRuleBlocks(targetId, decisions, skipBackup);
    adoptOpen.value = false;
    await reload();
    if (discarded > 0) {
      flash(
        skipBackup
          ? `已处理 ${count} 段规则（已直接从本地删除 ${discarded} 段，未备份）`
          : `已处理 ${count} 段规则（含备份并从本地删除 ${discarded} 段）`,
      );
    } else {
      flash(`已将 ${count} 段规则收编至规则库（本地文件未被改动）`);
    }
  } catch (err) {
    errorMessage.value = formatError(err, "反向收编规则失败");
  } finally {
    busy.value = false;
  }
}

// --- File Diff Preview & Sync Dialog ---
const diffOpen = shallowRef(false);
const diffPreview = shallowRef<TargetDiffPreview | null>(null);

async function openDiffModal(targetId: string) {
  errorMessage.value = "";
  diffPreview.value = null;
  diffOpen.value = true;
  try {
    diffPreview.value = await previewRuleDiff(targetId);
  } catch (err) {
    diffOpen.value = false;
    errorMessage.value = formatError(err, "加载 Diff 预览失败");
  }
}

async function syncTarget(targetIds: string[]) {
  busy.value = true;
  errorMessage.value = "";
  try {
    const res = await syncRules(targetIds);
    diffOpen.value = false;
    await reload();
    flash(`已备份并同步 ${res.syncedTargets.length} 个客户端规则文件`);
  } catch (err) {
    diffOpen.value = false;
    errorMessage.value = formatError(err, "同步规则文件失败");
  } finally {
    busy.value = false;
  }
}
</script>

<template>
  <div class="mx-auto grid gap-5">
    <!-- Header -->
    <div class="grid grid-cols-[minmax(0,1fr)_auto] items-end gap-4 max-[680px]:grid-cols-1">
      <div>
        <div class="font-[var(--font-mono)] text-[11px] font-bold tracking-[.12em] text-[var(--accent)] uppercase">RULES</div>
        <h1 class="mt-1.5 text-2xl font-[760] tracking-[-.03em] text-[var(--ink)]">全局规则</h1>
        <p class="mt-1.5 text-sm text-[var(--muted)]">「通用基线 + 工具专属」分层管理 · 支持三栏反向收编 Diff 到基线，再一键正向覆盖各端托管区块。</p>
      </div>
      <div class="flex flex-wrap items-center gap-2.5">
        <Button @click="openEditor()">+ 新建规则块</Button>
        <Button variant="primary" :disabled="busy" @click="syncTarget([])">同步到全部工具 ({{ driftCount }})</Button>
      </div>
    </div>

    <div v-if="notice" class="rounded-[var(--radius-md)] border border-[var(--accent-line)] bg-[var(--accent-soft)] px-4 py-2.5 text-sm text-[var(--ink)]">
      {{ notice }}
    </div>

    <div
      v-if="errorMessage && !editorOpen && !targetOrderOpen && !adoptOpen"
      role="alert"
      class="flex items-center justify-between gap-3 rounded-[var(--radius-md)] border border-[var(--destructive-line)] bg-[var(--destructive-soft)] px-4 py-2.5 text-sm text-[var(--destructive)]"
    >
      <span>{{ errorMessage }}</span>
      <button type="button" class="shrink-0 cursor-pointer text-xs underline opacity-80 hover:opacity-100" @click="errorMessage = ''">关闭</button>
    </div>

    <!-- 3-Tab Switcher -->
    <div class="flex items-center justify-between gap-3 border-b border-[var(--border)] pb-3">
      <div class="inline-flex items-center rounded-[var(--radius-md)] border border-[var(--border)] bg-[var(--panel)] p-1">
        <Button size="sm" variant="ghost" :class="activeTab === 'base' ? 'bg-[var(--panel-3)] text-[var(--ink)]' : 'text-[var(--muted)]'" @click="activeTab = 'base'">通用基线</Button>
        <Button size="sm" variant="ghost" :class="activeTab === 'harness' ? 'bg-[var(--panel-3)] text-[var(--ink)]' : 'text-[var(--muted)]'" @click="activeTab = 'harness'">工具专属</Button>
        <Button size="sm" variant="ghost" :class="activeTab === 'targets' ? 'bg-[var(--panel-3)] text-[var(--ink)]' : 'text-[var(--muted)]'" @click="activeTab = 'targets'">
          各端生效状态
          <Badge v-if="driftCount > 0" variant="warning" class="ml-1.5">{{ driftCount }}</Badge>
        </Button>
      </div>
      <span class="text-xs text-[var(--muted)]">采用 SKILL_KING_MANAGED 区块安全合并 · 保留区块外手写内容</span>
    </div>

    <!-- Tab 3: Targets Status -->
    <section v-if="activeTab === 'targets'" class="overflow-hidden rounded-[var(--radius-md)] border border-[var(--border)] bg-[var(--panel)]">
      <div class="flex items-center justify-between border-b border-[var(--border)] bg-[var(--panel-2)] px-4 py-3 text-xs font-bold text-[var(--muted)]">
        <span>各客户端规则文件生效状态</span>
        <span>点击「反向收编」打开三栏行级对比，点击「预览 Diff」查看写入变更</span>
      </div>
      <div class="grid gap-1.5 p-2.5">
        <div
          v-for="t in targets"
          :key="t.id"
          class="flex flex-wrap items-center gap-3 rounded-[var(--radius-sm)] px-3.5 py-3 transition-colors hover:bg-[var(--panel-2)]"
        >
          <div class="grid size-9 shrink-0 place-items-center rounded-[var(--radius-sm)] border border-[var(--border)] bg-[var(--panel-2)]">
            <HarnessIcon
              :harness="toSkillHarness(t.id)"
              :state="t.exists ? 'enabled' : 'unavailable'"
              :label="t.label"
              :state-label="t.exists ? '已检测到规则文件' : '未创建规则文件'"
              size="sm"
            />
          </div>
          <div class="min-w-0 flex-1">
            <div class="flex flex-wrap items-center gap-2">
              <strong class="text-sm text-[var(--ink)]">{{ t.label }}</strong>
              <Badge :variant="t.status === 'synced' ? 'success' : t.status === 'missing' ? 'destructive' : t.status === 'unmanaged' ? 'default' : 'warning'">
                {{ t.status === "synced" ? "已同步" : t.status === "missing" ? "缺失文件" : t.status === "unmanaged" ? "仅本地" : "待同步" }}
              </Badge>
              <Badge variant="default">{{ targetKindLabel(t.id) }}</Badge>
            </div>
            <div class="mt-0.5 flex flex-wrap items-center gap-1.5 text-xs text-[var(--muted)]">
              <span class="truncate font-[var(--font-mono)]">{{ t.path }}</span>
              <span v-if="t.note && t.status !== 'synced'" class="text-[var(--subtle)]">· {{ t.note }}</span>
            </div>
          </div>
          <div class="flex items-center gap-2">
            <Button
              v-if="t.activeRuleCount > 1"
              size="sm"
              :variant="t.customOrder ? 'outline' : 'ghost'"
              @click="openTargetOrderModal(t)"
            >
              编排顺序 ({{ t.activeRuleCount }}){{ t.customOrder ? " · 已自定义" : "" }}
            </Button>
            <Button v-if="t.discoveredBlocks.length > 0" size="sm" @click="openAdoptModal(t)">反向收编 ({{ t.discoveredBlocks.length }})</Button>
            <Button size="sm" variant="primary" @click="openDiffModal(t.id)">预览 Diff</Button>
          </div>
        </div>
      </div>
    </section>

    <!-- Tab 1 & 2: Base / Harness Rules List -->
    <section v-else class="grid gap-3">
      <div v-if="filteredRules.length === 0" class="rounded-[var(--radius-md)] border border-[var(--border)] bg-[var(--panel)] p-8 text-center">
        <div class="text-sm font-semibold text-[var(--ink)]">暂无{{ activeTab === "base" ? "通用基线" : "工具专属" }}规则</div>
        <p class="mt-1.5 text-xs text-[var(--muted)]">你可以点击右上角「+ 新建规则块」，或前往「各端生效状态」从 Codex / Antigravity 等本地文件反向收编。</p>
        <div class="mt-4 flex justify-center gap-2">
          <Button @click="activeTab = 'targets'">去各端反向收编</Button>
          <Button variant="primary" @click="openEditor()">+ 新建规则块</Button>
        </div>
      </div>

      <article
        v-for="(rule, ruleIdx) in filteredRules"
        :key="rule.id"
        draggable="true"
        class="rounded-[var(--radius-md)] border bg-[var(--panel)] p-4 transition-colors"
        :class="dragOverRuleId === rule.id ? 'border-[var(--accent-line)] ring-1 ring-[var(--accent-line)]' : 'border-[var(--border)]'"
        @dragstart="draggingRuleId = rule.id"
        @dragover.prevent="dragOverRuleId = rule.id"
        @dragleave="handleRuleDragLeave(rule.id)"
        @drop.prevent="dropRuleOn(rule.id)"
        @dragend="clearRuleDrag"
      >
        <div class="flex items-start justify-between gap-3">
          <div class="min-w-0 flex-1">
            <div class="flex flex-wrap items-center gap-2">
              <span class="cursor-grab text-xs text-[var(--subtle)] select-none" title="拖拽调整顺序">⋮⋮</span>
              <span class="rounded bg-[var(--panel-2)] px-1.5 py-0.5 font-[var(--font-mono)] text-[11px] font-semibold text-[var(--muted)]">#{{ ruleIdx + 1 }}</span>
              <strong class="text-sm text-[var(--ink)]">{{ rule.title }}</strong>
              <Badge :variant="rule.scope === 'base' ? 'success' : 'warning'">{{ rule.scope === "base" ? "通用基线" : `仅 ${rule.harness || "工具专属"}` }}</Badge>
            </div>
          </div>
          <div class="flex flex-wrap items-center gap-1.5">
            <div class="inline-flex items-center rounded-[var(--radius-sm)] border border-[var(--border)] bg-[var(--bg)] p-0.5">
              <Button size="sm" variant="ghost" class="h-6 px-1.5 text-xs" :disabled="ruleIdx === 0 || busy" title="上移" @click="moveRuleByOffset(ruleIdx, -1)">↑</Button>
              <Button size="sm" variant="ghost" class="h-6 px-1.5 text-xs" :disabled="ruleIdx === filteredRules.length - 1 || busy" title="下移" @click="moveRuleByOffset(ruleIdx, 1)">↓</Button>
            </div>
            <div class="inline-flex items-center rounded-[var(--radius-sm)] border border-[var(--border)] bg-[var(--bg)] p-0.5">
              <Button
                size="sm"
                variant="ghost"
                class="h-6 px-2.5 text-[11px]"
                :class="getRuleViewMode(rule.id) === 'preview' ? 'bg-[var(--panel-3)] text-[var(--ink)]' : 'text-[var(--muted)]'"
                @click="setRuleViewMode(rule.id, 'preview')"
              >预览</Button>
              <Button
                size="sm"
                variant="ghost"
                class="h-6 px-2.5 text-[11px]"
                :class="getRuleViewMode(rule.id) === 'source' ? 'bg-[var(--panel-3)] text-[var(--ink)]' : 'text-[var(--muted)]'"
                @click="setRuleViewMode(rule.id, 'source')"
              >源码</Button>
              <Button
                size="sm"
                variant="ghost"
                class="h-6 px-2.5 text-[11px]"
                :class="getRuleViewMode(rule.id) === 'split' ? 'bg-[var(--panel-3)] text-[var(--ink)]' : 'text-[var(--muted)]'"
                @click="setRuleViewMode(rule.id, 'split')"
              >对照</Button>
            </div>
            <Button size="sm" @click="openEditor(rule)">编辑</Button>
            <Button size="sm" variant="destructive" @click="requestDeleteRule(rule)">删除</Button>
          </div>
        </div>

        <!-- Body: Preview / Source / Split with collapsible max height -->
        <div
          class="mt-3 overflow-hidden rounded-[var(--radius-sm)] border border-[var(--border)] bg-[var(--bg)]"
        >
          <div
            v-if="getRuleViewMode(rule.id) === 'source'"
            class="overflow-auto p-3 font-[var(--font-mono)] text-xs leading-6 text-[var(--muted)]"
            :class="expandedRules[rule.id] ? 'max-h-none' : 'max-h-44'"
          >
            <div v-for="(line, li) in splitRuleLines(rule.body)" :key="li" class="flex items-baseline gap-2.5">
              <span class="w-6 shrink-0 text-right text-[11px] text-[var(--subtle)]/70 select-none">{{ li + 1 }}</span>
              <span class="min-w-0 flex-1 whitespace-pre-wrap break-words">{{ line || " " }}</span>
            </div>
          </div>
          <div
            v-else-if="getRuleViewMode(rule.id) === 'preview'"
            class="overflow-auto p-3"
            :class="expandedRules[rule.id] ? 'max-h-none' : 'max-h-44'"
            v-html="renderMarkdown(rule.body, false)"
          />
          <div
            v-else
            class="grid grid-cols-2 divide-x divide-[var(--border)] max-[820px]:grid-cols-1 max-[820px]:divide-x-0 max-[820px]:divide-y"
          >
            <div class="flex flex-col">
              <div class="border-b border-[var(--border)] bg-[var(--panel-2)] px-3 py-1 text-[11px] font-semibold text-[var(--subtle)]">Markdown 源码</div>
              <div
                class="overflow-auto p-3 font-[var(--font-mono)] text-xs leading-6 text-[var(--muted)]"
                :class="expandedRules[rule.id] ? 'max-h-none' : 'max-h-44'"
              >
                <div v-for="(line, li) in splitRuleLines(rule.body)" :key="li" class="flex items-baseline gap-2.5">
                  <span class="w-6 shrink-0 text-right text-[11px] text-[var(--subtle)]/70 select-none">{{ li + 1 }}</span>
                  <span class="min-w-0 flex-1 whitespace-pre-wrap break-words">{{ line || " " }}</span>
                </div>
              </div>
            </div>
            <div class="flex flex-col">
              <div class="border-b border-[var(--border)] bg-[var(--panel-2)] px-3 py-1 text-[11px] font-semibold text-[var(--subtle)]">渲染预览</div>
              <div
                class="overflow-auto p-3"
                :class="expandedRules[rule.id] ? 'max-h-none' : 'max-h-44'"
                v-html="renderMarkdown(rule.body, true)"
              />
            </div>
          </div>
          <button
            v-if="isRuleLong(rule.body)"
            type="button"
            class="flex w-full cursor-pointer items-center justify-center border-t border-[var(--border)] bg-[var(--panel-2)]/70 py-1.5 text-[11px] font-medium text-[var(--muted)] transition-colors hover:bg-[var(--panel-2)] hover:text-[var(--ink)]"
            @click="expandedRules[rule.id] = !expandedRules[rule.id]"
          >
            {{ expandedRules[rule.id] ? "收起内容 ↑" : `展开全部（共 ${ruleLineCount(rule.body)} 行）↓` }}
          </button>
        </div>
        <div class="mt-3 flex flex-wrap items-center gap-1.5">
          <span class="mr-1 text-xs text-[var(--subtle)]">分发目标（点击切换）：</span>
          <button
            v-for="hid in HARNESS_IDS"
            :key="hid"
            type="button"
            class="cursor-pointer rounded border px-2 py-0.5 font-[var(--font-mono)] text-[11px] font-semibold transition-colors"
            :class="rule.targets?.[hid] ? 'border-[var(--accent-line)] bg-[var(--accent-soft)] text-[var(--accent)]' : 'border-[var(--border)] bg-[var(--panel-2)] text-[var(--subtle)]'"
            @click="toggleRuleTarget(rule, hid)"
          >
            {{ hid }}
          </button>
        </div>
      </article>
    </section>

    <!-- WebStorm 3-Pane Reverse Adopt Merge Dialog -->
    <AppDialog
      :open="adoptOpen"
      :title="`三栏对比与反向收编 · ${adoptTarget?.label ?? ''}`"
      size="fullscreen"
      @update:open="adoptOpen = $event"
    >
      <div v-if="activeMergeBlock" class="grid gap-3">
        <div
          v-if="errorMessage"
          role="alert"
          class="rounded-[var(--radius-sm)] border border-[var(--destructive-line)] bg-[var(--destructive-soft)] px-3 py-2 text-xs text-[var(--destructive)]"
        >
          {{ errorMessage }}
        </div>
        <!-- Block Tabs with direct checkboxes -->
        <div class="flex flex-wrap items-center justify-between gap-2 border-b border-[var(--border)] pb-2.5">
          <div class="flex flex-wrap items-center gap-1.5">
            <div
              v-for="blk in mergeBlocks"
              :key="blk.id"
              class="flex items-center gap-1.5 rounded-[var(--radius-sm)] border px-2.5 py-1.5 text-xs font-semibold transition-colors"
              :class="blk.id === activeMergeBlock.id ? 'border-[var(--accent-line)] bg-[var(--accent-soft)] text-[var(--accent)]' : 'border-[var(--border)] bg-[var(--panel-2)] text-[var(--muted)]'"
            >
              <input
                type="checkbox"
                class="size-3.5 cursor-pointer accent-emerald-500"
                :checked="blk.choice !== 'ignore'"
                @click.stop="toggleBlockCheck(blk)"
              />
              <button
                type="button"
                class="cursor-pointer text-left"
                @click="activeBlockId = blk.id"
              >
                {{ blk.status === "conflict" ? "⚠ " : "" }}{{ blk.title }}
              </button>
              <span
                v-if="blk.choice !== 'ignore'"
                class="rounded px-1.5 py-0.5 text-[10px] font-medium"
                :class="blk.choice === 'discard' ? 'bg-red-500/20 text-red-300' : 'bg-emerald-500/20 text-emerald-300'"
              >
                {{ blk.choice === "discard" ? "删除" : blk.choice === "harness" ? "专属" : "基线" }}
              </span>
            </div>
          </div>
          <Button size="sm" @click="toggleAllBlocks">
            {{ selectedAdoptCount < mergeBlocks.length ? "全选" : "全不选" }}
          </Button>
        </div>

        <!-- One-click Disposition Bar -->
        <div class="flex flex-wrap items-center justify-between gap-2 rounded-[var(--radius-sm)] border border-[var(--border)] bg-[var(--panel-2)] px-3 py-2">
          <div class="flex flex-wrap items-center gap-1.5">
            <span class="text-xs text-[var(--muted)]">本段一键去向：</span>
            <Button size="sm" :variant="activeMergeBlock.choice === 'base' ? 'primary' : 'outline'" @click="setBlockChoice('base')">收录到通用基线</Button>
            <Button size="sm" :variant="activeMergeBlock.choice === 'harness' ? 'primary' : 'outline'" @click="setBlockChoice('harness')">收录为 {{ adoptTarget?.label }} 专属</Button>
            <Button v-if="activeMergeBlock.status === 'conflict'" size="sm" :variant="activeMergeBlock.choice === 'use_base' ? 'primary' : 'outline'" @click="setBlockChoice('use_base')">以通用基线为准</Button>
            <Button size="sm" :variant="activeMergeBlock.choice === 'ignore' ? 'primary' : 'outline'" @click="setBlockChoice('ignore')">保留本地不管</Button>
            <Button size="sm" :variant="activeMergeBlock.choice === 'discard' ? 'destructive' : 'outline'" @click="setBlockChoice('discard')">从本地删除（丢弃）</Button>
          </div>
          <div class="flex items-center gap-1.5">
            <Button size="sm" @click="pickAllLines('left')">全选左侧本地 »</Button>
            <Button size="sm" @click="pickAllLines('both')">两边合并保留</Button>
            <Button v-if="activeMergeBlock.baseLines.length > 0" size="sm" @click="pickAllLines('right')">« 全选右侧基线</Button>
          </div>
        </div>

        <!-- 3 Panes -->
        <div class="grid min-h-[380px] grid-cols-[minmax(0,1fr)_minmax(0,1.08fr)_minmax(0,1fr)] overflow-hidden rounded-[var(--radius-md)] border border-[var(--border)] bg-[var(--bg)] max-[960px]:grid-cols-1">
          <!-- Left: Local -->
          <div class="flex flex-col border-r border-[var(--border)]">
            <div class="flex items-center justify-between border-b border-[var(--border)] bg-[var(--panel-2)] px-3 py-2 text-xs font-semibold text-[var(--muted)]">
              <span class="truncate">本地文件 ({{ adoptTarget?.path }})</span>
              <span>{{ activeMergeBlock.localLines.length }} 行</span>
            </div>
            <div class="max-h-[46vh] flex-1 overflow-auto font-[var(--font-mono)] text-xs leading-6">
              <div
                v-for="(line, i) in activeMergeBlock.localLines"
                :key="i"
                class="flex items-start gap-2 border-b border-[var(--border)]/40 px-2.5 py-1"
                :class="line.picked ? 'bg-emerald-500/15 text-emerald-200' : 'opacity-45 line-through'"
              >
                <span class="w-5 shrink-0 text-right text-[var(--subtle)] select-none">{{ i + 1 }}</span>
                <span class="flex-1 break-words">{{ line.text }}</span>
                <button
                  type="button"
                  class="grid size-5 shrink-0 cursor-pointer place-items-center rounded border border-[var(--border-strong)] bg-[var(--panel)] text-[11px] font-bold hover:border-[var(--accent-line)]"
                  @click="toggleLine('left', i)"
                >
                  {{ line.picked ? "✓" : "»" }}
                </button>
              </div>
            </div>
          </div>

          <!-- Middle: Merged Result -->
          <div class="flex flex-col border-r border-[var(--border)]">
            <div class="flex items-center justify-between border-b border-[var(--border)] bg-emerald-500/10 px-3 py-2 text-xs font-semibold text-[var(--ink)]">
              <span>最终留存结果（实时合成 · 可微调）</span>
              <Badge :variant="activeMergeBlock.choice === 'discard' ? 'destructive' : activeMergeBlock.choice === 'ignore' ? 'default' : 'success'">
                {{ activeMergeBlock.choice === "discard" ? "将从本地删除" : activeMergeBlock.choice === "ignore" ? "保留本地不管" : `${activeMergeBlock.mergedText ? activeMergeBlock.mergedText.split('\n').filter(Boolean).length : 0} 行` }}
              </Badge>
            </div>
            <div v-if="activeMergeBlock.choice === 'ignore'" class="grid flex-1 place-items-center p-6 text-center text-xs text-[var(--muted)]">
              已选择「保留本地不管」，该段落将留在托管区之外，同步时原封不动保留。
            </div>
            <div v-else-if="activeMergeBlock.choice === 'discard'" class="grid flex-1 place-items-center p-6 text-center text-xs text-red-300">
              已选择「从本地删除（丢弃）」：确认后将先自动备份本地文件，再从此文件中精准移除该段落。
            </div>
            <Textarea
              v-else
              v-model="activeMergeBlock.mergedText"
              class="min-h-[340px] flex-1 resize-none rounded-none border-0 bg-transparent p-3 font-[var(--font-mono)] text-xs leading-6"
              spellcheck="false"
            />
          </div>

          <!-- Right: Baseline -->
          <div class="flex flex-col">
            <div class="flex items-center justify-between border-b border-[var(--border)] bg-[var(--panel-2)] px-3 py-2 text-xs font-semibold text-[var(--muted)]">
              <span>当前通用基线（skill-king 真源）</span>
              <span>{{ activeMergeBlock.baseLines.length }} 行</span>
            </div>
            <div class="max-h-[46vh] flex-1 overflow-auto font-[var(--font-mono)] text-xs leading-6">
              <div v-if="activeMergeBlock.baseLines.length === 0" class="p-6 text-center text-xs text-[var(--subtle)]">
                通用基线中尚无此规则段，可在左侧点击 » 逐行收录。
              </div>
              <div
                v-for="(line, i) in activeMergeBlock.baseLines"
                :key="i"
                class="flex items-start gap-2 border-b border-[var(--border)]/40 px-2.5 py-1"
                :class="line.picked ? 'bg-emerald-500/15 text-emerald-200' : 'opacity-45 line-through'"
              >
                <button
                  type="button"
                  class="grid size-5 shrink-0 cursor-pointer place-items-center rounded border border-[var(--border-strong)] bg-[var(--panel)] text-[11px] font-bold hover:border-[var(--accent-line)]"
                  @click="toggleLine('right', i)"
                >
                  {{ line.picked ? "✓" : "«" }}
                </button>
                <span class="w-5 shrink-0 text-right text-[var(--subtle)] select-none">{{ i + 1 }}</span>
                <span class="flex-1 break-words">{{ line.text }}</span>
              </div>
            </div>
          </div>
        </div>
      </div>

      <template #footer>
        <span class="text-xs text-[var(--muted)]">
          <template v-if="discardCount > 0">
            已选 {{ selectedAdoptCount }} / {{ mergeBlocks.length }} 段（其中 {{ discardCount }} 段将从本地文件删除，可选是否备份）
          </template>
          <template v-else>
            已勾选 {{ selectedAdoptCount }} / {{ mergeBlocks.length }} 段将收编至规则库（不会改动本地文件）
          </template>
        </span>
        <div class="flex gap-2">
          <Button @click="adoptOpen = false">取消</Button>
          <template v-if="discardCount > 0">
            <Button variant="outline" :disabled="busy || selectedAdoptCount === 0" @click="confirmAdopt(false)">备份并处理</Button>
            <Button variant="destructive" :loading="busy" :disabled="selectedAdoptCount === 0" @click="confirmAdopt(true)">
              直接处理（不备份删除 {{ discardCount }} 段）
            </Button>
          </template>
          <Button v-else variant="primary" :loading="busy" :disabled="selectedAdoptCount === 0" @click="confirmAdopt(false)">
            确认收编（已选 {{ selectedAdoptCount }} 段）
          </Button>
        </div>
      </template>
    </AppDialog>

    <!-- File Diff Preview Dialog -->
    <AppDialog
      :open="diffOpen"
      :title="`文件写入 Diff 预览 · ${diffPreview?.label ?? ''}`"
      size="xl"
      @update:open="diffOpen = $event"
    >
      <div v-if="!diffPreview" class="p-8 text-center text-sm text-[var(--muted)]">正在生成 Diff…</div>
      <div v-else class="grid gap-3">
        <div class="flex flex-wrap items-center justify-between gap-2 text-xs text-[var(--muted)]">
          <span class="font-[var(--font-mono)]">{{ diffPreview.path }}</span>
          <span>写入前将自动备份至：{{ diffPreview.backupPath }}</span>
        </div>
        <div class="max-h-[55vh] overflow-auto rounded-[var(--radius-md)] border border-[var(--border)] bg-[var(--bg)] font-[var(--font-mono)] text-xs leading-6">
          <div
            v-for="(line, idx) in diffPreview.lines"
            :key="idx"
            class="flex gap-2.5 px-3 py-0.5 whitespace-pre-wrap"
            :class="{
              'bg-emerald-500/15 text-emerald-200': line.type === 'add',
              'bg-red-500/15 text-red-200': line.type === 'del',
              'bg-sky-500/10 font-semibold text-sky-300': line.type === 'meta',
              'text-[var(--muted)]': line.type === 'ctx',
            }"
          >
            <span class="w-3 shrink-0 select-none">{{ line.type === "add" ? "+" : line.type === "del" ? "-" : line.type === "meta" ? "@" : " " }}</span>
            <span class="flex-1 break-words">{{ line.text }}</span>
          </div>
        </div>
      </div>
      <template #footer>
        <div class="flex w-full justify-end gap-2">
          <Button @click="diffOpen = false">关闭</Button>
          <Button v-if="diffPreview" variant="primary" :loading="busy" @click="syncTarget([diffPreview.targetId])">备份并同步此文件</Button>
        </div>
      </template>
    </AppDialog>

    <!-- Per-Target Effective Order Dialog -->
    <AppDialog
      :open="targetOrderOpen"
      :title="`编排生效顺序 · ${targetOrderTarget?.label ?? ''}`"
      size="lg"
      @update:open="targetOrderOpen = $event"
    >
      <div class="grid gap-3">
        <div
          v-if="errorMessage"
          role="alert"
          class="rounded-[var(--radius-sm)] border border-[var(--destructive-line)] bg-[var(--destructive-soft)] px-3 py-2 text-xs text-[var(--destructive)]"
        >
          {{ errorMessage }}
        </div>
        <p class="text-xs text-[var(--muted)]">
          以下顺序即写入 <code class="font-[var(--font-mono)] text-[var(--ink)]">{{ targetOrderTarget?.path }}</code> 的最终规则顺序，可自由穿插「通用基线」与「工具专属」。
        </p>
        <div class="grid gap-1.5">
          <div
            v-for="(item, idx) in targetOrderDraft"
            :key="item.id"
            draggable="true"
            class="flex items-center gap-2.5 rounded-[var(--radius-sm)] border bg-[var(--panel-2)] px-3 py-2.5 transition-colors"
            :class="targetOrderOverId === item.id ? 'border-[var(--accent-line)] ring-1 ring-[var(--accent-line)]' : 'border-[var(--border)]'"
            @dragstart="targetOrderDragId = item.id"
            @dragover.prevent="targetOrderOverId = item.id"
            @dragleave="handleTargetOrderDragLeave(item.id)"
            @drop.prevent="dropTargetOrderOn(item.id)"
            @dragend="clearTargetOrderDrag"
          >
            <span class="cursor-grab text-xs text-[var(--subtle)] select-none">⋮⋮</span>
            <span class="w-7 rounded bg-[var(--panel)] py-0.5 text-center font-[var(--font-mono)] text-[11px] font-bold text-[var(--muted)]">#{{ idx + 1 }}</span>
            <strong class="min-w-0 flex-1 truncate text-sm text-[var(--ink)]">{{ item.title }}</strong>
            <Badge :variant="item.scope === 'base' ? 'success' : 'warning'">
              {{ item.scope === "base" ? "通用基线" : `仅 ${item.harness || "工具专属"}` }}
            </Badge>
            <div class="inline-flex items-center rounded-[var(--radius-sm)] border border-[var(--border)] bg-[var(--bg)] p-0.5">
              <Button size="sm" variant="ghost" class="h-6 px-1.5 text-xs" :disabled="idx === 0" @click="moveTargetOrderItem(idx, -1)">↑</Button>
              <Button size="sm" variant="ghost" class="h-6 px-1.5 text-xs" :disabled="idx === targetOrderDraft.length - 1" @click="moveTargetOrderItem(idx, 1)">↓</Button>
            </div>
          </div>
        </div>
      </div>
      <template #footer>
        <Button v-if="targetOrderTarget?.customOrder" size="sm" :disabled="busy" @click="saveTargetOrder(true)">恢复默认顺序</Button>
        <span v-else class="text-xs text-[var(--muted)]">默认顺序：通用基线在前，工具专属在后</span>
        <div class="flex gap-2">
          <Button @click="targetOrderOpen = false">取消</Button>
          <Button variant="primary" :loading="busy" @click="saveTargetOrder(false)">保存顺序</Button>
        </div>
      </template>
    </AppDialog>

    <!-- Rule Editor Dialog -->
    <AppDialog :open="editorOpen" :title="editorDraft.id ? '编辑规则块' : '新建规则块'" size="lg" @update:open="editorOpen = $event">
      <div class="grid gap-3">
        <div
          v-if="errorMessage"
          role="alert"
          class="rounded-[var(--radius-sm)] border border-[var(--destructive-line)] bg-[var(--destructive-soft)] px-3 py-2 text-xs text-[var(--destructive)]"
        >
          {{ errorMessage }}
        </div>
        <label class="grid gap-1 text-xs text-[var(--muted)]">
          <span>规则标题</span>
          <Input v-model="editorDraft.title" placeholder="例如：防御性编程底线" />
        </label>
        <label class="grid gap-1 text-xs text-[var(--muted)]">
          <span>规则正文（Markdown）</span>
          <Textarea v-model="editorDraft.body" class="min-h-[160px] font-[var(--font-mono)] text-xs" placeholder="输入规则内容…" />
        </label>
      </div>
      <template #footer>
        <div class="flex w-full justify-end gap-2">
          <Button @click="editorOpen = false">取消</Button>
          <Button variant="primary" :loading="busy" @click="submitEditor">保存规则块</Button>
        </div>
      </template>
    </AppDialog>
    <!-- Rule Delete Confirm Dialog -->
    <AppDialog
      :open="deletingRule !== null"
      :title="`确认删除规则「${deletingRule?.title ?? ''}」？`"
      size="sm"
      @update:open="(open) => { if (!open) deletingRule = null }"
    >
      <p class="text-sm leading-6 text-[var(--muted)]">
        将从 Skill King 规则库中移除此规则块（不会立即改动各客户端本地文件，仅在下次执行正向同步时生效）。此操作不可撤销。
      </p>
      <template #footer>
        <div class="flex w-full justify-end gap-2">
          <Button :disabled="busy" @click="deletingRule = null">取消</Button>
          <Button variant="destructive" :loading="busy" @click="confirmDeleteRule">确认删除</Button>
        </div>
      </template>
    </AppDialog>
  </div>
</template>
