<script setup lang="ts">
import { computed, reactive, shallowRef, watch } from "vue";
import { KeyRound } from "lucide-vue-next";

import AppDialog from "@/components/app/AppDialog.vue";
import { Button } from "@/components/ui/button";
import { Checkbox } from "@/components/ui/checkbox";
import { Input } from "@/components/ui/input";
import { Textarea } from "@/components/ui/textarea";

import {
  MCP_HARNESS_IDS,
  type MCPSecretMeta,
  type MCPServerItem,
  type MCPTransport,
  type UpsertMCPServerRequest,
} from "../api";
import { useMcpCopy } from "../i18n";
import { formatSecretRef, harnessLabel, parseKeyValueLines } from "../utils";

const props = withDefaults(defineProps<{
  open: boolean;
  editingServer?: MCPServerItem | null;
  availableSecrets?: readonly MCPSecretMeta[];
  pending?: boolean;
  error?: string;
}>(), {
  editingServer: null,
  availableSecrets: () => [],
  pending: false,
  error: "",
});

const emit = defineEmits<{
  "update:open": [open: boolean];
  submit: [payload: UpsertMCPServerRequest];
  openSecrets: [];
}>();

const copy = useMcpCopy();
const validationError = shallowRef("");

function defaultTargets(): Record<string, boolean> {
  return {
    codex: true,
    antigravity: true,
    claude: true,
    cursor: true,
    opencode: false,
    gemini: true,
  };
}

const form = reactive({
  name: "",
  transport: "stdio" as MCPTransport,
  command: "",
  argsText: "",
  cwd: "",
  url: "",
  timeoutMsText: "",
  envText: "",
  headersText: "",
  targets: defaultTargets(),
});

const isEditing = computed(() => props.editingServer !== null);

const title = computed(() =>
  isEditing.value
    ? copy.value.upsert.editTitle(props.editingServer?.name ?? "")
    : copy.value.upsert.createTitle,
);

const displayedError = computed(() => validationError.value || props.error);

watch(
  () => [props.open, props.editingServer?.id] as const,
  ([isOpen]) => {
    if (!isOpen) return;
    validationError.value = "";
    const srv = props.editingServer;
    if (srv) {
      form.name = srv.name;
      form.transport = srv.transport;
      form.command = srv.command ?? "";
      form.argsText = (srv.args ?? []).join(" ");
      form.cwd = srv.cwd ?? "";
      form.url = srv.url ?? "";
      form.timeoutMsText = srv.timeoutMs ? String(srv.timeoutMs) : "";
      form.envText = "";
      form.headersText = "";
      const nextTargets: Record<string, boolean> = {};
      for (const hid of MCP_HARNESS_IDS) {
        nextTargets[hid] = Boolean(srv.bindings?.[hid]);
      }
      form.targets = nextTargets;
    } else {
      form.name = "";
      form.transport = "stdio";
      form.command = "";
      form.argsText = "";
      form.cwd = "";
      form.url = "";
      form.timeoutMsText = "";
      form.envText = "";
      form.headersText = "";
      form.targets = defaultTargets();
    }
  },
  { immediate: true },
);

function insertSecretPlaceholder(secretName: string) {
  const placeholder = `${secretName}=\${secret:${secretName}}`;
  if (form.transport === "http") {
    const headerEntry = `Authorization=Bearer \${secret:${secretName}}`;
    form.headersText = form.headersText.trim()
      ? `${form.headersText.trimEnd()}\n${headerEntry}`
      : headerEntry;
    return;
  }
  form.envText = form.envText.trim()
    ? `${form.envText.trimEnd()}\n${placeholder}`
    : placeholder;
}

