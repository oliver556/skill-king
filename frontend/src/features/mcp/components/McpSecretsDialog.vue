<script setup lang="ts">
import { computed, reactive, shallowRef, watch } from "vue";
import {
  AlertTriangle,
  KeyRound,
  Pencil,
  ShieldCheck,
  Trash2,
} from "lucide-vue-next";

import AppDialog from "@/components/app/AppDialog.vue";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";

import type { MCPSecretMeta } from "../api";
import { useMcpCopy } from "../i18n";
import {
  useDeleteMcpSecretMutation,
  useMcpSecretsQuery,
  useUpsertMcpSecretMutation,
} from "../queries";
import { formatMcpError, formatSecretRef, isApiErrorCode } from "../utils";

const SECRET_NAME_RE = /^[A-Z][A-Z0-9_]{1,63}$/;

const props = defineProps<{
  open: boolean;
}>();

const emit = defineEmits<{
  "update:open": [open: boolean];
}>();

const copy = useMcpCopy();

const secretsQuery = useMcpSecretsQuery(computed(() => props.open));
const upsertMutation = useUpsertMcpSecretMutation();
const deleteMutation = useDeleteMcpSecretMutation();

const editingName = shallowRef<string | null>(null);
const deletingName = shallowRef<string | null>(null);
const notice = shallowRef("");
const errorMessage = shallowRef("");

const form = reactive({
  name: "",
  value: "",
  description: "",
});

watch(
  () => props.open,
  (isOpen) => {
    if (!isOpen) return;
    notice.value = "";
    errorMessage.value = "";
    editingName.value = null;
    form.name = "";
    form.value = "";
    form.description = "";
  },
);

const vaultData = computed(() => secretsQuery.data.value);
const secrets = computed<readonly MCPSecretMeta[]>(() => vaultData.value?.secrets ?? []);
const loadError = computed(() => {
  const err = secretsQuery.error.value;
  return err ? formatMcpError(err, copy.value.secrets.loadFailed, copy.value) : "";
});
const isEditing = computed(() => editingName.value !== null);

function startEdit(secret: MCPSecretMeta) {
  errorMessage.value = "";
  notice.value = "";
  editingName.value = secret.name;
  form.name = secret.name;
  form.value = "";
  form.description = secret.description ?? "";
}

function cancelEdit() {
  editingName.value = null;
  errorMessage.value = "";
  form.name = "";
  form.value = "";
  form.description = "";
}

async function handleSave() {
  errorMessage.value = "";
  notice.value = "";
  const trimmedName = form.name.trim();
  if (!SECRET_NAME_RE.test(trimmedName)) {
    errorMessage.value = copy.value.secrets.nameInvalid;
    return;
  }
  if (!form.value) {
    errorMessage.value = copy.value.secrets.valueRequired;
    return;
  }

  try {
    await upsertMutation.mutateAsync({
      name: trimmedName,
      value: form.value,
      description: form.description.trim() || undefined,
    });
    // Always clear plaintext secret value immediately after save
    form.value = "";
    if (!isEditing.value) {
      form.name = "";
      form.description = "";
    } else {
      editingName.value = null;
      form.name = "";
      form.description = "";
    }
    notice.value = copy.value.secrets.savedNotice(trimmedName);
  } catch (err) {
    errorMessage.value = formatMcpError(err, copy.value.secrets.saveFailed, copy.value);
  }
}

async function handleDelete(secret: MCPSecretMeta) {
  errorMessage.value = "";
  notice.value = "";
  deletingName.value = secret.name;
  try {
    await deleteMutation.mutateAsync(secret.name);
    if (editingName.value === secret.name) {
      cancelEdit();
    }
    notice.value = copy.value.secrets.deletedNotice(secret.name);
  } catch (err) {
    if (isApiErrorCode(err, "secret_in_use")) {
      errorMessage.value = copy.value.secrets.inUseError(secret.name, secret.referencedBy);
    } else {
      errorMessage.value = formatMcpError(err, copy.value.secrets.deleteFailed, copy.value);
    }
  } finally {
    deletingName.value = null;
  }
}

