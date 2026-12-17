<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, shallowRef, watch } from "vue";
import { useRoute, useRouter } from "vue-router";
import {
  ArrowLeft,
  CheckCircle2,
  ClipboardCopy,
  Cpu,
  Globe,
  HardDrive,
  Info,
  Package,
  Palette,
  RefreshCw,
  Settings2,
  ShieldCheck,
  Stethoscope,
  Terminal,
  Wrench,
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
import { useLocale, type Locale } from "@/i18n";
import DoctorPanel from "../components/DoctorPanel.vue";
import { useSettingsCopy } from "../i18n";
import { useRunDoctorMutation, useUpdateSettingsMutation } from "../mutations";
import { useAppSettingsQuery, useDoctorQuery, useHealthQuery } from "../queries";
import type { AppLocale, AppTheme, HarnessKind } from "../types";

type SectionId = "general" | "tools-registry" | "doctor" | "storage" | "about";

interface EditableHarness {
  id: HarnessKind;
  label: string;
  enabled: boolean;
  customPath: string;
  defaultPath: string;
}

const route = useRoute();
const router = useRouter();
const copy = useSettingsCopy();
const toolsCopy = useToolsCopy();
const { locale, setLocale } = useLocale();

const appSettingsQuery = useAppSettingsQuery();
const toolSettingsQuery = useToolSettingsQuery();
const doctorQuery = useDoctorQuery();
const healthQuery = useHealthQuery();

const updateSettingsMutation = useUpdateSettingsMutation();
const updateToolSettingsMutation = useUpdateToolSettingsMutation();
const runDoctorMutation = useRunDoctorMutation();

function resolveInitialSection(raw: unknown): SectionId {
  switch (raw) {
    case "general":
      return "general";
    case "tools-registry":
    case "tool-sources":
      return "tools-registry";
    case "doctor":
      return "doctor";
    case "storage":
      return "storage";
    case "about":
      return "about";
    default:
      return "general";
  }
}

const search = shallowRef("");
const activeSection = shallowRef<SectionId>(resolveInitialSection(route.query.section));

// General section state
const selectedLocale = shallowRef<AppLocale>(locale.value);
const theme = shallowRef<AppTheme>("system");
const autoCheckUpdates = shallowRef(true);
const scanOnStartup = shallowRef(true);
const openBrowserOnStart = shallowRef(true);
const generalMessage = shallowRef("");
const generalError = shallowRef("");

// Tool registry section state
const mode = shallowRef<ToolRegistryMode>("official");
const customRegistry = shallowRef("");
const fallbackToOfficial = shallowRef(true);
const registryMessage = shallowRef("");
const registryError = shallowRef("");

// Harnesses section state
const editableHarnesses = ref<EditableHarness[]>([]);
const harnessesMessage = shallowRef("");
const harnessesError = shallowRef("");

// Backup policy state
const retentionDays = shallowRef("30");
const maxBackups = shallowRef("50");
const backupMessage = shallowRef("");
const backupError = shallowRef("");
const copiedPathKey = shallowRef("");

const languageOptions = computed<readonly SelectOption[]>(() => [
  { value: "zh-CN", label: "中文 (简体)" },
  { value: "en", label: "English" },
]);

const themeOptions = computed<readonly SelectOption[]>(() => [
  { value: "system", label: copy.value.general.themes.system },
  { value: "light", label: copy.value.general.themes.light },
  { value: "dark", label: copy.value.general.themes.dark },
]);

const registryModeOptions = computed<readonly SelectOption[]>(() => [
  { value: "official", label: toolsCopy.value.settings.modes.official },
  { value: "system", label: toolsCopy.value.settings.modes.system },
  { value: "custom", label: toolsCopy.value.settings.modes.custom },
]);

watch(
  () => route.query.section,
  (section) => {
    if (section) {
      activeSection.value = resolveInitialSection(section);
    }
  },
);

watch(
  () => appSettingsQuery.data.value,
  (data) => {
    if (!data) return;
    selectedLocale.value = data.general.locale;
    theme.value = data.general.theme;
    autoCheckUpdates.value = data.general.autoCheckUpdates;
    scanOnStartup.value = data.general.scanOnStartup;
    openBrowserOnStart.value = data.general.openBrowserOnStart;

    retentionDays.value = String(data.backup.retentionDays);
    maxBackups.value = String(data.backup.maxBackups);

    editableHarnesses.value = data.harnesses.map((item) => ({
      id: item.id,
      label: item.label,
      enabled: item.enabled,
      customPath: item.customPath ?? "",
      defaultPath: item.defaultPath,
    }));

    if (data.tools && !toolSettingsQuery.data.value) {
      mode.value = data.tools.npmRegistryMode;
      customRegistry.value = data.tools.customNpmRegistry ?? "";
      fallbackToOfficial.value = data.tools.fallbackToOfficial;
    }
  },
  { immediate: true },
);

watch(
  () => toolSettingsQuery.data.value,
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
      {
        id: "general" as const,
        label: copy.value.sections.general,
        icon: Settings2,
        keywords: "general language theme locale update startup scan 通用 语言 主题 外观 启动 扫描",
      },
    ],
  },
  {
    title: copy.value.groups.toolsAndAssets,
    items: [
      {
        id: "tools-registry" as const,
        label: copy.value.sections.toolsRegistry,
        icon: Package,
        keywords: "npm registry mirror official npmmirror codex claude cursor opencode openclaw antigravity harness 工具 更新源 镜像 开关 路径",
      },
      {
        id: "doctor" as const,
        label: copy.value.sections.doctor,
        icon: Stethoscope,
        keywords: "doctor diagnostics health permission path sqlite backup harness 环境 诊断 权限 检测 修复",
      },
      {
        id: "storage" as const,
        label: copy.value.sections.storage,
        icon: HardDrive,
        keywords: "storage path shared plugin backup retention sqlite manifest 存储 路径 共享库存 备份 保留",
      },
    ],
  },
  {
    title: copy.value.groups.system,
    items: [
      {
        id: "about" as const,
        label: copy.value.sections.about,
        icon: Info,
        keywords: "about engine core version api health 关于 版本 引擎 健康",
      },
    ],
  },
]);

