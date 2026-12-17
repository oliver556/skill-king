<script setup lang="ts">
import { computed, shallowRef } from "vue";
import {
  AlertTriangle,
  CheckCircle2,
  ClipboardCopy,
  Database,
  FolderOpen,
  RefreshCw,
  Server,
  ShieldAlert,
  Stethoscope,
  XCircle,
} from "lucide-vue-next";

import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { useSettingsCopy } from "../i18n";
import type { DoctorReport, DoctorStatus, HarnessDoctorStatus } from "../types";

const props = defineProps<{
  report: DoctorReport | undefined;
  loading: boolean;
  running: boolean;
  errorMessage?: string;
}>();

const emit = defineEmits<{
  rerun: [];
}>();

const copy = useSettingsCopy();
const copied = shallowRef(false);

function badgeVariantForStatus(status: DoctorStatus | HarnessDoctorStatus): "success" | "warning" | "destructive" | "default" {
  switch (status) {
    case "healthy":
      return "success";
    case "warning":
      return "warning";
    case "error":
      return "destructive";
    default:
      return "default";
  }
}

function permissionLabel(exists: boolean, readable: boolean, writable: boolean): string {
  if (!exists) return copy.value.doctor.permissions.missing;
  if (!readable) return copy.value.doctor.permissions.unreadable;
  if (!writable) return copy.value.doctor.permissions.readOnly;
  return copy.value.doctor.permissions.readWrite;
}

function permissionBadgeVariant(exists: boolean, readable: boolean, writable: boolean): "success" | "warning" | "destructive" | "default" {
  if (!exists) return "default";
  if (!readable || !writable) return "destructive";
  return "success";
}

const formattedCheckedAt = computed(() => {
  const raw = props.report?.checkedAt;
  if (!raw) return "-";
  const date = new Date(raw);
  return Number.isNaN(date.getTime()) ? raw : date.toLocaleString();
});

async function copySanitizedReport() {
  const text = props.report?.sanitizedReport;
  if (!text) return;
  try {
    await navigator.clipboard?.writeText(text);
    copied.value = true;
    setTimeout(() => {
      copied.value = false;
    }, 2000);
  } catch {
    copied.value = false;
  }
}
</script>

