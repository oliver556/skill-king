<script setup lang="ts">
import { computed } from "vue";
import { RouterLink, useRoute, useRouter } from "vue-router";
import { Command, Menu } from "lucide-vue-next";

import { Button } from "@/components/ui/button";
import { useCommonCopy, useGlossary } from "@/i18n";

import { useShellCopy } from "./i18n";

const emit = defineEmits<{
  openMobileNav: [];
}>();

interface BreadcrumbItem {
  label: string;
  to?: string;
}

const route = useRoute();
const router = useRouter();
const copy = useShellCopy();
const common = useCommonCopy();
const glossary = useGlossary();

const assetKind = computed(() => {
  if (route.query.kind === "slash-commands" || route.query.kind === "mcp") return route.query.kind;
  return "skills";
});
const showImportFolder = computed(() => route.path === "/assets" && assetKind.value === "skills");

const title = computed(() => {
  if (route.path === "/assets") {
    if (assetKind.value === "slash-commands") return copy.value.routeTitles.slashCommands;
    if (assetKind.value === "mcp") return copy.value.routeTitles.mcp;
    return copy.value.routeTitles.localSkills;
  }
  if (route.path === "/tools") return copy.value.routeTitles.tools;
  if (route.path === "/logs") return copy.value.routeTitles.logs;
  if (route.path.startsWith("/plugins")) return copy.value.routeTitles.plugins;
  if (route.path === "/marketplace") return copy.value.routeTitles.marketplace;
  if (route.path === "/settings") return copy.value.routeTitles.settings;
  return copy.value.routeTitles.overview;
});

const breadcrumbs = computed<readonly BreadcrumbItem[]>(() => {
  const root = { label: glossary.value.product, to: "/overview" };
  if (route.path.startsWith("/plugins/")) {
    return [root, { label: copy.value.routeTitles.plugins, to: "/plugins" }, { label: String(route.params.id) }];
  }
  return [root, { label: title.value }];
});

function openImportDialog() {
  void router.push({ path: "/assets", query: { kind: "skills", state: "in-use", dialog: "import" } });
}
</script>

<template>
  <header class="sticky top-0 z-10 grid min-h-[72px] grid-cols-[minmax(0,1fr)_auto] items-center gap-[18px] border-b border-[var(--border)] bg-[color-mix(in_srgb,var(--bg)_82%,transparent)] px-8 backdrop-blur-[18px] max-[680px]:grid-cols-[auto_minmax(0,1fr)_auto] max-[680px]:gap-2.5 max-[680px]:min-h-[58px] max-[680px]:px-3">
    <Button size="icon" class="hidden text-[var(--muted)] max-[680px]:grid" :aria-label="copy.openNavigation" @click="emit('openMobileNav')"><Menu class="size-4" aria-hidden="true" /></Button>
    <nav class="flex min-w-0 items-center gap-2 overflow-hidden whitespace-nowrap text-[13px] text-[var(--muted)]" aria-label="Breadcrumb">
      <template v-for="(item, index) in breadcrumbs" :key="`${item.label}-${index}`">
        <RouterLink v-if="item.to" class="hover:text-[var(--ink)] hover:underline hover:underline-offset-4 max-[680px]:first:hidden" :to="item.to">{{ item.label }}</RouterLink>
        <strong v-else class="overflow-hidden text-ellipsis font-[650] text-[var(--ink)]">{{ item.label }}</strong>
        <span v-if="index < breadcrumbs.length - 1" class="text-[var(--subtle)] max-[680px]:first-of-type:hidden" aria-hidden="true">/</span>
      </template>
    </nav>
    <div class="flex flex-wrap items-center gap-2.5 max-[680px]:[&_[data-slot=button][data-variant=primary]]:hidden">
      <Button size="icon" class="text-[var(--muted)]" :aria-label="copy.commandMenu"><Command class="size-4" aria-hidden="true" /></Button>
      <Button v-if="showImportFolder" variant="primary" @click="openImportDialog">{{ common.actions.importFolder }}</Button>
    </div>
  </header>
</template>
