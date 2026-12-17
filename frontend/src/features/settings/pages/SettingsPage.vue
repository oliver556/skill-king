<script setup lang="ts">
import { computed, shallowRef, watch } from "vue";
import { useRoute, useRouter } from "vue-router";
import {
  ArrowLeft,
  CheckCircle2,
  Cpu,
  HardDrive,
  Info,
  Package,
  Settings2,
  ShieldCheck,
  Terminal,
} from "lucide-vue-next";

import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { SearchField } from "@/components/ui/search-field";
import { Select, type SelectOption } from "@/components/ui/select";
import { useToolsCopy } from "@/features/tools/i18n";
import { useUpdateToolSettingsMutation } from "@/features/tools/mutations";
import { useToolSettingsQuery } from "@/features/tools/queries";
import type { ToolRegistryMode } from "@/features/tools/types";
import { useSettingsCopy } from "../i18n";

type SectionId = "general" | "tool-sources" | "storage" | "about";

const route = useRoute();
const router = useRouter();
const copy = useSettingsCopy();
const toolsCopy = useToolsCopy();

const settingsQuery = useToolSettingsQuery();
const updateMutation = useUpdateToolSettingsMutation();

const search = shallowRef("");
const activeSection = shallowRef<SectionId>(
  route.query.section === "tool-sources"
    ? "tool-sources"
    : route.query.section === "storage"
      ? "storage"
      : route.query.section === "about"
        ? "about"
        : "tool-sources",
);

const mode = shallowRef<ToolRegistryMode>("official");
const customRegistry = shallowRef("");
const fallbackToOfficial = shallowRef(true);
const saveMessage = shallowRef("");
const saveError = shallowRef("");

const registryModeOptions = computed<readonly SelectOption[]>(() => [
  { value: "official", label: toolsCopy.value.settings.modes.official },
  { value: "system", label: toolsCopy.value.settings.modes.system },
  { value: "custom", label: toolsCopy.value.settings.modes.custom },
]);

watch(
  () => settingsQuery.data.value,
  (data) => {
    if (!data) return;
    mode.value = data.npmRegistryMode;
    customRegistry.value = data.customNpmRegistry ?? "";
    fallbackToOfficial.value = data.fallbackToOfficial;
  },
  { immediate: true },
);

const navGroups = computed(() => [
  {
    title: copy.value.groups.preferences,
    items: [
      { id: "general" as const, label: copy.value.sections.general, icon: Settings2, keywords: "general language update backup 通用 语言 更新 备份" },
    ],
  },
  {
    title: copy.value.groups.toolsAndAssets,
    items: [
      { id: "tool-sources" as const, label: copy.value.sections.toolSources, icon: Package, keywords: "npm registry mirror official npmmirror codex claude 更新源 镜像 官方源" },
      { id: "storage" as const, label: copy.value.sections.storage, icon: HardDrive, keywords: "storage path shared plugin backup 存储 路径 共享库存 备份" },
    ],
  },
  {
    title: copy.value.groups.system,
    items: [
      { id: "about" as const, label: copy.value.sections.about, icon: Info, keywords: "about core version 关于 版本 引擎" },
    ],
  },
]);

const filteredNavGroups = computed(() => {
  const q = search.value.trim().toLowerCase();
  if (!q) return navGroups.value;
  return navGroups.value
    .map((group) => ({
      ...group,
      items: group.items.filter((item) => item.label.toLowerCase().includes(q) || item.keywords.toLowerCase().includes(q)),
    }))
    .filter((group) => group.items.length > 0);
});

const activeSectionTitle = computed(() => {
  for (const g of navGroups.value) {
    const found = g.items.find((i) => i.id === activeSection.value);
    if (found) return found.label;
  }
  return copy.value.title;
});

const effectivePreview = computed(() => {
  const official = settingsQuery.data.value?.officialNpmRegistry ?? "https://registry.npmjs.org/";
  if (mode.value === "custom") return customRegistry.value.trim() || toolsCopy.value.settings.customUrlPlaceholder;
  if (mode.value === "system") return settingsQuery.data.value?.systemNpmRegistry || official;
  return official;
});