<template>
  <div class="grid gap-6">
    <!-- Top action bar -->
    <div class="flex flex-wrap items-center justify-between gap-3">
      <div class="flex items-center gap-2 text-xs text-[var(--muted)]">
        <Stethoscope class="size-4 text-[var(--accent)]" aria-hidden="true" />
        <span>{{ copy.doctor.lastChecked }}: {{ formattedCheckedAt }}</span>
      </div>
      <div class="flex flex-wrap items-center gap-2">
        <Button
          v-if="report?.sanitizedReport"
          type="button"
          size="sm"
          @click="copySanitizedReport"
        >
          <ClipboardCopy class="size-3.5" aria-hidden="true" />
          <span>{{ copied ? copy.doctor.copiedReport : copy.doctor.copyReport }}</span>
        </Button>
        <Button
          type="button"
          size="sm"
          variant="primary"
          :disabled="running"
          @click="emit('rerun')"
        >
          <RefreshCw class="size-3.5" :class="running ? 'animate-spin' : ''" aria-hidden="true" />
          <span>{{ running ? copy.doctor.runningButton : copy.doctor.runButton }}</span>
        </Button>
      </div>
    </div>

    <div
      v-if="errorMessage"
      role="alert"
      class="flex items-center gap-2.5 rounded-[var(--radius-md)] border border-[var(--destructive-line)] bg-[var(--destructive-soft)] px-4 py-3 text-xs text-[var(--destructive)]"
    >
      <ShieldAlert class="size-4 shrink-0" aria-hidden="true" />
      <span>{{ errorMessage }}</span>
    </div>

    <div
      v-else-if="loading && !report"
      class="rounded-[var(--radius-md)] border border-[var(--border)] bg-[color-mix(in_srgb,var(--panel-2)_45%,transparent)] p-6 text-sm text-[var(--muted)]"
    >
      {{ copy.doctor.loading }}
    </div>

    <template v-if="report">
      <!-- Health Summary -->
      <section class="grid gap-2.5">
        <h2 class="text-xs font-semibold text-[var(--muted)]">{{ copy.doctor.summaryTitle }}</h2>
        <div class="grid grid-cols-4 gap-3 max-[680px]:grid-cols-2">
          <div class="rounded-[var(--radius-md)] border border-[var(--border)] bg-[color-mix(in_srgb,var(--panel-2)_45%,transparent)] p-3.5">
            <div class="text-xs text-[var(--muted)]">{{ copy.doctor.overallLabel }}</div>
            <div class="mt-2">
              <Badge :variant="badgeVariantForStatus(report.summary.overallStatus)">
                {{ copy.doctor.statuses[report.summary.overallStatus] }}
              </Badge>
            </div>
          </div>
          <div class="rounded-[var(--radius-md)] border border-[var(--border)] bg-[color-mix(in_srgb,var(--panel-2)_45%,transparent)] p-3.5">
            <div class="text-xs text-[var(--muted)]">{{ copy.doctor.healthyCount }}</div>
            <div class="mt-1.5 text-xl font-bold text-[var(--accent-2)]">{{ report.summary.healthy }}</div>
          </div>
          <div class="rounded-[var(--radius-md)] border border-[var(--border)] bg-[color-mix(in_srgb,var(--panel-2)_45%,transparent)] p-3.5">
            <div class="text-xs text-[var(--muted)]">{{ copy.doctor.warningsCount }}</div>
            <div class="mt-1.5 text-xl font-bold text-[var(--warning)]">{{ report.summary.warnings }}</div>
          </div>
          <div class="rounded-[var(--radius-md)] border border-[var(--border)] bg-[color-mix(in_srgb,var(--panel-2)_45%,transparent)] p-3.5">
            <div class="text-xs text-[var(--muted)]">{{ copy.doctor.errorsCount }}</div>
            <div class="mt-1.5 text-xl font-bold text-[var(--destructive)]">{{ report.summary.errors }}</div>
          </div>
        </div>

        <div class="flex flex-wrap items-center justify-between gap-4 rounded-[var(--radius-md)] border border-[var(--border)] bg-[color-mix(in_srgb,var(--panel-2)_45%,transparent)] px-4 py-3 text-xs">
          <div class="flex items-center gap-2 text-[var(--ink)]">
            <Server class="size-4 text-[var(--muted)]" aria-hidden="true" />
            <span class="font-semibold">Skill King {{ report.version }}</span>
            <span class="text-[var(--subtle)]">·</span>
            <span class="text-[var(--muted)]">{{ copy.doctor.platformLabel }}: {{ report.platform.os }}/{{ report.platform.arch }}</span>
          </div>
          <div class="flex items-center gap-2">
            <span class="text-[var(--muted)]">{{ copy.doctor.serviceLabel }}:</span>
            <Badge variant="success">{{ report.service.status }} (API v{{ report.service.apiRevision }})</Badge>
          </div>
        </div>
      </section>

      <!-- 6 Harnesses -->
      <section class="grid gap-2.5">
        <h2 class="text-xs font-semibold text-[var(--muted)]">{{ copy.doctor.harnessesTitle }}</h2>
        <div class="divide-y divide-[var(--border)] overflow-hidden rounded-[var(--radius-md)] border border-[var(--border)] bg-[color-mix(in_srgb,var(--panel-2)_45%,transparent)]">
          <div
            v-for="item in report.harnesses"
            :key="item.id"
            class="grid gap-2 p-4"
            :data-testid="`doctor-harness-${item.id}`"
          >
            <div class="flex flex-wrap items-center justify-between gap-2">
              <div class="flex items-center gap-2.5">
                <CheckCircle2 v-if="item.status === 'healthy'" class="size-4 text-[var(--accent-2)]" aria-hidden="true" />
                <XCircle v-else-if="item.status === 'error'" class="size-4 text-[var(--destructive)]" aria-hidden="true" />
                <AlertTriangle v-else-if="item.status === 'warning'" class="size-4 text-[var(--warning)]" aria-hidden="true" />
                <FolderOpen v-else class="size-4 text-[var(--muted)]" aria-hidden="true" />
                <span class="text-sm font-semibold text-[var(--ink)]">{{ item.label }}</span>
                <Badge v-if="item.usingCustomPath" variant="default">{{ copy.doctor.customBadge }}</Badge>
              </div>
              <div class="flex items-center gap-2">
                <Badge :variant="permissionBadgeVariant(item.exists, item.readable, item.writable)">
                  {{ permissionLabel(item.exists, item.readable, item.writable) }}
                </Badge>
                <Badge :variant="badgeVariantForStatus(item.status)">
                  {{ copy.doctor.statuses[item.status] }}
                </Badge>
              </div>
            </div>

            <div class="grid gap-1 pl-6 text-xs text-[var(--muted)]">
              <div class="flex flex-wrap items-center gap-1.5">
                <span>{{ copy.doctor.assetPathLabel }}:</span>
                <code class="break-all font-[var(--font-mono)] text-[var(--ink)]">{{ item.assetPath }}</code>
              </div>
              <div>{{ item.message }}</div>
              <div
                v-if="item.remediation && (item.status === 'error' || item.status === 'warning')"
                class="mt-1 rounded-[var(--radius-sm)] border border-[var(--border)] bg-[var(--panel)] px-3 py-2 text-xs text-[var(--ink)]"
              >
                <span class="font-semibold">{{ copy.doctor.remediationLabel }}:</span>
                <span class="ml-1 font-[var(--font-mono)]">{{ item.remediation }}</span>
              </div>
            </div>
          </div>
        </div>
      </section>

      <!-- Storage & DB -->
      <section class="grid gap-2.5">
        <h2 class="text-xs font-semibold text-[var(--muted)]">{{ copy.doctor.storageTitle }}</h2>
        <div class="divide-y divide-[var(--border)] overflow-hidden rounded-[var(--radius-md)] border border-[var(--border)] bg-[color-mix(in_srgb,var(--panel-2)_45%,transparent)]">
          <div
            v-for="item in report.storage"
            :key="item.id"
            class="grid gap-1.5 p-4"
            :data-testid="`doctor-storage-${item.id}`"
          >
            <div class="flex flex-wrap items-center justify-between gap-2">
              <div class="flex items-center gap-2.5">
                <Database v-if="item.kind === 'file'" class="size-4 text-[var(--muted)]" aria-hidden="true" />
                <FolderOpen v-else class="size-4 text-[var(--muted)]" aria-hidden="true" />
                <span class="text-sm font-semibold text-[var(--ink)]">{{ item.label }}</span>
              </div>
              <div class="flex items-center gap-2">
                <Badge :variant="permissionBadgeVariant(item.exists, item.readable, item.writable)">
                  {{ permissionLabel(item.exists, item.readable, item.writable) }}
                </Badge>
                <Badge :variant="badgeVariantForStatus(item.status)">
                  {{ copy.doctor.statuses[item.status] }}
                </Badge>
              </div>
            </div>

            <div class="grid gap-1 pl-6 text-xs text-[var(--muted)]">
              <code class="break-all font-[var(--font-mono)] text-[var(--ink)]">{{ item.path }}</code>
              <div>{{ item.message }}</div>
              <div
                v-if="item.remediation && item.status !== 'healthy'"
                class="mt-1 rounded-[var(--radius-sm)] border border-[var(--border)] bg-[var(--panel)] px-3 py-2 text-xs text-[var(--ink)]"
              >
                <span class="font-semibold">{{ copy.doctor.remediationLabel }}:</span>
                <span class="ml-1 font-[var(--font-mono)]">{{ item.remediation }}</span>
              </div>
            </div>
          </div>
        </div>
      </section>
    </template>
  </div>
</template>
