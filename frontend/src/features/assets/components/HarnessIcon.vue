<script setup lang="ts">
import { computed, shallowRef, useId } from "vue";

import antigravityLogo from "@/assets/harness-logos/antigravity-logo.svg";
import claudeLogo from "@/assets/harness-logos/claude-code-logo.svg";
import codexLogo from "@/assets/harness-logos/codex-logo.svg";
import cursorLogo from "@/assets/harness-logos/cursor-logo.svg";
import openclawLogo from "@/assets/harness-logos/openclaw-logo.svg";
import opencodeLogo from "@/assets/harness-logos/opencode-logo.svg";

import type { SkillBindingVisualState, SkillHarness } from "../types";

interface Props {
  harness: SkillHarness;
  state: SkillBindingVisualState;
  label: string;
  stateLabel: string;
  size?: "xs" | "sm" | "md";
}

const props = withDefaults(defineProps<Props>(), { size: "md" });
const tooltipOpen = shallowRef(false);
const tooltipId = `harness-tooltip-${useId()}`;

const logos: Record<SkillHarness, string> = {
  codex: codexLogo,
  claude_code: claudeLogo,
  cursor: cursorLogo,
  opencode: opencodeLogo,
  openclaw: openclawLogo,
  antigravity: antigravityLogo,
};
const logoNames: Record<SkillHarness, string> = {
  codex: "codex-logo.svg",
  claude_code: "claude-code-logo.svg",
  cursor: "cursor-logo.svg",
  opencode: "opencode-logo.svg",
  openclaw: "openclaw-logo.svg",
  antigravity: "antigravity-logo.svg",
};

const accessibleLabel = computed(() => `${props.label} · ${props.stateLabel}`);
</script>

<template>
  <span
    role="img"
    class="relative inline-grid shrink-0 place-items-center outline-none transition-[opacity,filter] focus-visible:ring-2 focus-visible:ring-[var(--focus)]"
    :class="[
      size === 'xs' ? 'size-5' : size === 'sm' ? 'size-8' : 'size-9',
      state === 'unavailable' && 'opacity-35 grayscale',
    ]"
    :data-state="state"
    :data-logo="logoNames[harness]"
    :data-size="size"
    :aria-label="accessibleLabel"
    :aria-describedby="tooltipOpen ? tooltipId : undefined"
    tabindex="0"
    @mouseenter="tooltipOpen = true"
    @mouseleave="tooltipOpen = false"
    @focus="tooltipOpen = true"
    @blur="tooltipOpen = false"
    @keydown.esc="tooltipOpen = false"
  >
    <img class="object-contain" :class="harness === 'opencode' ? 'size-[84%]' : 'size-full'" :src="logos[harness]" alt="" aria-hidden="true">
    <span
      v-show="tooltipOpen"
      :id="tooltipId"
      role="tooltip"
      class="pointer-events-none absolute bottom-[calc(100%+8px)] left-1/2 z-50 -translate-x-1/2 whitespace-nowrap rounded-md border border-[var(--border-strong)] bg-[var(--panel-3)] px-2 py-1 text-[11px] font-semibold text-[var(--ink)] shadow-xl"
    >{{ accessibleLabel }}</span>
  </span>
</template>