function handleSubmit() {
  validationError.value = "";
  const name = form.name.trim();
  if (!name) {
    validationError.value = copy.value.upsert.nameRequired;
    return;
  }
  if (form.transport === "stdio" && !form.command.trim()) {
    validationError.value = copy.value.upsert.commandRequired;
    return;
  }
  if (form.transport === "http" && !form.url.trim()) {
    validationError.value = copy.value.upsert.urlRequired;
    return;
  }

  const parsedTimeout = Number.parseInt(form.timeoutMsText.trim(), 10);
  const env = parseKeyValueLines(form.envText);
  const headers = parseKeyValueLines(form.headersText);

  const payload: UpsertMCPServerRequest = {
    name,
    transport: form.transport,
    command: form.transport === "stdio" ? form.command.trim() : "",
    args:
      form.transport === "stdio" && form.argsText.trim()
        ? form.argsText.trim().split(/\s+/)
        : [],
    url: form.transport === "http" ? form.url.trim() : "",
    targets: { ...form.targets },
  };

  if (form.transport === "stdio" && form.cwd.trim()) {
    payload.cwd = form.cwd.trim();
  }
  if (Number.isFinite(parsedTimeout) && parsedTimeout > 0) {
    payload.timeoutMs = parsedTimeout;
  }
  if (Object.keys(env).length > 0) {
    payload.env = env;
  }
  if (form.transport === "http" && Object.keys(headers).length > 0) {
    payload.headers = headers;
  }

  emit("submit", payload);
}
</script>

