<script setup lang="ts">
import { computed, shallowRef, watch } from "vue";
import { Check, Maximize2, Minimize2, Pencil, X } from "lucide-vue-next";

import { Button } from "@/components/ui/button";
import { Textarea } from "@/components/ui/textarea";
import type { SkillRecord } from "../types";
import { useAssetsCopy } from "../i18n";

interface Props {
  skill: SkillRecord;
  reading: boolean;
  editable?: boolean;
  saving?: boolean;
}

const props = withDefaults(defineProps<Props>(), { editable: false, saving: false });

const emit = defineEmits<{
  toggleReading: [];
  save: [raw: string];
}>();

const copy = useAssetsCopy();
const editing = shallowRef(false);
const viewMode = shallowRef<"preview" | "source">("preview");
const draft = shallowRef(props.skill.document?.raw ?? "");

interface MarkdownBlock {
  kind: "frontmatter" | "code" | "heading" | "quote" | "bullet" | "divider" | "paragraph";
  content: string;
  level?: number;
  lang?: string;
  indent?: boolean;
}

function escapeHtml(text: string): string {
  return text.replaceAll("&", "&amp;").replaceAll("<", "&lt;").replaceAll(">", "&gt;");
}

function renderInlineMarkdown(text: string): string {
  return escapeHtml(text)
    .replace(/`([^`]+)`/g, '<code class="rounded bg-[var(--panel-2)] px-1 py-0.5 font-[var(--font-mono)] text-[11.5px] text-[var(--ink)]">$1</code>')
    .replace(/\*\*([^*]+)\*\*/g, '<strong class="font-[700] text-[var(--ink)]">$1</strong>')
    .replace(/\*([^*]+)\*/g, "<em>$1</em>");
}

const parsedBlocks = computed<MarkdownBlock[]>(() => {
  const raw = props.skill.document?.raw ?? "";
  if (!raw) return [];
  const lines = raw.split(/\r?\n/);
  const blocks: MarkdownBlock[] = [];
  let i = 0;

  if (lines[0]?.trim() === "---") {
    let endIdx = -1;
    for (let j = 1; j < lines.length; j += 1) {
      if (lines[j]?.trim() === "---") {
        endIdx = j;
        break;
      }
    }
    if (endIdx > 0) {
      const fm = lines.slice(1, endIdx).join("\n").trim();
      if (fm) blocks.push({ kind: "frontmatter", content: fm });
      i = endIdx + 1;
    }
  }

  while (i < lines.length) {
    const line = lines[i] ?? "";
    const trimmed = line.trim();
    if (!trimmed) {
      i += 1;
      continue;
    }
    if (trimmed.startsWith("```")) {
      const lang = trimmed.slice(3).trim();
      const codeLines: string[] = [];
      i += 1;
      while (i < lines.length && !(lines[i]?.trim().startsWith("```"))) {
        codeLines.push(lines[i] ?? "");
        i += 1;
      }
      if (i < lines.length) i += 1;
      blocks.push({ kind: "code", lang, content: codeLines.join("\n") });
      continue;
    }
    if (trimmed === "---" || trimmed === "***") {
      blocks.push({ kind: "divider", content: "" });
      i += 1;
      continue;
    }
    const headingMatch = /^(#{1,4})\s+(.+)$/.exec(trimmed);
    if (headingMatch) {
      blocks.push({ kind: "heading", level: headingMatch[1].length, content: headingMatch[2] });
      i += 1;
      continue;
    }
    if (trimmed.startsWith("> ") || trimmed === ">") {
      blocks.push({ kind: "quote", content: trimmed === ">" ? "" : trimmed.slice(2) });
      i += 1;
      continue;
    }
    if (trimmed.startsWith("- ") || trimmed.startsWith("* ")) {
      blocks.push({ kind: "bullet", indent: line.startsWith("  ") || line.startsWith("\t"), content: trimmed.slice(2) });
      i += 1;
      continue;
    }
    blocks.push({ kind: "paragraph", content: trimmed });
    i += 1;
  }
  return blocks;
});

