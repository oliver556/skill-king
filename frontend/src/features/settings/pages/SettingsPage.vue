<template>
  <div class="mx-auto grid gap-6">
    <div class="grid grid-cols-[minmax(0,1fr)_auto] items-end gap-[18px] max-[680px]:grid-cols-1">
      <div>
        <div class="font-[var(--font-mono)] text-[11px] font-bold tracking-[.12em] text-[var(--accent)] uppercase">{{ copy.eyebrow }}</div>
        <h1 class="mt-[7px] text-2xl leading-[1.08] font-[760] tracking-[-.03em] text-[var(--ink)] [text-wrap:balance]">{{ copy.title }}</h1>
        <p class="mt-2 max-w-[70ch] text-sm text-[var(--muted)] [text-wrap:pretty]">{{ copy.description }}</p>
      </div>
    </div>
    <section class="overflow-hidden rounded-[var(--radius-lg)] border border-[var(--border)] bg-[color-mix(in_srgb,var(--panel)_94%,transparent)] p-[18px] shadow-[inset_0_1px_0_color-mix(in_srgb,var(--ink)_4%,transparent)]">
      <h2 class="text-[15px] font-[720] tracking-[-.02em]">{{ copy.localStorage }}</h2>
      <div class="mt-3.5 grid gap-3">
        <div class="grid grid-cols-[40px_minmax(0,1fr)_minmax(220px,auto)] items-center gap-3.5 rounded-[var(--radius-md)] border border-[var(--border)] bg-[var(--panel)] p-3.5 max-[680px]:grid-cols-1"><div class="grid size-[42px] place-items-center rounded-[var(--radius-sm)] border border-[var(--border)] bg-[var(--panel-2)] font-[var(--font-mono)] text-[13px] font-extrabold text-[var(--accent)]">DB</div><div><div class="font-bold">{{ copy.sharedStoreTitle }}</div><div class="mt-[3px] text-xs text-[var(--muted)]">{{ copy.sharedStoreCopy }}</div></div><div class="max-w-[520px] overflow-hidden text-ellipsis whitespace-nowrap font-[var(--font-mono)] text-xs text-[var(--muted)]">~/Library/Application Support/skill-king/shared</div></div>
        <div class="grid grid-cols-[40px_minmax(0,1fr)_minmax(220px,auto)] items-center gap-3.5 rounded-[var(--radius-md)] border border-[var(--border)] bg-[var(--panel)] p-3.5 max-[680px]:grid-cols-1"><div class="grid size-[42px] place-items-center rounded-[var(--radius-sm)] border border-[var(--border)] bg-[var(--panel-2)] font-[var(--font-mono)] text-[13px] font-extrabold text-[var(--accent)]">PL</div><div><div class="font-bold">{{ copy.pluginPackagesTitle }}</div><div class="mt-[3px] text-xs text-[var(--muted)]">{{ copy.pluginPackagesCopy }}</div></div><div class="max-w-[520px] overflow-hidden text-ellipsis whitespace-nowrap font-[var(--font-mono)] text-xs text-[var(--muted)] max-[680px]:whitespace-normal max-[680px]:break-all">~/Library/Application Support/skill-king/plugins/packages</div></div>
        <div class="grid grid-cols-[40px_minmax(0,1fr)_minmax(220px,auto)] items-center gap-3.5 rounded-[var(--radius-md)] border border-[var(--border)] bg-[var(--panel)] p-3.5 max-[680px]:grid-cols-1"><div class="grid size-[42px] place-items-center rounded-[var(--radius-sm)] border border-[var(--border)] bg-[var(--panel-2)] font-[var(--font-mono)] text-[13px] font-extrabold text-[var(--accent)]">OW</div><div><div class="font-bold">{{ copy.pluginOwnershipTitle }}</div><div class="mt-[3px] text-xs text-[var(--muted)]">{{ copy.pluginOwnershipCopy }}</div></div><div class="max-w-[520px] overflow-hidden text-ellipsis whitespace-nowrap font-[var(--font-mono)] text-xs text-[var(--muted)] max-[680px]:whitespace-normal max-[680px]:break-all">~/Library/Application Support/skill-king/plugins/installations</div></div>
        <div class="grid grid-cols-[40px_minmax(0,1fr)_minmax(220px,auto)] items-center gap-3.5 rounded-[var(--radius-md)] border border-[var(--border)] bg-[var(--panel)] p-3.5 max-[680px]:grid-cols-1"><div class="grid size-[42px] place-items-center rounded-[var(--radius-sm)] border border-[var(--border)] bg-[var(--panel-2)] font-[var(--font-mono)] text-[13px] font-extrabold text-[var(--accent)]">UP</div><div><div class="font-bold">{{ copy.updatesTitle }}</div><div class="mt-[3px] text-xs text-[var(--muted)]">{{ copy.updatesCopy }}</div></div><Badge>{{ copy.manual }}</Badge></div>
      </div>
    </section>
  </div>
</template>

<script setup lang="ts">
import { Badge } from "@/components/ui/badge";
import { useSettingsCopy } from "../i18n";

const copy = useSettingsCopy();
</script>
