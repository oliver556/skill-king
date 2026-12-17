<script setup lang="ts">
import { computed } from "vue";
import { ChevronLeft, ExternalLink, RefreshCw } from "lucide-vue-next";

import AppDialog from "@/components/app/AppDialog.vue";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { useLocale } from "@/i18n";
import { useMarketplaceCopy } from "../i18n";
import { useMarketplaceSkillDetailQuery } from "../queries";

const props = defineProps<{
  open: boolean;
  skillId: string | null;
  inline?: boolean;
}>();

const emit = defineEmits<{
  close: [];
  install: [itemId: string];
  openLocal: [localSkillId: string, state: "in_use" | "needs_review"];
}>();
const copy = useMarketplaceCopy();
const { locale } = useLocale();
const detailQuery = useMarketplaceSkillDetailQuery(() => props.skillId);
const detail = computed(() => detailQuery.data.value);
const title = computed(() => detail.value?.item.name ?? copy.value.detail.loadingTitle);

function formatBytes(value: number) {
  return new Intl.NumberFormat(locale.value, { maximumFractionDigits: 1 }).format(value) + " B";
}
</script>

<template>
  <section v-if="inline && open" class="grid overflow-hidden rounded-[var(--radius-lg)] border border-[var(--border)] bg-[var(--panel)]">
    <div class="flex items-center gap-2 border-b border-[var(--border)] bg-[color-mix(in_srgb,var(--panel-2)_55%,transparent)] px-5 py-2.5">
      <button
        type="button"
        class="inline-flex items-center gap-1 rounded-[var(--radius-sm)] border border-[var(--border)] bg-[var(--panel)] px-2.5 py-1 text-xs font-[650] text-[var(--ink)] transition hover:border-[var(--border-strong)] hover:bg-[var(--panel-2)]"
        @click="emit('close')"
      >
        <ChevronLeft class="size-3.5" aria-hidden="true" />
        <span>发现商城</span>
      </button>
      <span class="text-xs text-[var(--subtle)]">/</span>
      <span class="truncate font-[var(--font-mono)] text-xs text-[var(--muted)]">{{ title }}</span>
    </div>

    <div class="border-b border-[var(--border)] px-6 py-5">
      <h2 class="text-[22px] leading-[1.2] font-[760] text-[var(--ink)]">{{ title }}</h2>
      <p v-if="detail?.item.description" class="mt-2 text-sm leading-[1.6] text-[var(--muted)]">{{ detail.item.description }}</p>
    </div>

    <div v-if="detailQuery.isPending.value" class="grid min-h-[360px] place-items-center" role="status" :aria-label="copy.detail.loading">
      <div class="grid justify-items-center gap-3 text-sm text-[var(--muted)]"><RefreshCw class="size-5 animate-spin" aria-hidden="true" />{{ copy.detail.loading }}</div>
    </div>

    <div v-else-if="detailQuery.isError.value" class="grid min-h-[360px] place-items-center px-5 text-center">
      <div class="grid justify-items-center gap-3"><h3 class="text-base text-[var(--ink)]">{{ copy.detail.unavailable }}</h3><Button @click="detailQuery.refetch()">{{ copy.states.retry }}</Button></div>
    </div>

    <div v-else-if="detail" class="grid min-h-0 grid-cols-[minmax(0,1fr)_340px] max-[760px]:grid-cols-1">
      <main class="min-w-0 border-r border-[var(--border)] px-[26px] pt-[22px] pb-8 max-[760px]:border-r-0 max-[760px]:border-b max-[760px]:p-[18px]">
        <div class="flex flex-wrap items-center gap-2"><h3 class="text-[13px] font-[740] text-[var(--ink)]">{{ copy.detail.skillDocument }}</h3><Badge variant="success">{{ copy.detail.sourceVerified }}</Badge></div>
        <p class="mt-2.5 mb-5 text-sm leading-[1.6] text-[var(--muted)]">{{ copy.detail.documentIntro }}</p>
        <pre class="max-h-[540px] overflow-auto whitespace-pre-wrap break-words rounded-[var(--radius-md)] border border-[var(--border)] bg-[color-mix(in_srgb,var(--bg)_54%,var(--panel-2))] p-[22px] font-[var(--font-mono)] text-xs leading-[1.65] text-[var(--muted)]">{{ detail.resolved.document }}</pre>
      </main>

      <aside class="grid content-start gap-[22px] p-[22px] max-[760px]:p-[18px]">
        <section>
          <h3 class="text-[13px] font-[740] text-[var(--ink)]">{{ copy.detail.sourceInfo }}</h3>
          <div class="mt-3 grid gap-2">
            <a class="inline-flex min-h-10 items-center justify-between gap-3 rounded-[var(--radius-sm)] border border-[var(--border)] px-3 text-xs font-[650] text-[var(--ink)] hover:border-[var(--border-strong)]" :href="detail.resolved.repositoryUrl" target="_blank" rel="noreferrer">{{ copy.detail.github }}<ExternalLink class="size-3.5" aria-hidden="true" /></a>
            <a class="inline-flex min-h-10 items-center justify-between gap-3 rounded-[var(--radius-sm)] border border-[var(--border)] px-3 text-xs font-[650] text-[var(--ink)] hover:border-[var(--border-strong)]" :href="detail.resolved.sourceUrl" target="_blank" rel="noreferrer">{{ copy.detail.immutableSource }}<ExternalLink class="size-3.5" aria-hidden="true" /></a>
            <a class="inline-flex min-h-10 items-center justify-between gap-3 rounded-[var(--radius-sm)] border border-[var(--border)] px-3 text-xs font-[650] text-[var(--ink)] hover:border-[var(--border-strong)]" :href="detail.item.catalogUrl" target="_blank" rel="noreferrer">{{ copy.detail.catalog }}<ExternalLink class="size-3.5" aria-hidden="true" /></a>
          </div>
        </section>

        <section>
          <h3 class="text-[13px] font-[740] text-[var(--ink)]">{{ copy.detail.immutableEvidence }}</h3>
          <dl class="mt-2.5 grid gap-2 text-xs [&>div]:grid [&>div]:gap-1 [&>div]:border-b [&>div]:border-[var(--border)] [&>div]:pb-2 [&>div:last-child]:border-b-0 [&_dd]:break-all [&_dd]:font-[var(--font-mono)] [&_dd]:text-[var(--ink)] [&_dt]:text-[var(--muted)]">
            <div><dt>{{ copy.detail.repository }}</dt><dd>{{ detail.resolved.repository }}</dd></div>
            <div><dt>{{ copy.detail.path }}</dt><dd>{{ detail.resolved.sourcePath }}</dd></div>
            <div><dt>{{ copy.detail.revision }}</dt><dd>{{ detail.resolved.revision }}</dd></div>
            <div><dt>{{ copy.detail.contentHash }}</dt><dd>{{ detail.resolved.contentHash }}</dd></div>
            <div><dt>{{ copy.detail.files }}</dt><dd>{{ copy.detail.fileCount(detail.resolved.files.length) }}</dd></div>
            <div><dt>{{ copy.detail.size }}</dt><dd>{{ formatBytes(detail.resolved.totalBytes) }}</dd></div>
          </dl>
        </section>
      </aside>
    </div>

    <footer class="flex items-center justify-end gap-2.5 border-t border-[var(--border)] px-6 py-3.5">
      <Button @click="emit('close')">{{ copy.detail.close }}</Button>
      <Button
        v-if="detail?.item.installationStatus === 'installed' && detail.item.localSkillId"
        variant="primary"
        @click="emit('openLocal', detail.item.localSkillId, detail.item.localSkillState === 'needs_review' ? 'needs_review' : 'in_use')"
      >
        {{ copy.detail.openLocal }}
      </Button>
      <Button
        v-else-if="detail?.item.installationStatus === 'installable'"
        variant="primary"
        @click="emit('install', detail.item.id)"
      >
        {{ copy.detail.install }}
      </Button>
    </footer>
  </section>

  <AppDialog v-else :open="open" :title="title" :description="detail?.item.description" :close-label="copy.detail.close" size="lg" content-class="p-0" @update:open="!$event && emit('close')">
    <div v-if="detailQuery.isPending.value" class="grid min-h-[360px] place-items-center" role="status" :aria-label="copy.detail.loading">
      <div class="grid justify-items-center gap-3 text-sm text-[var(--muted)]"><RefreshCw class="size-5 animate-spin" aria-hidden="true" />{{ copy.detail.loading }}</div>
    </div>

    <div v-else-if="detailQuery.isError.value" class="grid min-h-[360px] place-items-center px-5 text-center">
      <div class="grid justify-items-center gap-3"><h3 class="text-base text-[var(--ink)]">{{ copy.detail.unavailable }}</h3><Button @click="detailQuery.refetch()">{{ copy.states.retry }}</Button></div>
    </div>

    <div v-else-if="detail" class="grid min-h-0 grid-cols-[minmax(0,1fr)_340px] max-[760px]:grid-cols-1">
      <main class="min-w-0 border-r border-[var(--border)] px-[26px] pt-[22px] pb-8 max-[760px]:border-r-0 max-[760px]:border-b max-[760px]:p-[18px]">
        <div class="flex flex-wrap items-center gap-2"><h3 class="text-[13px] font-[740] text-[var(--ink)]">{{ copy.detail.skillDocument }}</h3><Badge variant="success">{{ copy.detail.sourceVerified }}</Badge></div>
        <p class="mt-2.5 mb-5 text-sm leading-[1.6] text-[var(--muted)]">{{ copy.detail.documentIntro }}</p>
        <pre class="max-h-[540px] overflow-auto whitespace-pre-wrap break-words rounded-[var(--radius-md)] border border-[var(--border)] bg-[color-mix(in_srgb,var(--bg)_54%,var(--panel-2))] p-[22px] font-[var(--font-mono)] text-xs leading-[1.65] text-[var(--muted)]">{{ detail.resolved.document }}</pre>
      </main>

      <aside class="grid content-start gap-[22px] p-[22px] max-[760px]:p-[18px]">
        <section>
          <h3 class="text-[13px] font-[740] text-[var(--ink)]">{{ copy.detail.sourceInfo }}</h3>
          <div class="mt-3 grid gap-2">
            <a class="inline-flex min-h-10 items-center justify-between gap-3 rounded-[var(--radius-sm)] border border-[var(--border)] px-3 text-xs font-[650] text-[var(--ink)] hover:border-[var(--border-strong)]" :href="detail.resolved.repositoryUrl" target="_blank" rel="noreferrer">{{ copy.detail.github }}<ExternalLink class="size-3.5" aria-hidden="true" /></a>
            <a class="inline-flex min-h-10 items-center justify-between gap-3 rounded-[var(--radius-sm)] border border-[var(--border)] px-3 text-xs font-[650] text-[var(--ink)] hover:border-[var(--border-strong)]" :href="detail.resolved.sourceUrl" target="_blank" rel="noreferrer">{{ copy.detail.immutableSource }}<ExternalLink class="size-3.5" aria-hidden="true" /></a>
            <a class="inline-flex min-h-10 items-center justify-between gap-3 rounded-[var(--radius-sm)] border border-[var(--border)] px-3 text-xs font-[650] text-[var(--ink)] hover:border-[var(--border-strong)]" :href="detail.item.catalogUrl" target="_blank" rel="noreferrer">{{ copy.detail.catalog }}<ExternalLink class="size-3.5" aria-hidden="true" /></a>
          </div>
        </section>

        <section>
          <h3 class="text-[13px] font-[740] text-[var(--ink)]">{{ copy.detail.immutableEvidence }}</h3>
          <dl class="mt-2.5 grid gap-2 text-xs [&>div]:grid [&>div]:gap-1 [&>div]:border-b [&>div]:border-[var(--border)] [&>div]:pb-2 [&>div:last-child]:border-b-0 [&_dd]:break-all [&_dd]:font-[var(--font-mono)] [&_dd]:text-[var(--ink)] [&_dt]:text-[var(--muted)]">
            <div><dt>{{ copy.detail.repository }}</dt><dd>{{ detail.resolved.repository }}</dd></div>
            <div><dt>{{ copy.detail.path }}</dt><dd>{{ detail.resolved.sourcePath }}</dd></div>
            <div><dt>{{ copy.detail.revision }}</dt><dd>{{ detail.resolved.revision }}</dd></div>
            <div><dt>{{ copy.detail.contentHash }}</dt><dd>{{ detail.resolved.contentHash }}</dd></div>
            <div><dt>{{ copy.detail.files }}</dt><dd>{{ copy.detail.fileCount(detail.resolved.files.length) }}</dd></div>
            <div><dt>{{ copy.detail.size }}</dt><dd>{{ formatBytes(detail.resolved.totalBytes) }}</dd></div>
          </dl>
        </section>
      </aside>
    </div>

    <template #footer>
      <Button @click="emit('close')">{{ copy.detail.close }}</Button>
      <Button
        v-if="detail?.item.installationStatus === 'installed' && detail.item.localSkillId"
        variant="primary"
        @click="emit('openLocal', detail.item.localSkillId, detail.item.localSkillState === 'needs_review' ? 'needs_review' : 'in_use')"
      >
        {{ copy.detail.openLocal }}
      </Button>
      <Button
        v-else-if="detail?.item.installationStatus === 'installable'"
        variant="primary"
        @click="emit('install', detail.item.id)"
      >
        {{ copy.detail.install }}
      </Button>
    </template>
  </AppDialog>
</template>