const filteredNavGroups = computed(() => {
  const q = search.value.trim().toLowerCase();
  if (!q) return navGroups.value;
  return navGroups.value
    .map((group) => ({
      ...group,
      items: group.items.filter(
        (item) => item.label.toLowerCase().includes(q) || item.keywords.toLowerCase().includes(q),
      ),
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

const effectiveToolSettings = computed(() => toolSettingsQuery.data.value ?? appSettingsQuery.data.value?.tools);

const effectivePreview = computed(() => {
  const official = effectiveToolSettings.value?.officialNpmRegistry ?? "https://registry.npmjs.org/";
  if (mode.value === "custom") return customRegistry.value.trim() || toolsCopy.value.settings.customUrlPlaceholder;
  if (mode.value === "system") return effectiveToolSettings.value?.systemNpmRegistry || official;
  return official;
});

const storageRows = computed(() => {
  const storage = appSettingsQuery.data.value?.storage;
  const items = copy.value.storage.items;
  if (!storage) return [];
  return [
    { key: "sharedSkillsDir", title: items.sharedSkillsDir.title, copy: items.sharedSkillsDir.copy, path: storage.sharedSkillsDir },
    { key: "pluginPackagesDir", title: items.pluginPackagesDir.title, copy: items.pluginPackagesDir.copy, path: storage.pluginPackagesDir },
    { key: "pluginInstallationsDir", title: items.pluginInstallationsDir.title, copy: items.pluginInstallationsDir.copy, path: storage.pluginInstallationsDir },
    { key: "manifestDir", title: items.manifestDir.title, copy: items.manifestDir.copy, path: storage.manifestDir },
    { key: "backupDir", title: items.backupDir.title, copy: items.backupDir.copy, path: storage.backupDir },
    { key: "databaseFile", title: items.databaseFile.title, copy: items.databaseFile.copy, path: storage.databaseFile },
    { key: "marketplaceCacheDir", title: items.marketplaceCacheDir.title, copy: items.marketplaceCacheDir.copy, path: storage.marketplaceCacheDir },
    { key: "logFile", title: items.logFile.title, copy: items.logFile.copy, path: storage.logFile },
    { key: "settingsFile", title: items.settingsFile.title, copy: items.settingsFile.copy, path: storage.settingsFile },
  ];
});

const doctorErrorMessage = computed(() => {
  const err = runDoctorMutation.error.value ?? doctorQuery.error.value;
  if (!err) return "";
  return err instanceof Error ? err.message : String(err);
});

const doctorBadgeCount = computed(() => {
  const summary = doctorQuery.data.value?.summary;
  if (!summary) return 0;
  return summary.errors + summary.warnings;
});

function selectSection(id: SectionId) {
  activeSection.value = id;
}

async function saveGeneralSettings() {
  generalMessage.value = "";
  generalError.value = "";
  try {
    setLocale(selectedLocale.value as Locale);
    await updateSettingsMutation.mutateAsync({
      general: {
        locale: selectedLocale.value,
        theme: theme.value,
        autoCheckUpdates: autoCheckUpdates.value,
        scanOnStartup: scanOnStartup.value,
        openBrowserOnStart: openBrowserOnStart.value,
      },
    });
    generalMessage.value = copy.value.saved;
  } catch (err) {
    generalError.value = err instanceof Error ? err.message : String(err);
  }
}

async function saveToolSources() {
  registryMessage.value = "";
  registryError.value = "";
  try {
    await updateToolSettingsMutation.mutateAsync({
      npmRegistryMode: mode.value,
      customNpmRegistry: customRegistry.value.trim(),
      fallbackToOfficial: fallbackToOfficial.value,
    });
    registryMessage.value = copy.value.saved;
  } catch (err) {
    registryError.value = err instanceof Error ? err.message : String(err);
  }
}

async function saveHarnessSettings() {
  harnessesMessage.value = "";
  harnessesError.value = "";
  try {
    await updateSettingsMutation.mutateAsync({
      harnesses: editableHarnesses.value.map((item) => ({
        id: item.id,
        enabled: item.enabled,
        customPath: item.customPath.trim(),
      })),
    });
    harnessesMessage.value = copy.value.saved;
  } catch (err) {
    harnessesError.value = err instanceof Error ? err.message : String(err);
  }
}

async function saveBackupPolicy() {
  backupMessage.value = "";
  backupError.value = "";
  const days = Number.parseInt(retentionDays.value, 10);
  const maxCount = Number.parseInt(maxBackups.value, 10);
  try {
    await updateSettingsMutation.mutateAsync({
      backup: {
        retentionDays: days,
        maxBackups: maxCount,
      },
    });
    backupMessage.value = copy.value.saved;
  } catch (err) {
    backupError.value = err instanceof Error ? err.message : String(err);
  }
}

async function handleRerunDoctor() {
  await runDoctorMutation.mutateAsync();
}

async function copyPathValue(key: string, value: string) {
  try {
    await navigator.clipboard?.writeText(value);
    copiedPathKey.value = key;
    setTimeout(() => {
      if (copiedPathKey.value === key) copiedPathKey.value = "";
    }, 1800);
  } catch {
    // Clipboard unavailable
  }
}

function handleKeydown(event: KeyboardEvent) {
  if (event.key === "Escape" && (event.target as HTMLElement | null)?.tagName !== "INPUT") {
    void router.push("/overview");
  }
}

onMounted(() => {
  window.addEventListener("keydown", handleKeydown);
});

onBeforeUnmount(() => {
  window.removeEventListener("keydown", handleKeydown);
});
</script>

<template>
  <div class="mx-auto grid min-h-[calc(100dvh-130px)] grid-cols-[240px_minmax(0,1fr)] overflow-hidden rounded-[var(--radius-lg)] border border-[var(--border)] bg-[var(--panel)] max-[860px]:grid-cols-1">
    <!-- Left Settings Sidebar (Orca style) -->
    <aside class="flex flex-col border-r border-[var(--border)] bg-[color-mix(in_srgb,var(--panel-2)_55%,transparent)] p-3 max-[860px]:border-r-0 max-[860px]:border-b">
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

      <nav class="grid gap-4" :aria-label="copy.title">
        <div v-for="group in filteredNavGroups" :key="group.title" class="grid gap-1">
          <div class="px-2.5 text-[11px] font-semibold text-[var(--subtle)]">{{ group.title }}</div>
          <Button
            v-for="item in group.items"
            :key="item.id"
            variant="ghost"
            size="sm"
            :data-testid="`settings-nav-${item.id}`"
            class="w-full justify-between border-transparent bg-transparent px-2.5 text-[13px] font-normal hover:translate-y-0"
            :class="activeSection === item.id ? 'border-[var(--border)] bg-[var(--panel-3)] font-semibold text-[var(--ink)]' : 'text-[var(--muted)] hover:bg-[var(--panel)] hover:text-[var(--ink)]'"
            @click="selectSection(item.id)"
          >
            <span class="flex items-center gap-2.5 truncate">
              <component :is="item.icon" class="size-4 shrink-0" aria-hidden="true" />
              <span class="truncate">{{ item.label }}</span>
            </span>
            <Badge
              v-if="item.id === 'doctor' && doctorBadgeCount > 0"
              :variant="(doctorQuery.data.value?.summary.errors ?? 0) > 0 ? 'destructive' : 'warning'"
              class="min-h-5 px-1.5 text-[11px]"
            >
              {{ doctorBadgeCount }}
            </Badge>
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
        <Button type="button" size="sm" variant="ghost" @click="appSettingsQuery.refetch(); doctorQuery.refetch()">
          <RefreshCw class="size-3.5" aria-hidden="true" />
          <span>{{ copy.refresh }}</span>
        </Button>
      </div>

      <div class="mx-auto grid w-full max-w-[780px] gap-6 p-7 max-[680px]:p-4">
        <h1 class="text-2xl font-[760] tracking-[-.02em] text-[var(--ink)]">{{ activeSectionTitle }}</h1>

        <!-- 1. General -->
        <template v-if="activeSection === 'general'">
          <section class="grid gap-2.5">
            <h2 class="text-xs font-semibold text-[var(--muted)]">{{ copy.general.appearanceGroup }}</h2>
            <div class="divide-y divide-[var(--border)] overflow-hidden rounded-[var(--radius-md)] border border-[var(--border)] bg-[color-mix(in_srgb,var(--panel-2)_45%,transparent)]">
              <div class="flex flex-wrap items-center justify-between gap-4 p-4">
                <div class="flex items-center gap-3">
                  <div class="grid size-9 place-items-center rounded-[8px] border border-[var(--border)] bg-[var(--panel)] text-[var(--muted)]">
                    <Globe class="size-4" aria-hidden="true" />
                  </div>
                  <div>
                    <div class="text-sm font-semibold text-[var(--ink)]">{{ copy.general.languageLabel }}</div>
                    <div class="mt-0.5 text-xs text-[var(--muted)]">{{ copy.general.languageCopy }}</div>
                  </div>
                </div>
                <Select
                  v-model="selectedLocale"
                  :aria-label="copy.general.languageLabel"
                  class="min-h-[38px] w-fit min-w-[180px]"
                  :options="languageOptions"
                />
              </div>

              <div class="flex flex-wrap items-center justify-between gap-4 p-4">
                <div class="flex items-center gap-3">
                  <div class="grid size-9 place-items-center rounded-[8px] border border-[var(--border)] bg-[var(--panel)] text-[var(--muted)]">
                    <Palette class="size-4" aria-hidden="true" />
                  </div>
                  <div>
                    <div class="text-sm font-semibold text-[var(--ink)]">{{ copy.general.themeLabel }}</div>
                    <div class="mt-0.5 text-xs text-[var(--muted)]">{{ copy.general.themeCopy }}</div>
                  </div>
                </div>
                <Select
                  v-model="theme"
                  :aria-label="copy.general.themeLabel"
                  class="min-h-[38px] w-fit min-w-[180px]"
                  :options="themeOptions"
                />
              </div>
            </div>
          </section>

          <section class="grid gap-2.5">
            <h2 class="text-xs font-semibold text-[var(--muted)]">{{ copy.general.startupGroup }}</h2>
            <div class="divide-y divide-[var(--border)] overflow-hidden rounded-[var(--radius-md)] border border-[var(--border)] bg-[color-mix(in_srgb,var(--panel-2)_45%,transparent)]">
              <label class="flex cursor-pointer items-center justify-between gap-4 p-4">
                <div>
                  <div class="text-sm font-semibold text-[var(--ink)]">{{ copy.general.autoCheckUpdatesLabel }}</div>
                  <div class="mt-0.5 text-xs text-[var(--muted)]">{{ copy.general.autoCheckUpdatesCopy }}</div>
                </div>
                <input v-model="autoCheckUpdates" type="checkbox" class="size-4 accent-[var(--accent)]" />
              </label>

              <label class="flex cursor-pointer items-center justify-between gap-4 p-4">
                <div>
                  <div class="text-sm font-semibold text-[var(--ink)]">{{ copy.general.scanOnStartupLabel }}</div>
                  <div class="mt-0.5 text-xs text-[var(--muted)]">{{ copy.general.scanOnStartupCopy }}</div>
                </div>
                <input v-model="scanOnStartup" type="checkbox" class="size-4 accent-[var(--accent)]" />
              </label>

              <label class="flex cursor-pointer items-center justify-between gap-4 p-4">
                <div>
                  <div class="text-sm font-semibold text-[var(--ink)]">{{ copy.general.openBrowserLabel }}</div>
                  <div class="mt-0.5 text-xs text-[var(--muted)]">{{ copy.general.openBrowserCopy }}</div>
                </div>
                <input v-model="openBrowserOnStart" type="checkbox" class="size-4 accent-[var(--accent)]" />
              </label>
            </div>
          </section>

          <div class="flex items-center justify-between gap-3">
            <span v-if="generalError" role="alert" class="text-xs text-[var(--destructive)]">{{ generalError }}</span>
            <span v-else-if="generalMessage" class="text-xs text-[var(--accent-2)]">{{ generalMessage }}</span>
            <span v-else></span>
            <Button
              type="button"
              variant="primary"
              :disabled="updateSettingsMutation.isPending.value"
              @click="saveGeneralSettings"
            >
              {{ updateSettingsMutation.isPending.value ? copy.saving : copy.general.saveAction }}
            </Button>
          </div>
        </template>

        <!-- 2. Tools & Registry -->
        <template v-else-if="activeSection === 'tools-registry'">
          <section class="grid gap-2.5">
            <h2 class="text-xs font-semibold text-[var(--muted)]">{{ toolsCopy.settings.modeLabel }}</h2>
            <div class="divide-y divide-[var(--border)] overflow-hidden rounded-[var(--radius-md)] border border-[var(--border)] bg-[color-mix(in_srgb,var(--panel-2)_45%,transparent)]">
              <div class="flex flex-wrap items-center justify-between gap-4 p-4">
                <div class="flex items-center gap-3">
                  <div class="grid size-9 place-items-center rounded-[8px] border border-[var(--border)] bg-[var(--panel)] text-[var(--muted)]">
                    <Package class="size-4" aria-hidden="true" />
                  </div>
                  <div>
                    <div class="text-sm font-semibold text-[var(--ink)]">{{ toolsCopy.settings.modeLabel }}</div>
                    <div class="mt-0.5 text-xs text-[var(--muted)]">{{ toolsCopy.settings.description }}</div>
                  </div>
                </div>
                <Select
                  v-model="mode"
                  :aria-label="toolsCopy.settings.modeLabel"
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
                  <div class="grid size-9 place-items-center rounded-[8px] border border-[var(--border)] bg-[var(--panel)] text-[var(--muted)]">
                    <ShieldCheck class="size-4" aria-hidden="true" />
                  </div>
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
                  <div class="grid size-9 place-items-center rounded-[8px] border border-[var(--border)] bg-[var(--panel)] text-[var(--muted)]">
                    <CheckCircle2 class="size-4" aria-hidden="true" />
                  </div>
                  <div>
                    <div class="text-sm font-semibold text-[var(--ink)]">{{ toolsCopy.settings.effectiveLabel }}</div>
                    <code class="mt-0.5 block font-[var(--font-mono)] text-xs text-[var(--muted)]">{{ effectivePreview }}</code>
                  </div>
                </div>
                <Badge :variant="mode === 'official' ? 'success' : 'warning'">{{ toolsCopy.settings.shortModes[mode] }}</Badge>
              </div>
              <div class="flex flex-wrap items-center justify-between gap-3 p-4">
                <div class="flex items-center gap-3">
                  <div class="grid size-9 place-items-center rounded-[8px] border border-[var(--border)] bg-[var(--panel)] text-[var(--muted)]">
                    <Terminal class="size-4" aria-hidden="true" />
                  </div>
                  <div>
                    <div class="text-sm font-semibold text-[var(--ink)]">{{ toolsCopy.settings.systemLabel }}</div>
                    <code class="mt-0.5 block font-[var(--font-mono)] text-xs text-[var(--muted)]">{{ effectiveToolSettings?.systemNpmRegistry || '-' }}</code>
                  </div>
                </div>
                <Button type="button" size="sm" @click="toolSettingsQuery.refetch()">{{ copy.refresh }}</Button>
              </div>
            </div>
          </section>

          <div class="flex items-center justify-between gap-3">
            <span v-if="registryError" role="alert" class="text-xs text-[var(--destructive)]">{{ registryError }}</span>
            <span v-else-if="registryMessage" class="text-xs text-[var(--accent-2)]">{{ registryMessage }}</span>
            <span v-else></span>
            <Button
              type="button"
              variant="primary"
              :disabled="updateToolSettingsMutation.isPending.value || (mode === 'custom' && !customRegistry.trim())"
              @click="saveToolSources"
            >
              {{ updateToolSettingsMutation.isPending.value ? toolsCopy.settings.saving : toolsCopy.settings.save }}
            </Button>
          </div>

          <!-- Harness toggles & custom path overrides -->
          <section class="grid gap-2.5 pt-2">
            <div>
              <h2 class="text-xs font-semibold text-[var(--muted)]">{{ copy.harnesses.groupTitle }}</h2>
              <p class="mt-1 text-xs text-[var(--muted)]">{{ copy.harnesses.groupDescription }}</p>
            </div>
            <div class="divide-y divide-[var(--border)] overflow-hidden rounded-[var(--radius-md)] border border-[var(--border)] bg-[color-mix(in_srgb,var(--panel-2)_45%,transparent)]">
              <div v-for="item in editableHarnesses" :key="item.id" class="grid gap-2.5 p-4" :data-testid="`harness-setting-${item.id}`">
                <div class="flex flex-wrap items-center justify-between gap-3">
                  <div class="flex items-center gap-2.5">
                    <div class="grid size-8 place-items-center rounded-[8px] border border-[var(--border)] bg-[var(--panel)] text-[var(--muted)]">
                      <Wrench class="size-3.5" aria-hidden="true" />
                    </div>
                    <div>
                      <div class="text-sm font-semibold text-[var(--ink)]">{{ item.label }}</div>
                      <div class="text-xs text-[var(--muted)]">
                        {{ copy.harnesses.defaultPathLabel }}:
                        <code class="font-[var(--font-mono)]">{{ item.defaultPath }}</code>
                      </div>
                    </div>
                  </div>
                  <label class="flex cursor-pointer items-center gap-2 text-xs text-[var(--muted)]">
                    <span>{{ item.enabled ? copy.harnesses.enabled : copy.harnesses.disabled }}</span>
                    <input v-model="item.enabled" type="checkbox" :aria-label="item.label" class="size-4 accent-[var(--accent)]" />
                  </label>
                </div>

                <div class="flex flex-wrap items-center gap-2 pl-10">
                  <Input
                    v-model="item.customPath"
                    :aria-label="`${item.label} ${copy.harnesses.customPathLabel}`"
                    :placeholder="copy.harnesses.customPathPlaceholder"
                    class="min-w-[220px] flex-1 font-[var(--font-mono)] text-xs"
                  />
                  <Button
                    v-if="item.customPath"
                    type="button"
                    size="sm"
                    variant="ghost"
                    @click="item.customPath = ''"
                  >
                    {{ copy.clearPath }}
                  </Button>
                </div>
              </div>
            </div>

            <div class="flex items-center justify-between gap-3 pt-1">
              <span v-if="harnessesError" role="alert" class="text-xs text-[var(--destructive)]">{{ harnessesError }}</span>
              <span v-else-if="harnessesMessage" class="text-xs text-[var(--accent-2)]">{{ harnessesMessage }}</span>
              <span v-else></span>
              <Button
                type="button"
                variant="primary"
                :disabled="updateSettingsMutation.isPending.value || editableHarnesses.length === 0"
                @click="saveHarnessSettings"
              >
                {{ updateSettingsMutation.isPending.value ? copy.saving : copy.harnesses.saveAction }}
              </Button>
            </div>
          </section>
        </template>

        <!-- 3. Environment Doctor -->
        <template v-else-if="activeSection === 'doctor'">
          <DoctorPanel
            :report="doctorQuery.data.value"
            :loading="doctorQuery.isPending.value"
            :running="runDoctorMutation.isPending.value"
            :error-message="doctorErrorMessage"
            @rerun="handleRerunDoctor"
          />
        </template>

        <!-- 4. Storage & Backup -->
        <template v-else-if="activeSection === 'storage'">
          <section class="grid gap-2.5">
            <h2 class="text-xs font-semibold text-[var(--muted)]">{{ copy.storage.pathsTitle }}</h2>
            <div class="divide-y divide-[var(--border)] overflow-hidden rounded-[var(--radius-md)] border border-[var(--border)] bg-[color-mix(in_srgb,var(--panel-2)_45%,transparent)]">
              <div
                v-for="row in storageRows"
                :key="row.key"
                class="flex flex-wrap items-center justify-between gap-3 p-4"
              >
                <div class="min-w-0 flex-1">
                  <div class="text-sm font-semibold text-[var(--ink)]">{{ row.title }}</div>
                  <div class="mt-0.5 text-xs text-[var(--muted)]">{{ row.copy }}</div>
                  <code class="mt-1 block break-all font-[var(--font-mono)] text-xs text-[var(--ink)]">{{ row.path }}</code>
                </div>
                <Button type="button" size="sm" @click="copyPathValue(row.key, row.path)">
                  <ClipboardCopy class="size-3.5" aria-hidden="true" />
                  <span>{{ copiedPathKey === row.key ? copy.copied : copy.copyPath }}</span>
                </Button>
              </div>
            </div>
          </section>

          <section class="grid gap-2.5">
            <h2 class="text-xs font-semibold text-[var(--muted)]">{{ copy.storage.policyTitle }}</h2>
            <div class="divide-y divide-[var(--border)] overflow-hidden rounded-[var(--radius-md)] border border-[var(--border)] bg-[color-mix(in_srgb,var(--panel-2)_45%,transparent)]">
              <div class="flex items-center justify-between gap-4 p-4">
                <div>
                  <div class="text-sm font-semibold text-[var(--ink)]">{{ copy.storage.autoBackupTitle }}</div>
                  <div class="mt-0.5 text-xs text-[var(--muted)]">{{ copy.storage.autoBackupCopy }}</div>
                </div>
                <Badge variant="success">{{ copy.storage.alwaysOn }}</Badge>
              </div>

              <div class="flex items-center justify-between gap-4 p-4">
                <div>
                  <div class="text-sm font-semibold text-[var(--ink)]">{{ copy.storage.confirmBeforeApplyTitle }}</div>
                  <div class="mt-0.5 text-xs text-[var(--muted)]">{{ copy.storage.confirmBeforeApplyCopy }}</div>
                </div>
                <Badge variant="success">{{ copy.storage.alwaysOn }}</Badge>
              </div>

              <div class="flex flex-wrap items-center justify-between gap-4 p-4">
                <div>
                  <label for="retention-days-input" class="text-sm font-semibold text-[var(--ink)]">{{ copy.storage.retentionDaysLabel }}</label>
                  <div class="mt-0.5 text-xs text-[var(--muted)]">{{ copy.storage.retentionDaysCopy }}</div>
                </div>
                <Input
                  id="retention-days-input"
                  v-model="retentionDays"
                  type="number"
                  min="1"
                  max="365"
                  class="w-[110px] font-[var(--font-mono)] text-xs"
                />
              </div>

              <div class="flex flex-wrap items-center justify-between gap-4 p-4">
                <div>
                  <label for="max-backups-input" class="text-sm font-semibold text-[var(--ink)]">{{ copy.storage.maxBackupsLabel }}</label>
                  <div class="mt-0.5 text-xs text-[var(--muted)]">{{ copy.storage.maxBackupsCopy }}</div>
                </div>
                <Input
                  id="max-backups-input"
                  v-model="maxBackups"
                  type="number"
                  min="1"
                  max="500"
                  class="w-[110px] font-[var(--font-mono)] text-xs"
                />
              </div>
            </div>

            <div class="flex items-center justify-between gap-3 pt-1">
              <span v-if="backupError" role="alert" class="text-xs text-[var(--destructive)]">{{ backupError }}</span>
              <span v-else-if="backupMessage" class="text-xs text-[var(--accent-2)]">{{ backupMessage }}</span>
              <span v-else></span>
              <Button
                type="button"
                variant="primary"
                :disabled="updateSettingsMutation.isPending.value"
                @click="saveBackupPolicy"
              >
                {{ updateSettingsMutation.isPending.value ? copy.saving : copy.storage.saveAction }}
              </Button>
            </div>
          </section>
        </template>

        <!-- 5. About & Engine -->
        <template v-else>
          <section class="grid gap-2.5">
            <h2 class="text-xs font-semibold text-[var(--muted)]">{{ copy.about.engineTitle }}</h2>
            <div class="divide-y divide-[var(--border)] overflow-hidden rounded-[var(--radius-md)] border border-[var(--border)] bg-[color-mix(in_srgb,var(--panel-2)_45%,transparent)]">
              <div class="flex items-center justify-between gap-4 p-4">
                <div class="flex items-center gap-3">
                  <div class="grid size-9 place-items-center rounded-[8px] border border-[var(--border)] bg-[var(--panel)] text-[var(--muted)]">
                    <Cpu class="size-4" aria-hidden="true" />
                  </div>
                  <div>
                    <div class="text-sm font-semibold text-[var(--ink)]">Skill King</div>
                    <div class="mt-0.5 text-xs text-[var(--muted)]">{{ copy.description }}</div>
                  </div>
                </div>
                <Badge :variant="healthQuery.data.value?.ok ? 'success' : 'warning'">
                  {{ healthQuery.data.value?.ok ? copy.about.online : copy.about.offline }}
                </Badge>
              </div>

              <div class="flex items-center justify-between gap-4 p-4 text-sm">
                <span class="text-[var(--muted)]">{{ copy.about.versionLabel }}</span>
                <code class="font-[var(--font-mono)] text-xs text-[var(--ink)]">{{ healthQuery.data.value?.version ?? doctorQuery.data.value?.version ?? "-" }}</code>
              </div>

              <div class="flex items-center justify-between gap-4 p-4 text-sm">
                <span class="text-[var(--muted)]">{{ copy.about.apiRevisionLabel }}</span>
                <code class="font-[var(--font-mono)] text-xs text-[var(--ink)]">v{{ healthQuery.data.value?.apiRevision ?? doctorQuery.data.value?.service.apiRevision ?? 3 }}</code>
              </div>

              <div class="flex items-center justify-between gap-4 p-4 text-sm">
                <span class="text-[var(--muted)]">{{ copy.about.platformLabel }}</span>
                <code class="font-[var(--font-mono)] text-xs text-[var(--ink)]">
                  {{ doctorQuery.data.value ? `${doctorQuery.data.value.platform.os}/${doctorQuery.data.value.platform.arch}` : "-" }}
                </code>
              </div>

              <div class="flex items-center justify-between gap-4 p-4">
                <div>
                  <div class="text-sm font-semibold text-[var(--ink)]">{{ copy.about.updatesTitle }}</div>
                  <div class="mt-0.5 text-xs text-[var(--muted)]">{{ copy.about.updatesCopy }}</div>
                </div>
                <Badge>{{ copy.about.manual }}</Badge>
              </div>
            </div>
          </section>
        </template>
      </div>
    </div>
  </div>
</template>
