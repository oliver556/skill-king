<script setup lang="ts">
import { computed, shallowRef, watch } from "vue";
import { ExternalLink, Search } from "lucide-vue-next";

import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import type { SkillRecord } from "../types";
import type { SkillSourceUpdateRequestDto } from "../skills/types";

interface Props {
  skill: SkillRecord;
  existingGroups?: readonly string[];
  updating?: boolean;
}

const props = withDefaults(defineProps<Props>(), {
  existingGroups: () => [],
  updating: false,
});

const emit = defineEmits<{
  updateSource: [request: SkillSourceUpdateRequestDto, successMessage: string];
}>();

const customGroupInput = shallowRef(props.skill.customGroup ?? "");
const repoInput = shallowRef(props.skill.provenance?.repositoryUrl ?? props.skill.repositoryUrl ?? "");

watch(
  () => props.skill.id,
  () => {
    customGroupInput.value = props.skill.customGroup ?? "";
    repoInput.value = props.skill.provenance?.repositoryUrl ?? props.skill.repositoryUrl ?? "";
  },
);

watch(
  () => props.skill.customGroup,
  (val) => {
    customGroupInput.value = val ?? "";
  },
);

watch(
  () => props.skill.provenance?.repositoryUrl,
  (val) => {
    if (val) repoInput.value = val;
  },
);

const githubSearchUrl = computed(() => {
  const desc = props.skill.description?.trim() ?? "";
  let q = `"${props.skill.name}" filename:SKILL.md`;
  if (desc) {
    const words = desc.replaceAll('"', " ").split(/\s+/).filter(Boolean).slice(0, 8).join(" ");
    if (words) q = `"${words}" filename:SKILL.md`;
  }
  const params = new URLSearchParams({ q, type: "code" });
  return `https://github.com/search?${params.toString()}`;
});

function saveCustomGroup(value?: string) {
  const trimmed = (value ?? customGroupInput.value).trim();
  customGroupInput.value = trimmed;
  emit(
    "updateSource",
    { mode: "group_only", customGroup: trimmed },
    trimmed ? `已归入分组「${trimmed}」` : "已清除自定义分组",
  );
}

function bindGitHub() {
  const trimmed = repoInput.value.trim();
  if (!trimmed) return;
  emit("updateSource", { mode: "github", repositoryUrl: trimmed }, "已绑定 GitHub 来源");
}

function markLocalCustom() {
  repoInput.value = "";
  emit("updateSource", { mode: "local_custom" }, "已标记为本地原创");
}
</script>