async function saveToolSources() {
  saveMessage.value = "";
  saveError.value = "";
  try {
    await updateMutation.mutateAsync({
      npmRegistryMode: mode.value,
      customNpmRegistry: customRegistry.value.trim(),
      fallbackToOfficial: fallbackToOfficial.value,
    });
    saveMessage.value = copy.value.saved;
  } catch (err) {
    saveError.value = err instanceof Error ? err.message : String(err);
  }
}
</script>

<template>
  <div class="mx-auto grid min-h-[calc(100dvh-130px)] grid-cols-[230px_minmax(0,1fr)] overflow-hidden rounded-[var(--radius-lg)] border border-[var(--border)] bg-[var(--panel)] max-[820px]:grid-cols-1">
    <!-- Left Settings Sidebar (Orca style) -->
    <aside class="flex flex-col border-r border-[var(--border)] bg-[color-mix(in_srgb,var(--panel-2)_55%,transparent)] p-3 max-[820px]:border-r-0 max-[820px]:border-b">
      <Button
        variant="ghost"
        size="sm"
        class="mb-2.5 w-full justify-start border-transparent bg-transparent text-xs font-medium text-[var(--muted)] hover:translate-y-0 hover:bg-[var(--panel)] hover:text-[var(--ink)]"
        @click="router.push('/overview')"
      >
        <ArrowLeft class="size-3.5" aria-hidden="true" />
        <span>{{ copy.backToApp }}</span>
      </Button>

      <div class="mb-4">
        <SearchField v-model="search" :placeholder="copy.searchPlaceholder" :label="copy.searchPlaceholder" />
      </div>

      <nav class="grid gap-4">
        <div v-for="group in filteredNavGroups" :key="group.title" class="grid gap-1">
          <div class="px-2.5 text-[11px] font-semibold text-[var(--subtle)]">{{ group.title }}</div>
          <Button
            v-for="item in group.items"
            :key="item.id"
            variant="ghost"
            size="sm"
            class="w-full justify-start gap-2.5 border-transparent bg-transparent px-2.5 text-[13px] font-normal hover:translate-y-0"
            :class="activeSection === item.id ? 'border-[var(--border)] bg-[var(--panel-3)] font-semibold text-[var(--ink)]' : 'text-[var(--muted)] hover:bg-[var(--panel)] hover:text-[var(--ink)]'"
            @click="activeSection = item.id"
          >
            <component :is="item.icon" class="size-4 shrink-0" aria-hidden="true" />
            <span>{{ item.label }}</span>
          </Button>
        </div>
      </nav>
    </aside>

    <!-- Right Settings Content -->
    <div class="flex min-w-0 flex-col">
      <div class="flex items-center justify-between border-b border-[var(--border)] px-6 py-3 text-xs text-[var(--muted)]">
        <div class="flex items-center gap-2">
          <span>{{ copy.title }}</span>
          <span class="text-[var(--subtle)]">/</span>
          <strong class="font-medium text-[var(--ink)]">{{ activeSectionTitle }}</strong>
        </div>
      </div>

      <div class="mx-auto grid w-full max-w-[760px] gap-6 p-7 max-[680px]:p-4">
        <h1 class="text-2xl font-[760] tracking-[-.02em] text-[var(--ink)]">{{ activeSectionTitle }}</h1>

        <!-- Tool Update Sources -->
        <template v-if="activeSection === 'tool-sources'">
          <section class="grid gap-2.5">
            <h2 class="text-xs font-semibold text-[var(--muted)]">{{ toolsCopy.settings.modeLabel }}</h2>
            <div class="divide-y divide-[var(--border)] overflow-hidden rounded-[var(--radius-md)] border border-[var(--border)] bg-[color-mix(in_srgb,var(--panel-2)_45%,transparent)]">
              <div class="flex flex-wrap items-center justify-between gap-4 p-4">
                <div class="flex items-center gap-3">
                  <div class="grid size-9 place-items-center rounded-[8px] border border-[var(--border)] bg-[var(--panel)] text-[var(--muted)]"><Package class="size-4" /></div>
                  <div>
                    <div class="text-sm font-semibold text-[var(--ink)]">{{ toolsCopy.settings.modeLabel }}</div>
                    <div class="mt-0.5 text-xs text-[var(--muted)]">{{ toolsCopy.settings.description }}</div>
                  </div>
                </div>
                <Select
                  v-model="mode"
                  class="min-h-[38px] w-fit min-w-[210px]"
                  :options="registryModeOptions"
                />
              </div>

              <div v-if="mode === 'custom'" class="grid gap-2 p-4">
                <label class="text-xs font-medium text-[var(--muted)]">{{ toolsCopy.settings.customUrlLabel }}</label>
                <div class="flex flex-wrap gap-2">
                  <Input
                    v-model="customRegistry"
                    type="url"
                    :placeholder="toolsCopy.settings.customUrlPlaceholder"
                    class="min-w-[240px] flex-1 font-[var(--font-mono)] text-xs"
                  />
                  <Button type="button" size="sm" @click="customRegistry = 'https://registry.npmmirror.com/'">
                    {{ toolsCopy.settings.useNpmMirror }}
                  </Button>
                </div>
              </div>

              <label class="flex items-center justify-between gap-4 p-4" :class="mode === 'official' ? 'opacity-60' : 'cursor-pointer'">
                <div class="flex items-center gap-3">
                  <div class="grid size-9 place-items-center rounded-[8px] border border-[var(--border)] bg-[var(--panel)] text-[var(--muted)]"><ShieldCheck class="size-4" /></div>
                  <div>
                    <div class="text-sm font-semibold text-[var(--ink)]">{{ toolsCopy.settings.fallbackLabel }}</div>
                    <div class="mt-0.5 text-xs text-[var(--muted)]">{{ toolsCopy.settings.hint }}</div>
                  </div>
                </div>
                <input v-model="fallbackToOfficial" type="checkbox" :disabled="mode === 'official'" class="size-4 accent-[var(--accent)]" />
              </label>
            </div>
          </section>

          <section class="grid gap-2.5">
            <h2 class="text-xs font-semibold text-[var(--muted)]">{{ copy.diagnosticsGroup }}</h2>
            <div class="divide-y divide-[var(--border)] overflow-hidden rounded-[var(--radius-md)] border border-[var(--border)] bg-[color-mix(in_srgb,var(--panel-2)_45%,transparent)]">
              <div class="flex flex-wrap items-center justify-between gap-3 p-4">
                <div class="flex items-center gap-3">
                  <div class="grid size-9 place-items-center rounded-[8px] border border-[var(--border)] bg-[var(--panel)] text-[var(--muted)]"><CheckCircle2 class="size-4" /></div>
                  <div>
                    <div class="text-sm font-semibold text-[var(--ink)]">{{ toolsCopy.settings.effectiveLabel }}</div>
                    <code class="mt-0.5 block font-[var(--font-mono)] text-xs text-[var(--muted)]">{{ effectivePreview }}</code>
                  </div>
                </div>
                <Badge :variant="mode === 'official' ? 'success' : 'warning'">{{ toolsCopy.settings.shortModes[mode] }}</Badge>
              </div>
              <div class="flex flex-wrap items-center justify-between gap-3 p-4">
                <div class="flex items-center gap-3">
                  <div class="grid size-9 place-items-center rounded-[8px] border border-[var(--border)] bg-[var(--panel)] text-[var(--muted)]"><Terminal class="size-4" /></div>
                  <div>
                    <div class="text-sm font-semibold text-[var(--ink)]">{{ toolsCopy.settings.systemLabel }}</div>
                    <code class="mt-0.5 block font-[var(--font-mono)] text-xs text-[var(--muted)]">{{ settingsQuery.data.value?.systemNpmRegistry || '-' }}</code>
                  </div>
                </div>
                <Button type="button" size="sm" @click="settingsQuery.refetch()">{{ copy.refresh }}</Button>
              </div>
            </div>
          </section>

          <div class="flex items-center justify-between gap-3">
            <span v-if="saveError" class="text-xs text-[var(--destructive)]">{{ saveError }}</span>
            <span v-else-if="saveMessage" class="text-xs text-[var(--accent-2)]">{{ saveMessage }}</span>
            <span v-else></span>
            <Button
              type="button"
              variant="primary"
              :disabled="updateMutation.isPending.value || (mode === 'custom' && !customRegistry.trim())"
              @click="saveToolSources"
            >
              {{ updateMutation.isPending.value ? toolsCopy.settings.saving : toolsCopy.settings.save }}
            </Button>
          </div>
        </template>

        <!-- General -->
        <template v-else-if="activeSection === 'general'">
          <section class="grid gap-2.5">
            <h2 class="text-xs font-semibold text-[var(--muted)]">{{ copy.safetyGroup }}</h2>
            <div class="divide-y divide-[var(--border)] overflow-hidden rounded-[var(--radius-md)] border border-[var(--border)] bg-[color-mix(in_srgb,var(--panel-2)_45%,transparent)]">
              <div class="flex items-center justify-between gap-4 p-4">
                <div class="flex items-center gap-3">
                  <div class="grid size-9 place-items-center rounded-[8px] border border-[var(--border)] bg-[var(--panel)] text-[var(--muted)]"><ShieldCheck class="size-4" /></div>
                  <div>
                    <div class="text-sm font-semibold text-[var(--ink)]">{{ copy.updatesTitle }}</div>
                    <div class="mt-0.5 text-xs text-[var(--muted)]">{{ copy.updatesCopy }}</div>
                  </div>
                </div>
                <Badge>{{ copy.manual }}</Badge>
              </div>
            </div>
          </section>
        </template>

        <!-- Storage -->
        <template v-else-if="activeSection === 'storage'">
          <section class="grid gap-2.5">
            <h2 class="text-xs font-semibold text-[var(--muted)]">{{ copy.localStorage }}</h2>
            <div class="divide-y divide-[var(--border)] overflow-hidden rounded-[var(--radius-md)] border border-[var(--border)] bg-[color-mix(in_srgb,var(--panel-2)_45%,transparent)]">
              <div class="flex flex-wrap items-center justify-between gap-3 p-4">
                <div>
                  <div class="text-sm font-semibold text-[var(--ink)]">{{ copy.sharedStoreTitle }}</div>
                  <div class="mt-0.5 text-xs text-[var(--muted)]">{{ copy.sharedStoreCopy }}</div>
                </div>
                <code class="font-[var(--font-mono)] text-xs text-[var(--muted)]">~/Library/Application Support/skill-king/shared</code>
              </div>
              <div class="flex flex-wrap items-center justify-between gap-3 p-4">
                <div>
                  <div class="text-sm font-semibold text-[var(--ink)]">{{ copy.pluginPackagesTitle }}</div>
                  <div class="mt-0.5 text-xs text-[var(--muted)]">{{ copy.pluginPackagesCopy }}</div>
                </div>
                <code class="font-[var(--font-mono)] text-xs text-[var(--muted)]">~/Library/Application Support/skill-king/plugins/packages</code>
              </div>
              <div class="flex flex-wrap items-center justify-between gap-3 p-4">
                <div>
                  <div class="text-sm font-semibold text-[var(--ink)]">{{ copy.pluginOwnershipTitle }}</div>
                  <div class="mt-0.5 text-xs text-[var(--muted)]">{{ copy.pluginOwnershipCopy }}</div>
                </div>
                <code class="font-[var(--font-mono)] text-xs text-[var(--muted)]">~/Library/Application Support/skill-king/plugins/installations</code>
              </div>
            </div>
          </section>
        </template>

        <!-- About -->
        <template v-else>
          <section class="grid gap-2.5">
            <h2 class="text-xs font-semibold text-[var(--muted)]">{{ copy.sections.about }}</h2>
            <div class="overflow-hidden rounded-[var(--radius-md)] border border-[var(--border)] bg-[color-mix(in_srgb,var(--panel-2)_45%,transparent)] p-4">
              <div class="flex items-center gap-3">
                <div class="grid size-9 place-items-center rounded-[8px] border border-[var(--border)] bg-[var(--panel)] text-[var(--muted)]"><Cpu class="size-4" /></div>
                <div>
                  <div class="text-sm font-semibold text-[var(--ink)]">Skill King</div>
                  <div class="mt-0.5 text-xs text-[var(--muted)]">{{ copy.description }}</div>
                </div>
              </div>
            </div>
          </section>
        </template>
      </div>
    </div>
  </div>
</template>
