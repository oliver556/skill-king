<script setup lang="ts">
import { computed } from "vue";
import {
  AlertTriangle,
  CheckCircle2,
  Clock,
  FileDiff,
  RefreshCw,
  ShieldAlert,
  ShieldCheck,
  Trash2,
} from "lucide-vue-next";

import AppDialog from "@/components/app/AppDialog.vue";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";

import type { MCPFileDiff, SkillPlan } from "../api";
import { useMcpCopy } from "../i18n";
import { harnessLabel } from "../utils";

const props = withDefaults(defineProps<{
  open: boolean;
  plan: SkillPlan | null;
  serverName?: string;
  loading?: boolean;
  applying?: boolean;
  error?: string;
  canRetry?: boolean;
}>(), {
  serverName: "",
  loading: false,
  applying: false,
  error: "",
  canRetry: false,
});

const emit = defineEmits<{
  "update:open": [open: boolean];
  confirm: [planId: string];
  retry: [];
}>();

const copy = useMcpCopy();

const displayName = computed(() =>
  props.serverName || props.plan?.mcpServerId || props.plan?.mcp?.serverId || "",
);

const isExpired = computed(() => {
  if (!props.plan) return false;
  if (props.plan.status === "expired") return true;
  const expiresAtMs = Date.parse(props.plan.expiresAt);
  return Number.isFinite(expiresAtMs) && expiresAtMs <= Date.now();
});

const conflicts = computed(() => props.plan?.conflicts ?? []);
const hasConflicts = computed(() => conflicts.value.length > 0);
const isBlocked = computed(() =>
  props.plan !== null && (!props.plan.canApply || hasConflicts.value || isExpired.value),
);

const hasOpenCodeJsoncConflict = computed(() =>
  conflicts.value.some((conflict) => conflict.code === "opencode_jsonc_migration_required"),
);

const hasStaleContentConflict = computed(() =>
  conflicts.value.some((conflict) => conflict.code === "stale_content"),
);

const hasMissingSecretConflict = computed(() =>
  conflicts.value.some((conflict) => conflict.code === "missing_secret_ref"),
);

const isDeletePlan = computed(() => props.plan?.kind === "mcp_delete");

const canConfirm = computed(() =>
  !props.loading
  && !props.applying
  && props.plan !== null
  && props.plan.canApply
  && !hasConflicts.value
  && !isExpired.value,
);

const dialogTitle = computed(() => {
  const kind = props.plan?.kind;
  const titles = copy.value.planPreview.titles;
  if (kind && kind in titles) {
    return titles[kind as keyof typeof titles](displayName.value);
  }
  return titles.default(displayName.value);
});

const fileDiffs = computed<readonly MCPFileDiff[]>(() => props.plan?.mcp?.fileDiffs ?? []);
const affectedHarnesses = computed(() => props.plan?.mcp?.affectedHarnesses ?? []);

function conflictDisplayMessage(conflict: { code: string; message: string }): string {
  const errors = copy.value.errors as Record<string, string>;
  if (conflict.code && conflict.code in errors) {
    return errors[conflict.code]!;
  }
  return conflict.message;
}

function diffKindVariant(kind: MCPFileDiff["kind"]): "success" | "warning" | "destructive" | "default" {
  if (kind === "created") return "success";
  if (kind === "deleted") return "destructive";
  if (kind === "modified") return "warning";
  return "default";
}

function diffLines(unifiedDiff: string): string[] {
  if (!unifiedDiff) return [];
  return unifiedDiff.split(/\r?\n/);
}

function diffLineClass(line: string): string {
  if (line.startsWith("+") && !line.startsWith("+++")) {
    return "bg-emerald-500/15 text-emerald-700 dark:text-emerald-200";
  }
  if (line.startsWith("-") && !line.startsWith("---")) {
    return "bg-red-500/15 text-red-700 dark:text-red-200";
  }
  if (line.startsWith("@@")) {
    return "bg-[var(--panel-2)] text-[var(--accent)]";
  }
  return "text-[var(--muted)]";
}
</script>