<template>
  <section class="grid gap-3.5 border-b border-[var(--border)] px-6 py-4 max-[560px]:px-[18px]">
    <div class="flex flex-wrap items-center justify-between gap-2">
      <strong class="text-[13px] font-[760] text-[var(--ink)]">来源与归属</strong>
      <a
        :href="githubSearchUrl"
        target="_blank"
        rel="noreferrer noopener"
        class="inline-flex items-center gap-1.5 rounded-[var(--radius-sm)] border border-[var(--border)] bg-[var(--panel)] px-2.5 py-1 text-xs font-[600] text-[var(--ink)] transition hover:border-[var(--border-strong)] hover:bg-[var(--panel-2)]"
      >
        <Search class="size-3.5" aria-hidden="true" />
        <span>去 GitHub 搜索同款</span>
        <ExternalLink class="size-3 opacity-70" aria-hidden="true" />
      </a>
    </div>

    <p v-if="skill.managementState !== 'managed'" class="text-xs leading-[1.6] text-[var(--muted)]">
      接管到共享库后，即可为该 Skill 关联 GitHub 仓库（支持后续检查上游更新）或归入自定义分组。
    </p>

    <div v-else class="grid gap-3.5 rounded-[var(--radius-md)] border border-[var(--border)] bg-[color-mix(in_srgb,var(--panel-2)_45%,transparent)] p-3.5">
      <!-- 1. 自定义分组 -->
      <div class="grid gap-2">
        <div class="flex flex-wrap items-center gap-2">
          <span class="text-xs font-[700] text-[var(--muted)]">自定义分组</span>
          <span class="text-[11px] text-[var(--subtle)]">设置后在「按来源」视图中优先按此分组展示</span>
        </div>
        <div class="flex flex-wrap items-center gap-2">
          <input
            v-model="customGroupInput"
            type="text"
            placeholder="输入分组名，例如：uking 套件 / 个人工作流"
            :disabled="updating"
            class="h-8 min-w-[220px] flex-1 rounded-[var(--radius-sm)] border border-[var(--border)] bg-[var(--bg)] px-2.5 text-xs text-[var(--ink)] outline-none focus:border-[var(--accent-line)]"
            @keydown.enter.prevent="saveCustomGroup()"
          />
          <Button
            size="sm"
            variant="primary"
            :disabled="updating || customGroupInput.trim() === (skill.customGroup ?? '')"
            @click="saveCustomGroup()"
          >
            保存分组
          </Button>
          <Button
            v-if="skill.customGroup"
            size="sm"
            variant="outline"
            :disabled="updating"
            @click="saveCustomGroup('')"
          >
            清除
          </Button>
        </div>
        <div v-if="existingGroups.length > 0" class="flex flex-wrap items-center gap-1.5">
          <span class="text-[11px] text-[var(--subtle)]">已有分组：</span>
          <button
            v-for="group in existingGroups"
            :key="group"
            type="button"
            :disabled="updating || skill.customGroup === group"
            class="rounded-full border px-2.5 py-0.5 text-[11px] font-[600] transition"
            :class="skill.customGroup === group
              ? 'border-[var(--accent-line)] bg-[var(--accent-soft)] text-[var(--accent)]'
              : 'border-[var(--border)] bg-[var(--panel)] text-[var(--muted)] hover:border-[var(--border-strong)] hover:text-[var(--ink)]'"
            @click="saveCustomGroup(group)"
          >
            {{ group }}
          </button>
        </div>
      </div>

      <div class="h-px bg-[var(--border)]" />

      <!-- 2. 上游仓库来源 -->
      <div class="grid gap-2">
        <div class="flex flex-wrap items-center gap-2">
          <span class="text-xs font-[700] text-[var(--muted)]">上游仓库来源</span>
          <Badge v-if="skill.provenance?.repositoryLabel" variant="warning">{{ skill.provenance.repositoryLabel }}</Badge>
          <Badge v-if="skill.provenance?.evidenceKind === 'user_bound'" variant="default">手动绑定</Badge>
          <Badge v-if="!skill.provenance?.repositoryLabel && skill.provenance?.kind === 'local_custom'" variant="success">本地原创</Badge>
          <Badge v-if="!skill.provenance?.repositoryLabel && skill.provenance?.kind !== 'local_custom'" variant="default">未关联仓库</Badge>
        </div>
        <div class="flex flex-wrap items-center gap-2">
          <input
            v-model="repoInput"
            type="text"
            placeholder="粘贴 GitHub 仓库链接或 owner/repo（如 simple0926/app-logo-design）"
            :disabled="updating"
            class="h-8 min-w-[240px] flex-1 rounded-[var(--radius-sm)] border border-[var(--border)] bg-[var(--bg)] px-2.5 font-[var(--font-mono)] text-xs text-[var(--ink)] outline-none focus:border-[var(--accent-line)]"
            @keydown.enter.prevent="bindGitHub"
          />
          <Button
            size="sm"
            variant="primary"
            :disabled="updating || !repoInput.trim()"
            @click="bindGitHub"
          >
            绑定 GitHub
          </Button>
          <Button
            v-if="skill.provenance?.kind !== 'local_custom'"
            size="sm"
            variant="outline"
            :disabled="updating"
            @click="markLocalCustom"
          >
            标记本地原创
          </Button>
        </div>
      </div>
    </div>
  </section>
</template>