<template>
  <AppDialog
    :open="open"
    :title="title"
    :description="copy.upsert.description"
    :close-label="copy.close"
    size="lg"
    @update:open="!pending && emit('update:open', $event)"
  >
    <div class="grid gap-3.5">
      <div
        v-if="displayedError"
        role="alert"
        class="rounded-[var(--radius-sm)] border border-[var(--destructive-line)] bg-[var(--destructive-soft)] px-3 py-2 text-xs text-[var(--destructive)]"
      >
        {{ displayedError }}
      </div>

      <div class="grid grid-cols-1 gap-3 sm:grid-cols-2">
        <label class="grid gap-1 text-xs text-[var(--muted)]">
          <span>{{ copy.upsert.nameLabel }}</span>
          <Input
            v-model="form.name"
            :disabled="isEditing || pending"
            :placeholder="copy.upsert.namePlaceholder"
          />
        </label>

        <div class="grid gap-1 text-xs text-[var(--muted)]">
          <span>{{ copy.upsert.transportLabel }}</span>
          <div class="flex gap-2">
            <Button
              size="sm"
              class="flex-1"
              :variant="form.transport === 'stdio' ? 'primary' : 'outline'"
              :aria-pressed="form.transport === 'stdio'"
              :disabled="pending"
              @click="form.transport = 'stdio'"
            >
              stdio
            </Button>
            <Button
              size="sm"
              class="flex-1"
              :variant="form.transport === 'http' ? 'primary' : 'outline'"
              :aria-pressed="form.transport === 'http'"
              :disabled="pending"
              @click="form.transport = 'http'"
            >
              http
            </Button>
          </div>
        </div>
      </div>

      <template v-if="form.transport === 'stdio'">
        <div class="grid grid-cols-1 gap-3 sm:grid-cols-2">
          <label class="grid gap-1 text-xs text-[var(--muted)]">
            <span>{{ copy.upsert.commandLabel }}</span>
            <Input
              v-model="form.command"
              :disabled="pending"
              :placeholder="copy.upsert.commandPlaceholder"
            />
          </label>
          <label class="grid gap-1 text-xs text-[var(--muted)]">
            <span>{{ copy.upsert.argsLabel }}</span>
            <Input
              v-model="form.argsText"
              :disabled="pending"
              :placeholder="copy.upsert.argsPlaceholder"
            />
          </label>
        </div>

        <div class="grid grid-cols-1 gap-3 sm:grid-cols-2">
          <label class="grid gap-1 text-xs text-[var(--muted)]">
            <span>{{ copy.upsert.cwdLabel }}</span>
            <Input
              v-model="form.cwd"
              :disabled="pending"
              :placeholder="copy.upsert.cwdPlaceholder"
            />
          </label>
          <label class="grid gap-1 text-xs text-[var(--muted)]">
            <span>{{ copy.upsert.timeoutLabel }}</span>
            <Input
              v-model="form.timeoutMsText"
              :disabled="pending"
              :placeholder="copy.upsert.timeoutPlaceholder"
            />
          </label>
        </div>
      </template>

      <template v-else>
        <div class="grid grid-cols-1 gap-3 sm:grid-cols-2">
          <label class="grid gap-1 text-xs text-[var(--muted)]">
            <span>{{ copy.upsert.urlLabel }}</span>
            <Input
              v-model="form.url"
              :disabled="pending"
              :placeholder="copy.upsert.urlPlaceholder"
            />
          </label>
          <label class="grid gap-1 text-xs text-[var(--muted)]">
            <span>{{ copy.upsert.timeoutLabel }}</span>
            <Input
              v-model="form.timeoutMsText"
              :disabled="pending"
              :placeholder="copy.upsert.timeoutPlaceholder"
            />
          </label>
        </div>
      </template>

      <p
        v-if="isEditing"
        class="rounded-[var(--radius-sm)] border border-[var(--border)] bg-[var(--panel-2)] px-3 py-2 text-xs text-[var(--muted)]"
      >
        {{ copy.upsert.editSecretHint }}
      </p>

      <!-- Secret Vault Placeholder Syntax & Quick Insert -->
      <section class="grid gap-2 rounded-[var(--radius-sm)] border border-[var(--accent-line)]/60 bg-[var(--accent-soft)]/40 p-3 text-xs">
        <div class="flex flex-wrap items-center justify-between gap-2">
          <div class="flex items-center gap-1.5 font-semibold text-[var(--ink)]">
            <KeyRound class="size-3.5 shrink-0 text-[var(--accent)]" aria-hidden="true" />
            <span>{{ copy.upsert.insertVaultSecretLabel }}</span>
          </div>
          <Button size="sm" variant="ghost" :disabled="pending" @click="emit('openSecrets')">
            {{ copy.upsert.openSecretVault }}
          </Button>
        </div>
        <p class="text-[11px] text-[var(--muted)]">{{ copy.upsert.secretSyntaxHint }}</p>
        <div v-if="availableSecrets.length > 0" class="flex flex-wrap gap-1.5">
          <Button
            v-for="secret in availableSecrets"
            :key="secret.name"
            size="sm"
            variant="outline"
            class="min-h-7 px-2 font-[var(--font-mono)] text-[11px]"
            :disabled="pending"
            @click="insertSecretPlaceholder(secret.name)"
          >
            + {{ formatSecretRef(secret.name) }}
          </Button>
        </div>
        <p v-else class="text-[11px] text-[var(--subtle)]">
          {{ copy.upsert.insertVaultSecretEmpty }}
        </p>
      </section>

      <div class="grid grid-cols-1 gap-3 sm:grid-cols-2">
        <label class="grid gap-1 text-xs text-[var(--muted)]">
          <span>{{ copy.upsert.envLabel }}</span>
          <Textarea
            v-model="form.envText"
            class="min-h-[80px] font-[var(--font-mono)] text-xs"
            :disabled="pending"
            :placeholder="copy.upsert.envPlaceholder"
          />
        </label>

        <label v-if="form.transport === 'http'" class="grid gap-1 text-xs text-[var(--muted)]">
          <span>{{ copy.upsert.headersLabel }}</span>
          <Textarea
            v-model="form.headersText"
            class="min-h-[80px] font-[var(--font-mono)] text-xs"
            :disabled="pending"
            :placeholder="copy.upsert.headersPlaceholder"
          />
        </label>
      </div>

      <section class="grid gap-2 rounded-[var(--radius-sm)] border border-[var(--border)] bg-[var(--panel-2)] p-3">
        <span class="text-xs font-bold text-[var(--muted)]">{{ copy.upsert.targetsLabel }}</span>
        <div class="grid grid-cols-2 gap-2.5 sm:grid-cols-3">
          <label
            v-for="hid in MCP_HARNESS_IDS"
            :key="hid"
            class="inline-flex cursor-pointer items-center gap-2 text-xs text-[var(--ink)]"
          >
            <Checkbox
              :disabled="pending"
              :model-value="Boolean(form.targets[hid])"
              @update:model-value="form.targets[hid] = Boolean($event)"
            />
            <span>{{ harnessLabel(hid, copy) }}</span>
          </label>
        </div>
      </section>
    </div>

    <template #footer>
      <div class="flex w-full justify-end gap-2">
        <Button :disabled="pending" @click="emit('update:open', false)">
          {{ copy.cancel }}
        </Button>
        <Button variant="primary" :loading="pending" @click="handleSubmit">
          {{ pending ? copy.upsert.generating : copy.upsert.previewPlan }}
        </Button>
      </div>
    </template>
  </AppDialog>
</template>