<template>
  <AppDialog
    :open="open"
    :title="dialogTitle"
    :description="copy.planPreview.description"
    :close-label="copy.close"
    size="lg"
    @update:open="!applying && emit('update:open', $event)"
  >
    <div v-if="loading" class="py-10 text-center text-sm text-[var(--muted)]">
      {{ copy.planPreview.loading }}
    </div>

    <div v-else-if="plan" class="grid min-w-0 gap-4">
      <!-- Status & Metadata -->
      <div class="flex flex-wrap items-center justify-between gap-2.5">
        <div class="flex flex-wrap items-center gap-2">
          <Badge :variant="isBlocked ? 'destructive' : 'success'">
            <Clock v-if="isExpired" class="size-3.5" aria-hidden="true" />
            <ShieldAlert v-else-if="isBlocked" class="size-3.5" aria-hidden="true" />
            <CheckCircle2 v-else class="size-3.5" aria-hidden="true" />
            {{
              isExpired
                ? copy.planPreview.expired
                : isBlocked
                  ? copy.planPreview.blocked
                  : copy.planPreview.ready
            }}
          </Badge>
          <Badge v-if="displayName" variant="default">
            {{ copy.planPreview.serverLabel }}: {{ displayName }}
          </Badge>
          <Badge
            v-for="hid in affectedHarnesses"
            :key="hid"
            variant="default"
          >
            {{ harnessLabel(hid, copy) }}
          </Badge>
        </div>
        <span class="font-[var(--font-mono)] text-[11px] text-[var(--subtle)]">
          {{ plan.id }}
        </span>
      </div>

      <!-- Mandatory Backup Safeguard Banner -->
      <div class="flex items-start gap-2.5 rounded-[var(--radius-sm)] border border-[var(--accent-line)] bg-[var(--accent-soft)] px-3.5 py-2.5 text-xs text-[var(--ink)]">
        <ShieldCheck class="mt-0.5 size-4 shrink-0 text-[var(--accent)]" aria-hidden="true" />
        <span>{{ copy.planPreview.backupNotice }}</span>
      </div>

      <!-- Expired Plan Block -->
      <section
        v-if="isExpired"
        role="alert"
        class="flex items-start gap-2.5 rounded-[var(--radius-sm)] border border-[var(--destructive-line)] bg-[var(--destructive-soft)] p-3.5 text-xs"
      >
        <Clock class="mt-0.5 size-4 shrink-0 text-[var(--destructive)]" aria-hidden="true" />
        <div class="grid gap-1">
          <strong class="text-[var(--destructive)]">{{ copy.planPreview.expired }}</strong>
          <p class="leading-relaxed text-[var(--ink)]">{{ copy.planPreview.expiredHint }}</p>
        </div>
      </section>

      <!-- Conflicts Block -->
      <section
        v-if="hasConflicts"
        role="alert"
        class="grid gap-2.5 rounded-[var(--radius-sm)] border border-[var(--destructive-line)] bg-[var(--destructive-soft)] p-3.5"
      >
        <div class="flex items-start gap-2.5">
          <AlertTriangle class="mt-0.5 size-4 shrink-0 text-[var(--destructive)]" aria-hidden="true" />
          <div class="grid gap-1">
            <h3 class="text-xs font-bold text-[var(--destructive)]">{{ copy.planPreview.conflictsTitle }}</h3>
            <p class="text-xs leading-relaxed text-[var(--ink)]">{{ copy.planPreview.conflictsHint }}</p>
            <p v-if="hasOpenCodeJsoncConflict" class="text-xs font-medium leading-relaxed text-[var(--destructive)]">
              {{ copy.planPreview.opencodeJsoncHint }}
            </p>
            <p v-if="hasStaleContentConflict" class="text-xs font-medium leading-relaxed text-[var(--destructive)]">
              {{ copy.planPreview.staleContentHint }}
            </p>
            <p v-if="hasMissingSecretConflict" class="text-xs font-medium leading-relaxed text-[var(--destructive)]">
              {{ copy.planPreview.missingSecretHint }}
            </p>
          </div>
        </div>
        <ul class="m-0 grid list-none gap-1.5 p-0">
          <li
            v-for="conflict in conflicts"
            :key="`${conflict.code}-${conflict.path}`"
            class="rounded-[var(--radius-sm)] border border-[var(--destructive-line)] bg-[var(--panel)] px-3 py-2 text-xs"
          >
            <div class="flex flex-wrap items-center gap-2">
              <strong class="text-[var(--destructive)]">{{ conflictDisplayMessage(conflict) }}</strong>
              <Badge variant="destructive">{{ conflict.code }}</Badge>
            </div>
            <code v-if="conflict.path" class="mt-1 block break-all font-[var(--font-mono)] text-[11px] text-[var(--muted)]">
              {{ conflict.path }}
            </code>
          </li>
        </ul>
      </section>

      <!-- Redacted File Diffs -->
      <section class="grid min-w-0 gap-2.5">
        <div class="flex items-center justify-between gap-2">
          <h3 class="text-xs font-bold text-[var(--muted)]">{{ copy.planPreview.fileDiffsTitle }}</h3>
          <Badge>{{ fileDiffs.length }}</Badge>
        </div>

        <div v-if="fileDiffs.length > 0" class="grid min-w-0 gap-3">
          <div
            v-for="diff in fileDiffs"
            :key="`${diff.harness ?? 'registry'}-${diff.path}`"
            class="min-w-0 overflow-hidden rounded-[var(--radius-sm)] border border-[var(--border)] bg-[var(--bg)]"
          >
            <div class="flex flex-wrap items-center justify-between gap-2 border-b border-[var(--border)] bg-[var(--panel-2)] px-3 py-2 text-xs">
              <div class="flex min-w-0 items-center gap-2">
                <FileDiff class="size-3.5 shrink-0 text-[var(--muted)]" aria-hidden="true" />
                <Badge variant="default">
                  {{ diff.harness ? harnessLabel(diff.harness, copy) : copy.planPreview.registryTarget }}
                </Badge>
                <code class="truncate font-[var(--font-mono)] text-[11px] text-[var(--ink)]" :title="diff.path">
                  {{ diff.path }}
                </code>
              </div>
              <Badge :variant="diffKindVariant(diff.kind)">
                {{ copy.planPreview.diffKind[diff.kind] }}
              </Badge>
            </div>
            <div v-if="diff.unifiedDiff" class="max-h-64 overflow-auto font-[var(--font-mono)] text-[11px] leading-5">
              <div
                v-for="(line, index) in diffLines(diff.unifiedDiff)"
                :key="index"
                class="whitespace-pre px-3 py-0.5"
                :class="diffLineClass(line)"
              >
                {{ line || " " }}
              </div>
            </div>
          </div>
        </div>

        <!-- Fallback actions list when fileDiffs is empty -->
        <ol
          v-else-if="plan.actions.length > 0"
          class="m-0 divide-y divide-[var(--border)] rounded-[var(--radius-sm)] border border-[var(--border)] p-0"
        >
          <li
            v-for="action in plan.actions"
            :key="action.id"
            class="grid gap-1 px-3.5 py-2.5 text-xs"
          >
            <strong class="text-[var(--ink)]">{{ action.description }}</strong>
            <code class="break-all font-[var(--font-mono)] text-[11px] text-[var(--muted)]">
              {{ action.targetPath }}
            </code>
          </li>
        </ol>

        <p v-else class="text-xs text-[var(--muted)]">{{ copy.planPreview.noDiffs }}</p>
      </section>

      <!-- Risks -->
      <section v-if="plan.risks.length > 0" class="grid gap-2">
        <h3 class="text-xs font-bold text-[var(--muted)]">{{ copy.planPreview.risksTitle }}</h3>
        <div
          v-for="risk in plan.risks"
          :key="risk"
          class="flex items-start gap-2 border-l-2 border-[var(--warning)] pl-3 text-xs leading-relaxed text-[var(--muted)]"
        >
          <AlertTriangle class="mt-0.5 size-3.5 shrink-0 text-[var(--warning)]" aria-hidden="true" />
          <span>{{ risk }}</span>
        </div>
      </section>

      <!-- Apply Error -->
      <p
        v-if="error"
        role="alert"
        class="rounded-[var(--radius-sm)] border border-[var(--destructive-line)] bg-[var(--destructive-soft)] px-3 py-2 text-xs text-[var(--destructive)]"
      >
        {{ error }}
      </p>
    </div>

    <div
      v-else-if="error"
      role="alert"
      class="rounded-[var(--radius-sm)] border border-[var(--destructive-line)] bg-[var(--destructive-soft)] px-3.5 py-3 text-xs text-[var(--destructive)]"
    >
      {{ error }}
    </div>

    <template #footer>
      <div class="flex w-full flex-wrap items-center justify-end gap-2">
        <Button :disabled="applying" @click="emit('update:open', false)">
          {{ copy.cancel }}
        </Button>
        <Button
          v-if="(isBlocked || (!plan && error)) && canRetry"
          variant="outline"
          :disabled="loading || applying"
          @click="emit('retry')"
        >
          <RefreshCw class="size-3.5" aria-hidden="true" />
          {{ copy.planPreview.retryRescan }}
        </Button>
        <Button
          :variant="isDeletePlan ? 'destructive' : 'primary'"
          :loading="applying"
          :disabled="!canConfirm"
          @click="plan && emit('confirm', plan.id)"
        >
          <Trash2 v-if="isDeletePlan" class="size-3.5" aria-hidden="true" />
          {{
            applying
              ? copy.planPreview.applying
              : isDeletePlan
                ? copy.planPreview.confirmDelete
                : copy.planPreview.confirmApply
          }}
        </Button>
      </div>
    </template>
  </AppDialog>
</template>
