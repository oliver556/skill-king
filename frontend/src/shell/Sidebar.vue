<template>
  <aside class="grid min-h-0 grid-rows-[max-content_minmax(0,1fr)_max-content] gap-[22px] border-r border-[var(--border)] bg-[color-mix(in_srgb,var(--sidebar)_92%,transparent)] px-[18px] py-[22px] backdrop-blur-[18px] max-[680px]:pointer-events-none max-[680px]:fixed max-[680px]:top-2.5 max-[680px]:bottom-2.5 max-[680px]:left-2.5 max-[680px]:z-[65] max-[680px]:w-[min(336px,calc(100vw-20px))] max-[680px]:translate-x-[calc(-100%-24px)] max-[680px]:grid-rows-[max-content_max-content_minmax(0,1fr)_max-content] max-[680px]:gap-3.5 max-[680px]:rounded-[20px] max-[680px]:border max-[680px]:border-[var(--border-strong)] max-[680px]:bg-[radial-gradient(circle_at_8%_0%,color-mix(in_srgb,var(--accent-soft)_78%,transparent),transparent_18rem),color-mix(in_srgb,var(--sidebar)_96%,transparent)] max-[680px]:p-3.5 max-[680px]:opacity-0 max-[680px]:shadow-[0_22px_60px_rgba(3,7,13,.44),0_4px_14px_rgba(3,7,13,.28)] max-[680px]:transition-[transform,opacity] max-[680px]:duration-200 max-[680px]:group-[.mobile-drawer-open]:pointer-events-auto max-[680px]:group-[.mobile-drawer-open]:translate-x-0 max-[680px]:group-[.mobile-drawer-open]:opacity-100">
    <Button size="icon" class="absolute top-4 right-3.5 hidden text-[var(--muted)] max-[680px]:grid" :aria-label="copy.closeNavigation" @click="emit('closeMobileNav')"><X class="size-4" aria-hidden="true" /></Button>
    <RouterLink class="grid grid-cols-[38px_1fr] items-center gap-3 border-b border-[var(--border)] px-1 pt-0.5 pb-4 max-[1080px]:grid-cols-[38px] max-[680px]:min-h-[50px] max-[680px]:grid-cols-[38px_minmax(0,1fr)] max-[680px]:pt-0 max-[680px]:pr-11 max-[680px]:pb-[13px] max-[680px]:pl-0" to="/overview" aria-label="skill-king" @click="emit('closeMobileNav')">
      <div class="grid size-[38px] place-items-center rounded-[10px] border border-[var(--accent-line)] bg-[linear-gradient(145deg,var(--accent-soft),color-mix(in_srgb,var(--panel-3)_84%,transparent))] font-[var(--font-mono)] font-extrabold text-[var(--accent-2)]">SK</div>
      <div class="max-[1080px]:hidden max-[680px]:block">
        <div class="font-[720]">skill-king</div>
        <div class="mt-0.5 text-xs text-[var(--muted)]">{{ copy.brandSubtitle }}</div>
      </div>
    </RouterLink>

    <section class="hidden gap-[13px] rounded-[var(--radius-md)] border border-[var(--border)] bg-[linear-gradient(135deg,color-mix(in_srgb,var(--accent-soft)_74%,transparent),transparent_58%),color-mix(in_srgb,var(--panel)_78%,transparent)] p-3 max-[680px]:grid" :aria-label="copy.drawerSummary.ariaLabel">
      <div class="text-xs font-bold text-[var(--muted)]">{{ copy.drawerSummary.title }}</div>
      <div class="grid grid-cols-3 gap-2">
        <div v-for="item in drawerSummaryItems" :key="item.label" class="min-w-0 rounded-[var(--radius-sm)] border border-[var(--border)] bg-[color-mix(in_srgb,var(--panel-2)_82%,transparent)] px-2 py-2.5">
          <strong class="block font-[var(--font-mono)] text-lg leading-none text-[var(--ink)]">{{ item.value }}</strong>
          <span class="mt-1 block overflow-hidden text-ellipsis whitespace-nowrap text-[11px] text-[var(--subtle)]">{{ item.label }}</span>
        </div>
      </div>
    </section>

    <nav class="grid content-start gap-4 overflow-auto pr-0.5 max-[680px]:gap-3" :aria-label="common.nav.primary">
      <div :class="[navSectionClass, 'max-[680px]:mb-1 max-[680px]:!p-[8.5px]']">
        <RouterLink :class="[navLinkClass, route.path === '/overview' && activeNavLinkClass]" to="/overview" :aria-label="common.nav.overview" @click="emit('closeMobileNav')">
          <span class="block size-1.5 rounded-full bg-current opacity-70"></span><span :class="navLabelClass">{{ common.nav.overview }}</span>
        </RouterLink>
      </div>

      <div :class="[navGroupClass, isAssetGroupActive && activeNavGroupClass]">
        <Button variant="ghost" size="sm" :class="navGroupHeadClass" :aria-expanded="groupOpen.assets" :aria-label="common.nav.assets" @click="toggleGroup('assets')">
          <Boxes class="size-4" aria-hidden="true" /><span :class="navLabelClass">{{ common.nav.assets }}</span><ChevronDown class="size-3.5 justify-self-center text-[var(--subtle)] transition-transform duration-200 max-[1080px]:hidden max-[680px]:block" :class="{ '-rotate-90': !groupOpen.assets }" aria-hidden="true" />
        </Button>
        <div v-if="groupOpen.assets" class="relative z-[1] grid gap-1 pl-3.5 max-[1080px]:pl-0 max-[680px]:gap-[5px] max-[680px]:pl-3">
          <RouterLink :class="[navSubLinkClass, isAsset('skills') && activeSubLinkClass]" :to="assetTo('skills')" :aria-label="glossary.skill" @click="emit('closeMobileNav')">
            <span class="block size-1.5 rounded-full bg-current opacity-70"></span><span :class="navLabelClass">{{ glossary.skill }}</span><span :class="navCountClass">{{ totalSkillCount }}</span>
          </RouterLink>
          <RouterLink :class="[navSubLinkClass, isAsset('plugins') && activeSubLinkClass]" :to="assetTo('plugins')" :aria-label="glossary.plugin" @click="emit('closeMobileNav')">
            <span class="block size-1.5 rounded-full bg-current opacity-70"></span><span :class="navLabelClass">{{ glossary.plugin }}</span>
          </RouterLink>
          <RouterLink :class="[navSubLinkClass, route.path === '/rules' && activeSubLinkClass]" to="/rules" :aria-label="glossary.rules" @click="emit('closeMobileNav')">
            <span class="block size-1.5 rounded-full bg-current opacity-70"></span><span :class="navLabelClass">{{ glossary.rules }}</span>
          </RouterLink>
          <RouterLink :class="[navSubLinkClass, isAsset('mcp') && activeSubLinkClass]" :to="assetTo('mcp')" :aria-label="glossary.mcpServer" @click="emit('closeMobileNav')">
            <span class="block size-1.5 rounded-full bg-current opacity-70"></span><span :class="navLabelClass">{{ glossary.mcpServer }}</span>
          </RouterLink>
          <RouterLink :class="[navSubLinkClass, isAsset('slash-commands') && activeSubLinkClass]" :to="assetTo('slash-commands')" :aria-label="glossary.slashCommand" @click="emit('closeMobileNav')">
            <span class="block size-1.5 rounded-full bg-current opacity-70"></span><span :class="navLabelClass">{{ glossary.slashCommand }}</span>
          </RouterLink>
          <RouterLink :class="[navSubLinkClass, route.path === '/hooks' && activeSubLinkClass]" to="/hooks" :aria-label="glossary.hooks" @click="emit('closeMobileNav')">
            <span class="block size-1.5 rounded-full bg-current opacity-70"></span><span :class="navLabelClass">{{ glossary.hooks }}</span>
          </RouterLink>
          <RouterLink :class="[navSubLinkClass, isAsset('cli') && activeSubLinkClass]" :to="assetTo('cli')" :aria-label="glossary.aiTools" @click="emit('closeMobileNav')">
            <span class="block size-1.5 rounded-full bg-current opacity-70"></span><span :class="navLabelClass">{{ glossary.aiTools }}</span>
          </RouterLink>
        </div>
      </div>

      <div :class="[navGroupClass, isMarketplaceGroupActive && activeNavGroupClass]">
        <Button variant="ghost" size="sm" :class="navGroupHeadClass" :aria-expanded="groupOpen.marketplace" :aria-label="common.nav.marketplace" @click="toggleGroup('marketplace')">
          <Store class="size-4" aria-hidden="true" /><span :class="navLabelClass">{{ common.nav.marketplace }}</span><ChevronDown class="size-3.5 justify-self-center text-[var(--subtle)] transition-transform duration-200 max-[1080px]:hidden max-[680px]:block" :class="{ '-rotate-90': !groupOpen.marketplace }" aria-hidden="true" />
        </Button>
        <div v-if="groupOpen.marketplace" class="relative z-[1] grid gap-1 pl-3.5 max-[1080px]:pl-0 max-[680px]:gap-[5px] max-[680px]:pl-3">
          <RouterLink :class="[navSubLinkClass, isMarketplace('skills') && activeSubLinkClass]" :to="marketplaceTo('skills')" :aria-label="glossary.skill" @click="emit('closeMobileNav')">
            <span class="block size-1.5 rounded-full bg-current opacity-70"></span><span :class="navLabelClass">{{ glossary.skill }}</span>
          </RouterLink>
          <RouterLink :class="[navSubLinkClass, isMarketplace('mcp') && activeSubLinkClass]" :to="marketplaceTo('mcp')" :aria-label="glossary.mcp" @click="emit('closeMobileNav')">
            <span class="block size-1.5 rounded-full bg-current opacity-70"></span><span :class="navLabelClass">{{ glossary.mcp }}</span>
          </RouterLink>
          <RouterLink :class="[navSubLinkClass, isMarketplace('cli') && activeSubLinkClass]" :to="marketplaceTo('cli')" :aria-label="glossary.cli" @click="emit('closeMobileNav')">
            <span class="block size-1.5 rounded-full bg-current opacity-70"></span><span :class="navLabelClass">{{ glossary.cli }}</span>
          </RouterLink>
        </div>
      </div>

      <div :class="[navSectionClass, 'max-[680px]:mb-1 max-[680px]:!p-[8.5px]']">
        <RouterLink :class="[navLinkClass, route.path === '/logs' && activeNavLinkClass]" to="/logs" :aria-label="copy.routeTitles.logs" @click="emit('closeMobileNav')">
          <ScrollText class="size-4" aria-hidden="true" /><span :class="navLabelClass">{{ copy.routeTitles.logs }}</span>
        </RouterLink>
      </div>
    </nav>

    <div class="grid gap-2 border-t border-[var(--border)] pt-3.5 max-[680px]:grid-cols-2 max-[680px]:pt-3">
      <Button variant="ghost" :class="sideButtonClass" :loading="scanSkillsMutation.isPending.value" :aria-label="common.actions.refresh" @click="refreshSkills"><RefreshCw v-if="!scanSkillsMutation.isPending.value" class="size-4" aria-hidden="true" /><span :class="navLabelClass">{{ common.actions.refresh }}</span></Button>
      <Button variant="ghost" :class="sideButtonClass" :aria-label="themeLabel" @click="toggleTheme"><SunMoon class="size-4" aria-hidden="true" /><span :class="navLabelClass">{{ themeLabel }}</span></Button>
      <div ref="languageMenuRef" class="relative min-w-0">
        <Button
          variant="ghost"
          :class="sideButtonClass"
          :aria-expanded="languageMenuOpen"
          :aria-label="common.language.ariaLabel(activeLocaleLabel)"
          aria-haspopup="menu"
          @click="toggleLanguageMenu"
        >
          <Languages class="size-4" aria-hidden="true" /><span :class="navLabelClass">{{ activeLocaleLabel }}</span><ChevronDown class="size-[18px] justify-self-center max-[1080px]:hidden" aria-hidden="true" />
        </Button>
        <div v-if="languageMenuOpen" class="absolute bottom-0 left-[calc(100%+10px)] z-40 grid min-w-[220px] gap-1 rounded-[var(--radius-md)] border border-[var(--border)] bg-[color-mix(in_srgb,var(--panel)_94%,transparent)] p-2.5 shadow-[0_18px_42px_rgb(0_0_0_/_32%)] backdrop-blur-[18px] max-[1080px]:left-[calc(100%+8px)] max-[680px]:top-[calc(100%+8px)] max-[680px]:right-0 max-[680px]:bottom-auto max-[680px]:left-auto" role="menu">
          <Button
            variant="ghost"
            v-for="option in supportedLocales"
            :key="option.value"
            class="grid min-h-9 grid-cols-[18px_minmax(0,1fr)_auto] items-center gap-2.5 rounded-[var(--radius-sm)] bg-transparent px-2.5 text-left text-[var(--muted)] hover:bg-[var(--panel-2)] hover:text-[var(--ink)]"
            :class="{ 'bg-[var(--panel-2)] text-[var(--ink)]': option.value === locale }"
            role="menuitemradio"
            :aria-checked="option.value === locale"
            @click="selectLocale(option.value)"
          >
            <Check class="size-4 text-[var(--accent)]" :class="{ 'opacity-0': option.value !== locale }" aria-hidden="true" />
            <span class="overflow-hidden text-ellipsis whitespace-nowrap font-[650]">{{ option.nativeLabel }}</span>
            <span class="whitespace-nowrap text-xs text-[var(--subtle)]" :class="{ 'text-[var(--accent)]': option.value === locale }">{{ option.value === locale ? common.language.selected : option.label }}</span>
          </Button>
        </div>
      </div>
      <RouterLink :class="sideButtonClass" to="/settings" :aria-label="common.nav.settings" @click="emit('closeMobileNav')"><Settings class="size-4" aria-hidden="true" /><span :class="navLabelClass">{{ common.nav.settings }}</span></RouterLink>
    </div>
  </aside>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, reactive, shallowRef, useTemplateRef, watch } from "vue";
