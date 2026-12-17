<script setup lang="ts">
import { shallowRef, watch } from "vue";
import { ChevronLeft, ExternalLink, GitBranch } from "lucide-vue-next";

import AppDialog from "@/components/app/AppDialog.vue";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { useAssetsCopy } from "../i18n";
import type { ClientPresence } from "@/features/clients/types";
import type { SkillBindingRequest, SkillRecord } from "../types";
import type { SkillSourceUpdateRequestDto } from "../skills/types";
import SkillDetailSkeleton from "./SkillDetailSkeleton.vue";
import SkillDiscoveryPanel from "./SkillDiscoveryPanel.vue";
import SkillDocumentPanel from "./SkillDocumentPanel.vue";
import SkillHarnessPanel from "./SkillHarnessPanel.vue";
import SkillLocationsPanel from "./SkillLocationsPanel.vue";
import SkillSourceAttributionPanel from "./SkillSourceAttributionPanel.vue";

interface Props {
  phase: "loading" | "detail" | null;
  skill: SkillRecord | null;
  inline?: boolean;
  existingGroups?: readonly string[];
  sourceUpdatePending?: boolean;
  clients?: ClientPresence;
  adoptPending?: boolean;
  pendingBindingRequest?: SkillBindingRequest | null;
  editPending?: boolean;
  copyPending?: boolean;
  updatePending?: boolean;
  deletePending?: boolean;
}

const props = withDefaults(defineProps<Props>(), {
  inline: false,
  existingGroups: () => [],
  sourceUpdatePending: false,
  clients: () => ({ codex: false, claude_code: false, cursor: false, opencode: false, openclaw: false, antigravity: false }),
  adoptPending: false,
  pendingBindingRequest: null,
  editPending: false,
  copyPending: false,
  updatePending: false,
  deletePending: false,
});

const emit = defineEmits<{
  close: [];
  notify: [message: string];
  adopt: [];
  bindingRequest: [request: SkillBindingRequest];
  saveDocument: [raw: string];
  copyIndependent: [];
  checkUpdate: [];
  restoreUpstream: [];
  detachUpstream: [];
  reconnectUpstream: [];
  deleteRequest: [];
  updateSource: [request: SkillSourceUpdateRequestDto, successMessage: string];
}>();

const copy = useAssetsCopy();
const readingMode = shallowRef(false);

watch(
  () => props.phase,
  () => {
    readingMode.value = false;
  },
);

function closeDialog() {
  emit("close");
}