watch(
  () => props.skill.document?.raw,
  (raw) => {
    if (!editing.value) draft.value = raw ?? "";
  },
);

function startEditing() {
  draft.value = props.skill.document?.raw ?? "";
  editing.value = true;
}

function cancelEditing() {
  draft.value = props.skill.document?.raw ?? "";
  editing.value = false;
}

function saveDocument() {
  emit("save", draft.value);
  editing.value = false;
}
</script>

<template>
  <main data-slot="skill-document-panel" class="flex min-h-0 min-w-0 flex-col border-b border-[var(--border)] px-6 pb-[18px] max-[860px]:h-[360px] max-[860px]:px-[18px]" :class="{ 'h-full border-b-0 px-6 pb-6 max-[860px]:h-full max-[860px]:px-[18px] max-[860px]:pb-[18px]': reading }">
    <div class="flex min-h-[46px] shrink-0 items-center justify-between gap-4" :class="{ 'min-h-[52px]': reading }">
      <strong class="text-[13px] font-[760] text-[var(--muted)]">{{ copy.skillWorkspace.dialog.skillDocument }}</strong>
      <div class="flex items-center gap-1.5">
        <div v-if="!editing" class="inline-flex rounded-[var(--radius-sm)] border border-[var(--border)] bg-[var(--panel-2)] p-0.5 text-xs">
          <button
            type="button"
            class="rounded-[5px] px-2.5 py-1 font-[600] transition"
            :class="viewMode === 'preview' ? 'bg-[var(--accent)] text-[var(--accent-ink)]' : 'text-[var(--muted)] hover:text-[var(--ink)]'"
            @click="viewMode = 'preview'"
          >
            预览
          </button>
          <button
            type="button"
            class="rounded-[5px] px-2.5 py-1 font-[600] transition"
            :class="viewMode === 'source' ? 'bg-[var(--accent)] text-[var(--accent-ink)]' : 'text-[var(--muted)] hover:text-[var(--ink)]'"
            @click="viewMode = 'source'"
          >
            源码
          </button>
        </div>
        <template v-if="editing">
          <Button size="icon" class="size-[34px] text-[var(--muted)]" :aria-label="copy.skillWorkspace.dialog.cancelEdit" :title="copy.skillWorkspace.dialog.cancelEdit" @click="cancelEditing"><X class="size-4" aria-hidden="true" /></Button>
          <Button size="icon" variant="primary" class="size-[34px]" :loading="saving" :aria-label="copy.skillWorkspace.dialog.saveChanges" :title="copy.skillWorkspace.dialog.saveChanges" @click="saveDocument"><Check class="size-4" aria-hidden="true" /></Button>
        </template>
        <Button v-else-if="editable" size="icon" class="size-[34px] text-[var(--muted)]" :aria-label="copy.skillWorkspace.dialog.editDocument" :title="copy.skillWorkspace.dialog.editDocument" @click="startEditing"><Pencil class="size-4" aria-hidden="true" /></Button>
        <Button size="icon" class="size-[34px] text-[var(--muted)]" :aria-label="reading ? copy.skillWorkspace.dialog.exitReading : copy.skillWorkspace.dialog.fullScreenReading" :aria-pressed="reading" :title="reading ? copy.skillWorkspace.dialog.exitReading : copy.skillWorkspace.dialog.fullScreenReading" @click="emit('toggleReading')">
          <Minimize2 v-if="reading" class="size-4" aria-hidden="true" />
          <Maximize2 v-else class="size-4" aria-hidden="true" />
        </Button>
      </div>
    </div>

    <Textarea v-if="editing" v-model="draft" class="h-0 min-h-0 flex-1 resize-none border-[var(--accent-line)] bg-[var(--bg)] p-4 font-[var(--font-mono)] text-xs leading-[1.7]" :aria-label="copy.skillWorkspace.dialog.documentContent" spellcheck="false" />
    <article v-else data-slot="skill-document-scroll" class="document-scroll h-0 min-h-0 flex-1 overflow-x-hidden overflow-y-auto rounded-[var(--radius-md)] border border-[var(--border)] bg-[color-mix(in_srgb,var(--bg)_58%,var(--panel-2))] [scrollbar-color:var(--border-strong)_transparent] [scrollbar-gutter:stable] [scrollbar-width:thin]" tabindex="0">
      <div v-if="viewMode === 'preview' && parsedBlocks.length > 0" class="grid gap-2.5 px-5 pt-[18px] pb-[22px] text-[13px] leading-[1.7] text-[var(--muted)]">
        <template v-for="(block, idx) in parsedBlocks" :key="idx">
          <div v-if="block.kind === 'frontmatter'" class="grid gap-1 rounded-[var(--radius-sm)] border border-[var(--border)] bg-[color-mix(in_srgb,var(--panel-2)_55%,transparent)] p-3">
            <span class="font-[var(--font-mono)] text-[10px] font-[700] tracking-wider text-[var(--subtle)] uppercase">FRONTMATTER</span>
            <pre class="m-0 whitespace-pre-wrap font-[var(--font-mono)] text-xs leading-[1.6] text-[var(--muted)]">{{ block.content }}</pre>
          </div>
          <div v-else-if="block.kind === 'code'" class="grid gap-1 rounded-[var(--radius-sm)] bg-[color-mix(in_srgb,var(--bg)_78%,black)] p-3">
            <span v-if="block.lang" class="font-[var(--font-mono)] text-[10px] font-[700] text-[var(--subtle)] uppercase">{{ block.lang }}</span>
            <pre class="m-0 overflow-x-auto font-[var(--font-mono)] text-xs leading-[1.6] text-[var(--ink)]">{{ block.content }}</pre>
          </div>
          <component
            :is="block.level === 1 ? 'h3' : 'h4'"
            v-else-if="block.kind === 'heading'"
            class="font-[760] text-[var(--ink)]"
            :class="block.level === 1 ? 'mt-2 text-[18px]' : block.level === 2 ? 'mt-2 text-[15px]' : 'mt-1 text-[13.5px]'"
            v-html="renderInlineMarkdown(block.content)"
          />
          <blockquote v-else-if="block.kind === 'quote'" class="border-l-2 border-[var(--accent)] pl-3 text-[var(--muted)]" v-html="renderInlineMarkdown(block.content)" />
          <div v-else-if="block.kind === 'bullet'" class="flex items-start gap-2" :class="block.indent ? 'pl-5' : 'pl-1.5'">
            <span class="text-[var(--subtle)]">•</span>
            <span class="min-w-0 flex-1" v-html="renderInlineMarkdown(block.content)" />
          </div>
          <hr v-else-if="block.kind === 'divider'" class="my-1 border-[var(--border)]" />
          <p v-else class="m-0" v-html="renderInlineMarkdown(block.content)" />
        </template>
      </div>
      <div v-else class="px-5 pt-[18px] pb-[22px] leading-[1.72] text-[var(--muted)] [&_h3]:text-[var(--ink)] [&_h3]:text-[19px] [&_h3]:mb-3 [&_h4]:mt-[22px] [&_h4]:mb-2 [&_h4]:text-sm [&_h4]:text-[var(--ink)] [&_p]:mb-2.5 [&_ul]:mt-2 [&_ul]:grid [&_ul]:gap-1.5 [&_ul]:pl-5">
        <h3>{{ skill.name }}</h3>
        <p>{{ skill.description }}</p>
        <pre class="min-w-0 max-w-full whitespace-pre-wrap font-[var(--font-mono)] text-xs leading-[1.72] [overflow-wrap:anywhere] [word-break:break-word]">{{ skill.document?.raw }}</pre>
      </div>
    </article>
  </main>
</template>

<style scoped>
.document-scroll::-webkit-scrollbar { width: 8px; }
.document-scroll::-webkit-scrollbar-track { background: transparent; }
.document-scroll::-webkit-scrollbar-thumb { border: 2px solid transparent; border-radius: 999px; background: var(--border-strong); background-clip: padding-box; }
</style>