import { RouterLink, useRoute } from "vue-router";
import { Boxes, Check, ChevronDown, Languages, RefreshCw, ScrollText, Settings, Store, SunMoon, X } from "lucide-vue-next";

import { Button } from "@/components/ui/button";
import { useCommonCopy, useGlossary, useLocale, type Locale } from "@/i18n";
import { useScanSkillsMutation, useSkillsQuery } from "@/features/assets/skills/queries";
import { skillScanCount } from "@/features/assets/skills/viewMappers";
import { skillHarnesses } from "@/features/assets/types";

import { useShellCopy } from "./i18n";

type NavGroupKey = "assets" | "marketplace";
type AssetKind = "skills" | "plugins" | "mcp" | "slash-commands" | "cli";
type MarketplaceKind = "skills" | "plugins" | "mcp" | "cli";

const emit = defineEmits<{
  closeMobileNav: [];
}>();

const route = useRoute();
const theme = shallowRef(document.documentElement.dataset.theme ?? "dark");
const copy = useShellCopy();
const common = useCommonCopy();
const glossary = useGlossary();
const { locale, setLocale, supportedLocales } = useLocale();
const languageMenuRef = useTemplateRef<HTMLElement>("languageMenuRef");
const languageMenuOpen = shallowRef(false);
const themeLabel = computed(() => (theme.value === "dark" ? common.value.theme.light : common.value.theme.dark));
const activeLocaleLabel = computed(
  () => supportedLocales.find((option) => option.value === locale.value)?.nativeLabel ?? locale.value,
);
const managedSkillsQuery = useSkillsQuery("managed");
const reviewSkillsQuery = useSkillsQuery("review");
const scanSkillsMutation = useScanSkillsMutation();
const managedSkillCount = computed(() => skillScanCount(managedSkillsQuery.data.value));
const reviewSkillCount = computed(() => skillScanCount(reviewSkillsQuery.data.value));
const totalSkillCount = computed(() => managedSkillCount.value + reviewSkillCount.value);
const drawerSummaryItems = computed(() => [
  { value: String(managedSkillCount.value), label: copy.value.drawerSummary.active },
  { value: String(reviewSkillCount.value), label: copy.value.drawerSummary.review },
  { value: String(skillHarnesses.length), label: copy.value.drawerSummary.targets },
]);
const groupOpen = reactive<Record<NavGroupKey, boolean>>({
  assets: true,
  marketplace: true,
});
const navSectionClass = "grid gap-1.5 max-[680px]:gap-[7px] max-[680px]:rounded-[var(--radius-md)] max-[680px]:border max-[680px]:border-[var(--border)] max-[680px]:bg-[color-mix(in_srgb,var(--panel)_72%,transparent)] max-[680px]:p-2.5";
const navLinkClass = "grid min-h-9 grid-cols-[18px_minmax(0,1fr)_auto] items-center gap-2.5 rounded-[var(--radius-sm)] px-2.5 text-[13px] text-[var(--muted)] hover:bg-[var(--panel-2)] hover:text-[var(--ink)] max-[1080px]:grid-cols-[18px] max-[1080px]:justify-center max-[680px]:min-h-11 max-[680px]:grid-cols-[18px_minmax(0,1fr)_auto] max-[680px]:justify-stretch";
const navSubLinkClass = `${navLinkClass} !min-h-8 pl-2.5 text-[color-mix(in_srgb,var(--muted)_88%,var(--ink))] max-[680px]:!min-h-10`;
const activeNavLinkClass = "bg-[color-mix(in_srgb,var(--accent-soft)_64%,var(--panel-2))] text-[var(--ink)] max-[680px]:border max-[680px]:border-[var(--accent-line)] max-[680px]:bg-[color-mix(in_srgb,var(--accent-soft)_72%,var(--panel-2))]";
const activeSubLinkClass = "bg-[color-mix(in_srgb,var(--accent-soft)_74%,var(--panel-2))] text-[var(--ink)] max-[680px]:border max-[680px]:border-[var(--accent-line)] max-[680px]:bg-[color-mix(in_srgb,var(--accent-soft)_72%,var(--panel-2))]";
const navGroupClass = `${navSectionClass} relative rounded-[var(--radius-md)] py-0.5 pb-1 max-[1080px]:p-0 max-[680px]:gap-2 max-[680px]:p-2.5`;
const activeNavGroupClass = "bg-[color-mix(in_srgb,var(--panel-2)_24%,transparent)] ring-1 ring-inset ring-[var(--border)]";
const navGroupHeadClass = "relative z-[1] grid min-h-9 w-full grid-cols-[18px_minmax(0,1fr)_14px] items-center gap-2.5 rounded-[var(--radius-sm)] border border-transparent bg-transparent px-2.5 text-left font-[680] text-[var(--ink)] hover:border-[var(--border)] hover:bg-[var(--panel-2)] max-[1080px]:grid-cols-[18px] max-[1080px]:justify-center max-[680px]:min-h-11 max-[680px]:grid-cols-[18px_minmax(0,1fr)_14px] max-[680px]:justify-stretch";
const navCountClass = "min-w-[22px] rounded-full border border-[var(--border)] px-1.5 py-0.5 text-center font-[var(--font-mono)] text-[11px] text-[var(--subtle)] max-[1080px]:hidden max-[680px]:inline-flex max-[680px]:items-center max-[680px]:justify-center";
const navLabelClass = "max-[1080px]:hidden max-[680px]:block";
const sideButtonClass = "grid min-h-[38px] w-full grid-cols-[18px_minmax(0,1fr)_auto] items-center gap-2.5 rounded-[var(--radius-sm)] border border-transparent bg-transparent px-2.5 text-left text-[var(--muted)] hover:bg-[var(--panel-2)] hover:text-[var(--ink)] max-[1080px]:grid-cols-[18px] max-[1080px]:justify-center max-[680px]:min-h-11 max-[680px]:grid-cols-[18px_minmax(0,1fr)] max-[680px]:justify-stretch max-[680px]:border-[var(--border)] max-[680px]:bg-[color-mix(in_srgb,var(--panel)_72%,transparent)]";
const isAssetGroupActive = computed(() => route.path === "/assets" || route.path === "/tools" || route.path.startsWith("/plugins"));
const isMarketplaceGroupActive = computed(() => route.path === "/marketplace");

