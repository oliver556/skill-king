<script setup lang="ts">
import { computed, shallowRef, watch } from "vue";
import AppDialog from "@/components/app/AppDialog.vue";
import { Button } from "@/components/ui/button";
import { useToolsCopy } from "../i18n";
import { useUpdateToolSettingsMutation } from "../mutations";
import type { ToolRegistryMode, ToolSettingsResponse } from "../types";

const props = defineProps<{
  open: boolean;
  settings: ToolSettingsResponse | null;
}>();

const emit = defineEmits<{ "update:open": [open: boolean]; saved: [] }>();
const copy = useToolsCopy();
const updateMutation = useUpdateToolSettingsMutation();

const mode = shallowRef<ToolRegistryMode>("official");
const customRegistry = shallowRef("");
const fallbackToOfficial = shallowRef(true);
const errorMessage = shallowRef("");

watch(
  () => [props.open, props.settings] as const,
  ([isOpen, settings]) => {
    if (!isOpen || !settings) return;
    mode.value = settings.npmRegistryMode;
    customRegistry.value = settings.customNpmRegistry ?? "";
    fallbackToOfficial.value = settings.fallbackToOfficial;
    errorMessage.value = "";
  },
  { immediate: true },
);

const effectivePreview = computed(() => {
  const official = props.settings?.officialNpmRegistry ?? "https://registry.npmjs.org/";
  if (mode.value === "custom") {
    return customRegistry.value.trim() || copy.value.settings.customUrlPlaceholder;
  }
  if (mode.value === "system") {
    return props.settings?.systemNpmRegistry || official;
  }
  return official;
});

async function handleSave() {
  errorMessage.value = "";
  try {
    await updateMutation.mutateAsync({
      npmRegistryMode: mode.value,
      customNpmRegistry: customRegistry.value.trim(),
      fallbackToOfficial: fallbackToOfficial.value,
    });
    emit("saved");
    emit("update:open", false);
  } catch (err) {
    errorMessage.value = err instanceof Error ? err.message : String(err);
  }
}
</script>

<template>
  <AppDialog
    :open="open"
    :title="copy.settings.title"
    :description="copy.settings.description"
    size="md"
    @update:open="emit('update:open', $event)"
  >
    <div class="grid gap-4">
      <div class="grid gap-2">
        <span class="text-xs font-semibold text-[var(--muted)]">{{ copy.settings.modeLabel }}</span>
        <div class="grid gap-2">
          <label
            v-for="item in (['official', 'system', 'custom'] as const)"
            :key="item"
            class="flex cursor-pointer items-center gap-2.5 rounded-[var(--radius-md)] border px-3 py-2.5 text-sm transition"
            :class="mode === item ? 'border-[var(--accent)] bg-[var(--accent-soft)] text-[var(--ink)]' : 'border-[var(--border)] bg-[var(--panel-2)] text-[var(--muted)]'"
          >
            <input v-model="mode" type="radio" :value="item" class="accent-[var(--accent)]" />
            <span>{{ copy.settings.modes[item] }}</span>
          </label>
        </div>
      </div>

      <div v-if="mode === 'custom'" class="grid gap-1.5">
        <label class="text-xs font-semibold text-[var(--muted)]">{{ copy.settings.customUrlLabel }}</label>
        <div class="flex gap-2">
          <input
            v-model="customRegistry"
            type="url"
            :placeholder="copy.settings.customUrlPlaceholder"
            class="w-full rounded-[var(--radius-sm)] border border-[var(--border)] bg-[var(--panel-2)] px-3 py-2 font-[var(--font-mono)] text-xs text-[var(--ink)] focus:border-[var(--accent)] focus:outline-none"
          />
          <Button type="button" @click="customRegistry = 'https://registry.npmmirror.com/'">
            {{ copy.settings.useNpmMirror }}
          </Button>
        </div>
      </div>

      <label
        class="flex items-start gap-2.5 rounded-[var(--radius-md)] border border-[var(--border)] bg-[var(--panel-2)] px-3 py-2.5 text-xs"
        :class="mode === 'official' ? 'opacity-60' : ''"
      >
        <input
          v-model="fallbackToOfficial"
          type="checkbox"
          :disabled="mode === 'official'"
          class="mt-0.5 accent-[var(--accent)]"
        />
        <span class="text-[var(--ink)]">{{ copy.settings.fallbackLabel }}</span>
      </label>

      <div class="grid gap-2 rounded-[var(--radius-md)] border border-[var(--border)] bg-[var(--panel-2)] p-3 text-xs">
        <div class="flex items-center justify-between gap-3">
          <span class="text-[var(--muted)]">{{ copy.settings.effectiveLabel }}</span>
          <code class="font-[var(--font-mono)] text-[var(--ink)]">{{ effectivePreview }}</code>
        </div>
        <div class="flex items-center justify-between gap-3">
          <span class="text-[var(--muted)]">{{ copy.settings.systemLabel }}</span>
          <code class="font-[var(--font-mono)] text-[var(--muted)]">{{ settings?.systemNpmRegistry || '-' }}</code>
        </div>
      </div>

      <p class="text-xs leading-relaxed text-[var(--muted)]">{{ copy.settings.hint }}</p>
      <p v-if="errorMessage" class="text-xs text-[var(--destructive)]">{{ errorMessage }}</p>
    </div>

    <template #footer>
      <Button type="button" @click="emit('update:open', false)">{{ copy.cancel }}</Button>
      <Button
        type="button"
        variant="primary"
        :disabled="updateMutation.isPending.value || (mode === 'custom' && !customRegistry.trim())"
        @click="handleSave"
      >
        {{ updateMutation.isPending.value ? copy.settings.saving : copy.settings.save }}
      </Button>
    </template>
  </AppDialog>
</template>
