<script setup lang="ts">
import { computed } from "vue";
import { Activity, AlertTriangle, KeyRound, Lock, Pencil, Trash2, Unlink, Wrench } from "lucide-vue-next";

import AppDialog from "@/components/app/AppDialog.vue";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";

import type { MCPProbeResult, MCPServerItem } from "../api";
import { useMcpCopy } from "../i18n";
import {
  formatCommandLine,
  formatRedactionLabel,
  formatSecretRef,
  harnessLabel,
  isUnadoptedDrifted,
  listOrderedVariants,
} from "../utils";
import McpProbeResultPanel from "./McpProbeResultPanel.vue";

const props = withDefaults(defineProps<{
  open: boolean;
  server: MCPServerItem | null;
  probeResult?: MCPProbeResult | null;
  probing?: boolean;
  probeError?: string;
  loading?: boolean;
  busy?: boolean;
}>(), {
  probeResult: null,
  probing: false,
  probeError: "",
  loading: false,
  busy: false,
});

const emit = defineEmits<{
  "update:open": [open: boolean];
  probe: [server: MCPServerItem];
  edit: [server: MCPServerItem];
  adopt: [server: MCPServerItem];
  sync: [server: MCPServerItem];
  fix: [server: MCPServerItem];
  deleteBindings: [server: MCPServerItem];
  deleteAll: [server: MCPServerItem];
}>();

const copy = useMcpCopy();

const isReadonly = computed(() => props.server?.managementState === "external_readonly");
const variants = computed(() => (props.server ? listOrderedVariants(props.server) : []));
const redactionLabel = computed(() =>
  props.server ? formatRedactionLabel(props.server, copy.value) : null,
);
const effectiveProbe = computed(() => props.probeResult ?? props.server?.lastProbe ?? null);
const hasActiveBindings = computed(() =>
  Boolean(props.server && Object.values(props.server.bindings ?? {}).some(Boolean)),
);
const canUnbindOnly = computed(() =>
  !isReadonly.value
  && props.server !== null
  && (props.server.managementState === "managed" || props.server.managementState === "drifted")
  && hasActiveBindings.value,
);
</script>