function repositoryDisplayLabel(label: string | undefined, url: string): string {
  if (label) return label;
  try {
    const parsed = new URL(url);
    const path = parsed.pathname.replace(/^\//, "").replace(/\.git$/, "");
    return path || parsed.hostname;
  } catch {
    return url;
  }
}

</script>

<template>
  <template v-if="skill">
    <section
      v-if="inline && phase !== null"
      class="grid overflow-hidden rounded-[var(--radius-lg)] border border-[var(--border)] bg-[var(--panel)]"
      :class="{ 'fixed inset-4 z-[90] flex flex-col shadow-[0_28px_80px_rgb(3_7_13/48%)]': readingMode }"
    >
      <div class="flex items-center gap-2 border-b border-[var(--border)] bg-[color-mix(in_srgb,var(--panel-2)_55%,transparent)] px-5 py-2.5">
        <button
          type="button"
          class="inline-flex items-center gap-1 rounded-[var(--radius-sm)] border border-[var(--border)] bg-[var(--panel)] px-2.5 py-1 text-xs font-[650] text-[var(--ink)] transition hover:border-[var(--border-strong)] hover:bg-[var(--panel-2)]"
          @click="closeDialog"
        >
          <ChevronLeft class="size-3.5" aria-hidden="true" />
          <span>Skills</span>
        </button>
        <span class="text-xs text-[var(--subtle)]">/</span>
        <span class="truncate font-[var(--font-mono)] text-xs text-[var(--muted)]">{{ skill.name }}</span>
      </div>

      <div class="border-b border-[var(--border)] px-6 py-5 max-[560px]:p-[18px]">
        <SkillDetailSkeleton v-if="phase === 'loading'" region="header" />
        <div v-else class="grid min-w-0 w-full gap-3">
          <div class="flex flex-wrap items-center gap-[9px]">
            <h2 class="text-[22px] leading-[1.2] font-[760] text-[var(--ink)]">{{ skill.name }}</h2>
            <span v-if="skill.version" class="font-[var(--font-mono)] text-xs font-[680] text-[var(--muted)]">v{{ skill.version }}</span>
            <Badge :variant="skill.badgeTone === 'accent' ? 'success' : skill.badgeTone === 'warning' ? 'warning' : 'default'">{{ copy.skillWorkspace.dialog.managementState[skill.managementState] }}</Badge>
          </div>
          <div v-if="!readingMode" data-slot="skill-detail-source" class="flex min-w-0 flex-wrap items-center gap-[9px] overflow-hidden">
            <span class="inline-flex items-center gap-1 font-[var(--font-mono)] text-[10px] font-[760] text-[var(--subtle)] uppercase"><GitBranch class="size-3" aria-hidden="true" />{{ copy.skillWorkspace.dialog.source }}</span>
            <a v-if="skill.repositoryUrl" class="inline-flex min-h-[38px] min-w-0 max-w-full items-center gap-2 overflow-hidden rounded-[var(--radius-sm)] border border-[var(--border)] bg-[var(--panel)] px-3.5 text-[13px] text-[var(--ink)] hover:border-[var(--border-strong)] hover:bg-[var(--panel-2)] max-[560px]:w-full" :href="skill.repositoryUrl" target="_blank" rel="noreferrer noopener" :aria-label="copy.skillWorkspace.dialog.viewRepository"><span class="min-w-0 overflow-hidden text-ellipsis whitespace-nowrap">{{ repositoryDisplayLabel(skill.repositoryLabel, skill.repositoryUrl) }}</span><ExternalLink class="size-3.5 shrink-0" aria-hidden="true" /></a>
            <a v-if="skill.provenance?.sourceUrl" class="inline-flex min-h-[38px] min-w-0 max-w-full items-center gap-2 overflow-hidden rounded-[var(--radius-sm)] border border-[var(--border)] bg-[var(--panel)] px-3.5 text-[13px] text-[var(--ink)] hover:border-[var(--border-strong)] hover:bg-[var(--panel-2)] max-[560px]:w-full" :href="skill.provenance.sourceUrl" target="_blank" rel="noreferrer noopener" :aria-label="copy.skillWorkspace.dialog.viewExactSource"><span class="min-w-0 overflow-hidden text-ellipsis whitespace-nowrap">{{ copy.skillWorkspace.dialog.exactSourceLink }}</span><ExternalLink class="size-3.5 shrink-0" aria-hidden="true" /></a>
          </div>
          <div v-if="!readingMode" data-slot="skill-detail-description" class="grid w-full gap-1.5 rounded-[var(--radius-sm)] border border-[var(--border)] bg-[color-mix(in_srgb,var(--panel-2)_45%,transparent)] px-3.5 py-2.5">
            <strong class="text-xs font-[760] text-[var(--ink)]">{{ copy.skillWorkspace.dialog.descriptionLabel }}</strong>
            <p class="w-full text-[13px] leading-[1.55] text-[var(--muted)] [text-wrap:pretty]">{{ skill.description }}</p>
          </div>
        </div>
      </div>

      <div class="min-h-0 flex-1" :class="readingMode ? 'overflow-hidden' : 'overflow-auto'">
        <SkillDetailSkeleton v-if="phase === 'loading'" region="content" />
        <div
          v-else
          class="grid min-h-full content-start"
          :class="{ 'block h-full min-h-0': readingMode }"
        >
          <div
            data-slot="skill-detail-primary"
            class="min-h-0"
            :class="readingMode
              ? 'block h-full'
              : 'grid h-[460px] grid-cols-[minmax(0,1fr)_350px] max-[860px]:h-auto max-[860px]:grid-cols-1'"
          >
            <SkillDocumentPanel class="h-full" :skill="skill" :reading="readingMode" :editable="skill.managementState === 'managed'" :saving="editPending" @save="emit('saveDocument', $event)" @toggle-reading="readingMode = !readingMode" />
            <SkillDiscoveryPanel v-if="!readingMode && skill.managementState === 'candidate'" class="h-full" :skill="skill" />
            <SkillHarnessPanel v-if="!readingMode && skill.managementState !== 'candidate'" class="h-full" :skill="skill" :clients="clients" :pending-request="pendingBindingRequest" @binding-request="emit('bindingRequest', $event)" />
          </div>
          <SkillSourceAttributionPanel
            v-if="!readingMode"
            :skill="skill"
            :existing-groups="existingGroups"
            :updating="sourceUpdatePending"
            @update-source="(req, msg) => emit('updateSource', req, msg)"
          />
          <SkillLocationsPanel v-if="!readingMode" :skill="skill" @notify="emit('notify', $event)" />
        </div>
      </div>

      <footer v-if="!readingMode" class="flex min-h-[68px] flex-wrap items-center justify-between gap-3 border-t border-[var(--border)] px-6 py-3 max-[860px]:flex-col max-[860px]:items-stretch max-[560px]:px-[18px]">
        <SkillDetailSkeleton v-if="phase === 'loading'" region="footer" />
        <template v-else>
          <div v-if="skill.managementState === 'managed'" class="flex flex-wrap items-center gap-[9px] max-[860px]:justify-between max-[560px]:flex-col max-[560px]:items-stretch">
            <span class="grid min-w-40 gap-0.5"><strong class="text-xs text-[var(--ink)]">{{ copy.skillWorkspace.dialog.upstreamState[skill.upstreamState ?? 'detached'] }}</strong><small class="text-[10px] text-[var(--subtle)]">{{ copy.skillWorkspace.dialog.customizationState[skill.customizationState ?? 'clean'] }}</small></span>
            <div v-if="skill.upstreamState === 'tracked'" class="flex flex-wrap gap-2 max-[560px]:grid max-[560px]:grid-cols-1">
              <Button v-if="skill.customizationState === 'modified'" variant="destructive" :disabled="updatePending" @click="emit('restoreUpstream')">{{ copy.skillWorkspace.dialog.restoreUpstream }}</Button>
              <Button :loading="updatePending" @click="emit('checkUpdate')">{{ copy.skillWorkspace.dialog.checkUpdates }}</Button>
              <Button variant="outline" :disabled="updatePending" @click="emit('detachUpstream')">{{ copy.skillWorkspace.dialog.detachUpstream }}</Button>
            </div>
            <Button v-else-if="skill.upstreamState === 'detached' && (skill.repositoryUrl || skill.provenance?.repositoryUrl)" variant="destructive" :loading="updatePending" @click="emit('reconnectUpstream')">{{ copy.skillWorkspace.dialog.reconnectUpstream }}</Button>
          </div>
          <div class="flex items-center gap-[9px] max-[860px]:justify-end max-[560px]:flex-wrap max-[560px]:[&_[data-slot=button]]:flex-1">
            <Button v-if="skill.managementState === 'candidate'" variant="destructive" :disabled="deletePending" @click="emit('deleteRequest')">{{ copy.skillWorkspace.dialog.deleteSkill }}</Button>
            <Button v-if="skill.managementState === 'candidate'" variant="primary" :loading="adoptPending" @click="emit('adopt')">{{ copy.skillWorkspace.dialog.adopt }}</Button>
            <Button v-if="skill.managementState === 'plugin_component'" variant="primary" :loading="copyPending" @click="emit('copyIndependent')">{{ copy.skillWorkspace.dialog.copyIndependent }}</Button>
            <Button v-if="skill.managementState === 'managed'" variant="destructive" :disabled="deletePending" @click="emit('deleteRequest')">{{ copy.skillWorkspace.dialog.deleteSkill }}</Button>
          </div>
        </template>
      </footer>
    </section>

    <AppDialog
      v-else
      :open="phase !== null"
      :title="phase === 'loading' ? copy.skillWorkspace.dialog.loading : skill.name"
      :description="phase === 'detail' ? skill.description : undefined"
      :close-label="copy.skillWorkspace.dialog.close"
      :size="readingMode ? 'fullscreen' : 'xl'"
      :header-class="phase === 'loading'
        ? 'px-6 pt-[22px] pb-5 max-[560px]:p-[18px]'
        : readingMode
          ? 'items-center px-6 py-4'
          : 'items-start px-6 pt-[22px] pb-5 max-[560px]:p-[18px]'"
      :content-class="readingMode ? 'overflow-hidden p-0' : 'overflow-auto p-0'"
      :footer-class="readingMode
        ? 'hidden'
        : phase === 'loading'
          ? 'justify-between'
          : 'min-h-[68px] justify-between px-6 py-3 max-[860px]:flex-col max-[860px]:items-stretch max-[560px]:px-[18px]'"
      @update:open="!$event && closeDialog()"
    >
      <template #header>
        <SkillDetailSkeleton v-if="phase === 'loading'" region="header" />
        <div v-else class="grid min-w-0 w-full flex-1 gap-3">
          <div class="flex flex-wrap items-center gap-[9px]">
            <h2 class="text-[22px] leading-[1.2] font-[760] text-[var(--ink)]">{{ skill.name }}</h2>
            <span v-if="skill.version" class="font-[var(--font-mono)] text-xs font-[680] text-[var(--muted)]">v{{ skill.version }}</span>
            <Badge :variant="skill.badgeTone === 'accent' ? 'success' : skill.badgeTone === 'warning' ? 'warning' : 'default'">{{ copy.skillWorkspace.dialog.managementState[skill.managementState] }}</Badge>
          </div>
          <div v-if="!readingMode" data-slot="skill-detail-source" class="flex min-w-0 flex-wrap items-center gap-[9px] overflow-hidden">
            <span class="inline-flex items-center gap-1 font-[var(--font-mono)] text-[10px] font-[760] text-[var(--subtle)] uppercase"><GitBranch class="size-3" aria-hidden="true" />{{ copy.skillWorkspace.dialog.source }}</span>
            <a v-if="skill.repositoryUrl" class="inline-flex min-h-[38px] min-w-0 max-w-full items-center gap-2 overflow-hidden rounded-[var(--radius-sm)] border border-[var(--border)] bg-[var(--panel)] px-3.5 text-[13px] text-[var(--ink)] hover:border-[var(--border-strong)] hover:bg-[var(--panel-2)] max-[560px]:w-full" :href="skill.repositoryUrl" target="_blank" rel="noreferrer noopener" :aria-label="copy.skillWorkspace.dialog.viewRepository"><span class="min-w-0 overflow-hidden text-ellipsis whitespace-nowrap">{{ repositoryDisplayLabel(skill.repositoryLabel, skill.repositoryUrl) }}</span><ExternalLink class="size-3.5 shrink-0" aria-hidden="true" /></a>
            <a v-if="skill.provenance?.sourceUrl" class="inline-flex min-h-[38px] min-w-0 max-w-full items-center gap-2 overflow-hidden rounded-[var(--radius-sm)] border border-[var(--border)] bg-[var(--panel)] px-3.5 text-[13px] text-[var(--ink)] hover:border-[var(--border-strong)] hover:bg-[var(--panel-2)] max-[560px]:w-full" :href="skill.provenance.sourceUrl" target="_blank" rel="noreferrer noopener" :aria-label="copy.skillWorkspace.dialog.viewExactSource"><span class="min-w-0 overflow-hidden text-ellipsis whitespace-nowrap">{{ copy.skillWorkspace.dialog.exactSourceLink }}</span><ExternalLink class="size-3.5 shrink-0" aria-hidden="true" /></a>
          </div>
          <div v-if="!readingMode" data-slot="skill-detail-description" class="grid w-full gap-1.5">
            <strong class="text-xs font-[760] text-[var(--ink)]">{{ copy.skillWorkspace.dialog.descriptionLabel }}</strong>
            <p class="w-full text-[13px] leading-[1.55] text-[var(--muted)] [text-wrap:pretty]">{{ skill.description }}</p>
          </div>
        </div>
      </template>

      <SkillDetailSkeleton v-if="phase === 'loading'" region="content" />
      <div
        v-else
        class="grid min-h-full content-start"
        :class="{ 'block h-full min-h-0': readingMode }"
      >
        <div
          data-slot="skill-detail-primary"
          class="min-h-0"
          :class="readingMode
            ? 'block h-full'
            : 'grid h-[430px] grid-cols-[minmax(0,1fr)_350px] max-[860px]:h-auto max-[860px]:grid-cols-1'"
        >
          <SkillDocumentPanel class="h-full" :skill="skill" :reading="readingMode" :editable="skill.managementState === 'managed'" :saving="editPending" @save="emit('saveDocument', $event)" @toggle-reading="readingMode = !readingMode" />
          <SkillDiscoveryPanel v-if="!readingMode && skill.managementState === 'candidate'" class="h-full" :skill="skill" />
          <SkillHarnessPanel v-if="!readingMode && skill.managementState !== 'candidate'" class="h-full" :skill="skill" :clients="clients" :pending-request="pendingBindingRequest" @binding-request="emit('bindingRequest', $event)" />
        </div>
        <SkillLocationsPanel v-if="!readingMode" :skill="skill" @notify="emit('notify', $event)" />
      </div>

      <template #footer>
        <SkillDetailSkeleton v-if="phase === 'loading'" region="footer" />
        <template v-else>
          <div v-if="skill.managementState === 'managed'" class="flex flex-wrap items-center gap-[9px] max-[860px]:justify-between max-[560px]:flex-col max-[560px]:items-stretch">
            <span class="grid min-w-40 gap-0.5"><strong class="text-xs text-[var(--ink)]">{{ copy.skillWorkspace.dialog.upstreamState[skill.upstreamState ?? 'detached'] }}</strong><small class="text-[10px] text-[var(--subtle)]">{{ copy.skillWorkspace.dialog.customizationState[skill.customizationState ?? 'clean'] }}</small></span>
            <div v-if="skill.upstreamState === 'tracked'" class="flex flex-wrap gap-2 max-[560px]:grid max-[560px]:grid-cols-1">
              <Button v-if="skill.customizationState === 'modified'" variant="destructive" :disabled="updatePending" @click="emit('restoreUpstream')">{{ copy.skillWorkspace.dialog.restoreUpstream }}</Button>
              <Button :loading="updatePending" @click="emit('checkUpdate')">{{ copy.skillWorkspace.dialog.checkUpdates }}</Button>
              <Button variant="outline" :disabled="updatePending" @click="emit('detachUpstream')">{{ copy.skillWorkspace.dialog.detachUpstream }}</Button>
            </div>
            <Button v-else-if="skill.upstreamState === 'detached' && (skill.repositoryUrl || skill.provenance?.repositoryUrl)" variant="destructive" :loading="updatePending" @click="emit('reconnectUpstream')">{{ copy.skillWorkspace.dialog.reconnectUpstream }}</Button>
          </div>
          <div class="flex items-center gap-[9px] max-[860px]:justify-end max-[560px]:flex-wrap max-[560px]:[&_[data-slot=button]]:flex-1">
            <Button v-if="skill.managementState === 'candidate'" variant="destructive" :disabled="deletePending" @click="emit('deleteRequest')">{{ copy.skillWorkspace.dialog.deleteSkill }}</Button>
            <Button v-if="skill.managementState === 'candidate'" variant="primary" :loading="adoptPending" @click="emit('adopt')">{{ copy.skillWorkspace.dialog.adopt }}</Button>
            <Button v-if="skill.managementState === 'plugin_component'" variant="primary" :loading="copyPending" @click="emit('copyIndependent')">{{ copy.skillWorkspace.dialog.copyIndependent }}</Button>
            <Button v-if="skill.managementState === 'managed'" variant="destructive" :disabled="deletePending" @click="emit('deleteRequest')">{{ copy.skillWorkspace.dialog.deleteSkill }}</Button>
          </div>
        </template>
      </template>
    </AppDialog>
  </template>
</template>