function assetTo(kind: AssetKind) {
  if (kind === "plugins") return { path: "/plugins" };
  if (kind === "cli") return { path: "/tools" };
  return { path: "/assets", query: { kind, state: "in-use" } };
}

function marketplaceTo(kind: MarketplaceKind) {
  return { path: "/marketplace", query: { kind } };
}

function isAsset(kind: AssetKind) {
  if (kind === "plugins") return route.path.startsWith("/plugins");
  if (kind === "cli") return route.path === "/tools";
  return route.path === "/assets" && (route.query.kind ?? "skills") === kind;
}

function isMarketplace(kind: MarketplaceKind) {
  return route.path === "/marketplace" && (route.query.kind ?? "skills") === kind;
}

function toggleGroup(group: NavGroupKey) {
  groupOpen[group] = !groupOpen[group];
}

function toggleTheme() {
  theme.value = theme.value === "dark" ? "light" : "dark";
  document.documentElement.dataset.theme = theme.value;
}

async function refreshSkills() {
  if (scanSkillsMutation.isPending.value) return;
  try {
    await scanSkillsMutation.mutateAsync(undefined);
  } catch {
    // The mutation retains the error state; keep the current inventory visible.
  }
}

function toggleLanguageMenu() {
  languageMenuOpen.value = !languageMenuOpen.value;
}

function selectLocale(nextLocale: Locale) {
  setLocale(nextLocale);
  languageMenuOpen.value = false;
}

function handleDocumentClick(event: MouseEvent) {
  const target = event.target;
  if (!(target instanceof Node) || languageMenuRef.value?.contains(target)) {
    return;
  }
  languageMenuOpen.value = false;
}

onMounted(() => {
  document.addEventListener("click", handleDocumentClick);
});

watch(
  () => route.fullPath,
  () => {
    if (isAssetGroupActive.value) groupOpen.assets = true;
    if (isMarketplaceGroupActive.value) groupOpen.marketplace = true;
  },
  { immediate: true },
);

onBeforeUnmount(() => {
  document.removeEventListener("click", handleDocumentClick);
});
</script>