<template>
  <AppDialog
    :open="open"
    :title="copy.detail.title(server?.name ?? '')"
    :close-label="copy.close"
    size="lg"
    @update:open="emit('update:open', $event)"
  >
    <div v-if="loading && !server" class="py-8 text-center text-sm text-[var(--muted)]">
      {{ copy.detail.loading }}
    </div>

    <div v-else-if="server" class="grid min-w-0 gap-4">
      <!-- External Readonly Lock Banner -->
      <div
        v-if="isReadonly"
        class="flex items-start gap-2.5 rounded-[var(--radius-sm)] border border-[var(--border-strong)] bg-[var(--panel-2)] px-3.5 py-2.5 text-xs text-[var(--muted)]"
      >
        <Lock class="mt-0.5 size-4 shrink-0 text-[var(--warning)]" aria-hidden="true" />
        <div class="grid gap-1">
          <strong class="text-[var(--ink)]">{{ copy.managementState.external_readonly }}</strong>
          <span>{{ server.readonlyReason || copy.readonlyBanner.defaultReason }}</span>
          <span v-if="server.originPluginId" class="text-[var(--subtle)]">
            {{ copy.readonlyBanner.pluginHint(server.originPluginId) }}
          </span>
        </div>
      </div>

      <!-- Metadata -->
      <div class="flex flex-wrap items-center gap-2 text-xs">
        <Badge :variant="isReadonly ? 'default' : server.managementState === 'drifted' ? 'warning' : 'success'">
          {{ copy.managementState[server.managementState] }}
        </Badge>
        <Badge variant="default">
          {{ copy.detail.ownership }}: {{ copy.ownershipClass[server.ownershipClass] }}
        </Badge>
        <Badge v-if="server.sourceLabel" variant="default">
          {{ copy.detail.source }}: {{ server.sourceLabel }}
        </Badge>
        <Badge v-if="server.originHarness" variant="default">
          {{ copy.detail.originHarness }}: {{ harnessLabel(server.originHarness, copy) }}
        </Badge>
        <Badge v-if="redactionLabel" variant="default">{{ redactionLabel }}</Badge>
      </div>

      <p v-if="server.sourceDetail" class="text-xs text-[var(--muted)]">
        {{ server.sourceDetail }}
      </p>

      <!-- Secret References -->
      <section v-if="server.secretRefs && server.secretRefs.length > 0" class="grid min-w-0 gap-1.5">
        <h3 class="text-xs font-bold text-[var(--muted)]">{{ copy.detail.secretRefsLabel }}</h3>
        <div class="flex flex-wrap gap-1.5">
          <Badge
            v-for="secretName in server.secretRefs"
            :key="secretName"
            variant="default"
            class="font-[var(--font-mono)] text-[11px]"
          >
            <KeyRound class="size-3" aria-hidden="true" />
            {{ formatSecretRef(secretName) }}
          </Badge>
        </div>
      </section>

      <!-- Protocol Probe & Tools Section -->
      <section class="grid min-w-0 gap-2">
        <div class="flex flex-wrap items-center justify-between gap-2">
          <h3 class="text-xs font-bold text-[var(--muted)]">{{ copy.detail.probeSection }}</h3>
          <Button
            size="sm"
            variant="outline"
            :loading="probing"
            @click="emit('probe', server)"
          >
            <Activity class="size-3.5" aria-hidden="true" />
            {{ probing ? copy.probe.probing : effectiveProbe ? copy.probe.retest : copy.probe.button }}
          </Button>
        </div>

        <McpProbeResultPanel
          v-if="effectiveProbe || probeError"
          :result="effectiveProbe"
          :error="probeError"
          :default-expanded="true"
        />
        <p v-else class="rounded-[var(--radius-sm)] border border-[var(--border)] bg-[var(--panel-2)] px-3 py-2 text-xs text-[var(--muted)]">
          {{ copy.detail.probeEmpty }}
        </p>
      </section>

      <!-- Redacted Config -->
      <section class="grid min-w-0 gap-1.5">
        <h3 class="text-xs font-bold text-[var(--muted)]">{{ copy.detail.configSection }}</h3>
        <div class="grid min-w-0 gap-1 rounded-[var(--radius-sm)] border border-[var(--border)] bg-[var(--bg)] p-3 font-[var(--font-mono)] text-xs text-[var(--muted)]">
          <div>transport: {{ server.transport }}</div>
          <div v-if="server.command" class="break-all">
            command: {{ formatCommandLine(server) }}
          </div>
          <div v-if="server.url" class="break-all">url: {{ server.url }}</div>
          <div v-if="server.cwd" class="break-all">cwd: {{ server.cwd }}</div>
          <div v-if="server.timeoutMs">timeoutMs: {{ server.timeoutMs }}</div>
          <div v-if="server.maskedEnv && Object.keys(server.maskedEnv).length > 0" class="break-all">
            env: {{ JSON.stringify(server.maskedEnv) }}
          </div>
          <div v-if="server.maskedHeaders && Object.keys(server.maskedHeaders).length > 0" class="break-all">
            headers: {{ JSON.stringify(server.maskedHeaders) }}
          </div>
        </div>
      </section>

      <!-- Issues -->
      <section v-if="server.issues.length > 0" class="grid min-w-0 gap-2">
        <h3 class="text-xs font-bold text-[var(--warning)]">{{ copy.detail.issuesSection }}</h3>
        <div
          v-for="(issue, index) in server.issues"
          :key="`${issue.harness}-${index}`"
          class="grid gap-1 rounded-[var(--radius-sm)] border border-[color-mix(in_srgb,var(--warning)_30%,var(--border))] bg-[var(--warning-soft)] p-3 text-xs"
        >
          <div class="flex items-center gap-2 font-semibold text-[var(--ink)]">
            <AlertTriangle class="size-3.5 shrink-0 text-[var(--warning)]" aria-hidden="true" />
            <span>{{ harnessLabel(issue.harness, copy) }} · {{ issue.reason }}</span>
          </div>
          <code class="break-all font-[var(--font-mono)] text-[11px] text-[var(--muted)]">{{ issue.configPath }}</code>
          <div v-if="issue.currentCommand" class="font-[var(--font-mono)] text-[11px] text-[var(--destructive)]">
            {{ copy.detail.currentCommand }}: {{ issue.currentCommand }}
          </div>
          <div v-if="issue.suggestedCommand" class="font-[var(--font-mono)] text-[11px] text-[var(--accent)]">
            {{ copy.detail.suggestedCommand }}: {{ issue.suggestedCommand }}
          </div>
        </div>
      </section>

      <!-- Config Paths -->
      <section
        v-if="server.configPaths && Object.keys(server.configPaths).length > 0"
        class="grid min-w-0 gap-1.5"
      >
        <h3 class="text-xs font-bold text-[var(--muted)]">{{ copy.detail.configPaths }}</h3>
        <div class="grid gap-1 rounded-[var(--radius-sm)] border border-[var(--border)] bg-[var(--bg)] p-3 text-xs">
          <div
            v-for="(cfgPath, hid) in server.configPaths"
            :key="hid"
            class="flex flex-wrap items-baseline gap-2 font-[var(--font-mono)] text-[11px] leading-5 text-[var(--muted)]"
          >
            <span class="w-24 shrink-0 text-[var(--accent)]">{{ harnessLabel(hid, copy) }}</span>
            <span class="min-w-0 break-all">{{ cfgPath }}</span>
          </div>
        </div>
      </section>

      <!-- Per-Harness Variants -->
      <section v-if="variants.length > 0" class="grid min-w-0 gap-2">
        <h3 class="text-xs font-bold text-[var(--muted)]">{{ copy.detail.variantsSection }}</h3>
        <div class="grid gap-2">
          <div
            v-for="variant in variants"
            :key="variant.harness"
            class="grid gap-1 rounded-[var(--radius-sm)] border border-[var(--border)] bg-[var(--panel-2)] p-2.5 text-xs"
          >
            <div class="flex flex-wrap items-center justify-between gap-2">
              <strong class="text-[var(--ink)]">{{ harnessLabel(variant.harness, copy) }}</strong>
              <Badge :variant="variant.bindingState === 'drifted' ? 'warning' : 'default'">
                {{ copy.bindingState[variant.bindingState] }}
              </Badge>
            </div>
            <div class="break-all font-[var(--font-mono)] text-[11px] text-[var(--muted)]">
              {{ formatCommandLine(variant) }}
            </div>
            <p v-if="variant.diffSummary" class="text-[11px] text-[var(--warning)]">
              {{ variant.diffSummary }}
            </p>
          </div>
        </div>
      </section>
    </div>

    <template #footer>
      <div class="flex w-full flex-wrap items-center justify-between gap-2">
        <div v-if="server && !isReadonly" class="flex flex-wrap items-center gap-2">
          <Button
            v-if="canUnbindOnly"
            size="sm"
            variant="outline"
            :disabled="busy"
            @click="emit('deleteBindings', server)"
          >
            <Unlink class="size-3.5" aria-hidden="true" />
            {{ copy.actions.unbindAll }}
          </Button>
          <Button
            size="sm"
            variant="destructive"
            :disabled="busy"
            @click="emit('deleteAll', server)"
          >
            <Trash2 class="size-3.5" aria-hidden="true" />
            {{ copy.actions.deleteAll }}
          </Button>
        </div>
        <div v-else />

        <div class="flex flex-wrap items-center gap-2">
          <Button
            v-if="server && !isReadonly && server.managementState === 'observed'"
            size="sm"
            variant="primary"
            :disabled="busy"
            @click="emit('adopt', server)"
          >
            {{ copy.actions.adopt }}
          </Button>
          <Button
            v-if="server && !isReadonly && isUnadoptedDrifted(server)"
            size="sm"
            variant="primary"
            :disabled="busy"
            @click="emit('adopt', server)"
          >
            {{ copy.actions.chooseSourceAdopt }}
          </Button>
          <Button
            v-else-if="server && !isReadonly && server.managementState === 'drifted'"
            size="sm"
            variant="primary"
            :disabled="busy"
            @click="emit('sync', server)"
          >
            {{ copy.actions.resolveDrift }}
          </Button>
          <Button
            v-if="server && !isReadonly && server.issues.length > 0"
            size="sm"
            variant="primary"
            :disabled="busy"
            @click="emit('fix', server)"
          >
            <Wrench class="size-3.5" aria-hidden="true" />
            {{ copy.actions.fixPath }}
          </Button>
          <Button
            v-if="server && !isReadonly"
            size="sm"
            variant="outline"
            :disabled="busy"
            @click="emit('edit', server)"
          >
            <Pencil class="size-3.5" aria-hidden="true" />
            {{ copy.actions.edit }}
          </Button>
          <Button size="sm" @click="emit('update:open', false)">
            {{ copy.close }}
          </Button>
        </div>
      </div>
    </template>
  </AppDialog>
</template>