function formatUpdatedAt(iso: string): string {
  const ts = Date.parse(iso);
  if (!Number.isFinite(ts)) return iso;
  return new Date(ts).toLocaleString();
}
</script>

<template>
  <AppDialog
    :open="open"
    :title="copy.secrets.title"
    :description="copy.secrets.description"
    :close-label="copy.close"
    size="lg"
    @update:open="emit('update:open', $event)"
  >
    <div class="grid min-w-0 gap-4">
      <!-- Vault Metadata & Security Banner -->
      <div class="grid gap-2 rounded-[var(--radius-sm)] border border-[var(--border)] bg-[var(--panel-2)] p-3 text-xs">
        <div class="flex flex-wrap items-center justify-between gap-2">
          <div class="flex min-w-0 items-center gap-2">
            <KeyRound class="size-3.5 shrink-0 text-[var(--accent)]" aria-hidden="true" />
            <span class="font-semibold text-[var(--muted)]">{{ copy.secrets.vaultPathLabel }}:</span>
            <code v-if="vaultData?.vaultPath" class="truncate font-[var(--font-mono)] text-[11px] text-[var(--ink)]" :title="vaultData.vaultPath">
              {{ vaultData.vaultPath }}
            </code>
          </div>
          <Badge v-if="vaultData" :variant="vaultData.permissionsOk ? 'success' : 'destructive'">
            <ShieldCheck v-if="vaultData.permissionsOk" class="size-3" aria-hidden="true" />
            <AlertTriangle v-else class="size-3" aria-hidden="true" />
            {{ vaultData.permissionsOk ? copy.secrets.permissionsOk : copy.secrets.permissionsInsecure }}
          </Badge>
        </div>
        <p class="text-[11px] text-[var(--muted)]">{{ copy.secrets.neverEchoedNotice }}</p>
      </div>

      <!-- Status / Error Alerts -->
      <div
        v-if="notice"
        role="status"
        class="rounded-[var(--radius-sm)] border border-[var(--accent-line)] bg-[var(--accent-soft)] px-3 py-2 text-xs text-[var(--ink)]"
      >
        {{ notice }}
      </div>

      <div
        v-if="errorMessage || loadError"
        role="alert"
        class="rounded-[var(--radius-sm)] border border-[var(--destructive-line)] bg-[var(--destructive-soft)] px-3 py-2 text-xs text-[var(--destructive)]"
      >
        {{ errorMessage || loadError }}
      </div>

      <!-- Add / Rotate Secret Form -->
      <section class="grid gap-3 rounded-[var(--radius-sm)] border border-[var(--border)] bg-[var(--panel-2)] p-3.5">
        <div class="flex flex-wrap items-center justify-between gap-2">
          <h3 class="text-xs font-bold text-[var(--ink)]">
            {{ isEditing ? copy.secrets.editHeading(editingName!) : copy.secrets.addHeading }}
          </h3>
          <Button
            v-if="isEditing"
            size="sm"
            variant="ghost"
            :disabled="upsertMutation.isPending.value"
            @click="cancelEdit"
          >
            {{ copy.secrets.cancelEdit }}
          </Button>
        </div>

        <div class="grid grid-cols-1 gap-3 sm:grid-cols-2">
          <label class="grid gap-1 text-xs text-[var(--muted)]">
            <span>{{ copy.secrets.nameLabel }}</span>
            <Input
              v-model="form.name"
              :disabled="isEditing || upsertMutation.isPending.value"
              :placeholder="copy.secrets.namePlaceholder"
              class="font-[var(--font-mono)]"
            />
            <span class="text-[11px] text-[var(--subtle)]">{{ copy.secrets.nameHint }}</span>
          </label>

          <label class="grid gap-1 text-xs text-[var(--muted)]">
            <span>{{ copy.secrets.valueLabel }}</span>
            <Input
              v-model="form.value"
              type="password"
              autocomplete="new-password"
              :disabled="upsertMutation.isPending.value"
              :placeholder="copy.secrets.valuePlaceholder"
            />
          </label>
        </div>

        <div class="flex flex-wrap items-end gap-3">
          <label class="grid min-w-[200px] flex-1 gap-1 text-xs text-[var(--muted)]">
            <span>{{ copy.secrets.descriptionLabel }}</span>
            <Input
              v-model="form.description"
              :disabled="upsertMutation.isPending.value"
              :placeholder="copy.secrets.descriptionPlaceholder"
            />
          </label>
          <Button
            variant="primary"
            :loading="upsertMutation.isPending.value"
            @click="handleSave"
          >
            {{
              upsertMutation.isPending.value
                ? copy.secrets.saving
                : isEditing
                  ? copy.secrets.updateButton
                  : copy.secrets.saveButton
            }}
          </Button>
        </div>
      </section>

      <!-- Stored Secrets Metadata List -->
      <section class="grid min-w-0 gap-2">
        <div class="flex items-center justify-between gap-2">
          <h3 class="text-xs font-bold text-[var(--muted)]">{{ copy.secrets.listHeading }}</h3>
          <Badge>{{ secrets.length }}</Badge>
        </div>

        <div v-if="secretsQuery.isPending.value" class="py-6 text-center text-xs text-[var(--muted)]">
          {{ copy.secrets.loading }}
        </div>
        <div v-else-if="secrets.length === 0" class="rounded-[var(--radius-sm)] border border-[var(--border)] bg-[var(--bg)] py-6 text-center text-xs text-[var(--muted)]">
          {{ copy.secrets.empty }}
        </div>
        <ul v-else class="m-0 grid list-none gap-2 p-0">
          <li
            v-for="secret in secrets"
            :key="secret.name"
            class="flex flex-wrap items-start justify-between gap-3 rounded-[var(--radius-sm)] border border-[var(--border)] bg-[var(--bg)] p-3 text-xs"
          >
            <div class="grid min-w-0 flex-1 gap-1">
              <div class="flex flex-wrap items-center gap-1.5">
                <strong class="font-[var(--font-mono)] text-sm text-[var(--ink)]">{{ secret.name }}</strong>
                <Badge variant="default" class="font-[var(--font-mono)] text-[11px]">
                  {{ formatSecretRef(secret.name) }}
                </Badge>
              </div>
              <p v-if="secret.description" class="text-xs text-[var(--muted)]">
                {{ secret.description }}
              </p>
              <div class="flex flex-wrap items-center gap-2 text-[11px] text-[var(--subtle)]">
                <span>{{ copy.secrets.updatedAtLabel }}: {{ formatUpdatedAt(secret.updatedAt) }}</span>
                <span>·</span>
                <span>{{ copy.secrets.referencedByLabel }}:</span>
                <template v-if="secret.referencedBy.length > 0">
                  <Badge
                    v-for="srvId in secret.referencedBy"
                    :key="srvId"
                    variant="warning"
                  >
                    {{ srvId }}
                  </Badge>
                </template>
                <span v-else>{{ copy.secrets.unreferenced }}</span>
              </div>
            </div>

            <div class="flex shrink-0 items-center gap-1.5">
              <Button
                size="sm"
                variant="outline"
                :disabled="upsertMutation.isPending.value || deletingName === secret.name"
                @click="startEdit(secret)"
              >
                <Pencil class="size-3.5" aria-hidden="true" />
                {{ copy.secrets.rotateAction }}
              </Button>
              <Button
                size="sm"
                variant="destructive"
                :loading="deletingName === secret.name"
                :disabled="upsertMutation.isPending.value"
                @click="handleDelete(secret)"
              >
                <Trash2 class="size-3.5" aria-hidden="true" />
                {{ deletingName === secret.name ? copy.secrets.deleting : copy.secrets.deleteAction }}
              </Button>
            </div>
          </li>
        </ul>
      </section>
    </div>

    <template #footer>
      <Button @click="emit('update:open', false)">{{ copy.close }}</Button>
    </template>
  </AppDialog>
</template>
