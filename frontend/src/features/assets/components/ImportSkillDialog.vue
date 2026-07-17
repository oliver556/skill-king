<script setup lang="ts">
import { shallowRef, watch } from "vue";

import AppDialog from "@/components/app/AppDialog.vue";
import AppFormField from "@/components/app/AppFormField.vue";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { useAssetsCopy } from "../i18n";

const props = defineProps<{ open: boolean }>();

const emit = defineEmits<{
  close: [];
  preview: [message: string];
}>();

const copy = useAssetsCopy();
const folderPath = shallowRef("~/.skilldock/skills");
const stage = shallowRef<"path" | "preview">("path");
const candidates = ["image-to-editable-ppt", "grill-me"] as const;

watch(
  () => props.open,
  (open) => {
    if (open) stage.value = "path";
  },
);

function previewImport() {
  if (stage.value === "path") {
    stage.value = "preview";
    return;
  }
  emit("preview", copy.value.skillWorkspace.messages.importPreview);
  emit("close");
}
</script>

<template>
  <AppDialog
    :open="open"
    :title="copy.skillWorkspace.importDialog.title"
    :description="stage === 'path' ? copy.skillWorkspace.importDialog.copy : copy.skillWorkspace.importDialog.previewCopy"
    :close-label="copy.skillWorkspace.dialog.close"
    size="md"
    @update:open="!$event && emit('close')"
  >
    <template v-if="stage === 'path'">
      <AppFormField :label="copy.skillWorkspace.importDialog.folderPath" :hint="copy.skillWorkspace.importDialog.hint">
        <template #default="{ controlId, describedBy }">
          <Input :id="controlId" v-model="folderPath" :aria-describedby="describedBy" class="font-[var(--font-mono)] text-xs" />
        </template>
      </AppFormField>
    </template>
    <template v-else>
      <div class="text-[15px] font-[740] text-[var(--ink)]">{{ copy.skillWorkspace.importDialog.previewTitle(candidates.length) }}</div>
      <div class="mt-3.5 grid gap-2">
        <div v-for="candidate in candidates" :key="candidate" class="grid min-h-[58px] grid-cols-[38px_minmax(0,1fr)_auto] items-center gap-2.5 rounded-[var(--radius-sm)] border border-[var(--border)] bg-[var(--panel-2)] p-2.5 max-[480px]:grid-cols-[38px_minmax(0,1fr)] max-[480px]:[&_[data-slot=badge]]:col-start-2 max-[480px]:[&_[data-slot=badge]]:justify-self-start">
          <span class="grid size-[38px] place-items-center rounded-[9px] border border-[var(--accent-line)] bg-[var(--accent-soft)] font-[var(--font-mono)] text-[11px] font-extrabold text-[var(--accent)]">SK</span>
          <span>{{ candidate }}</span>
          <Badge variant="success">{{ copy.skillWorkspace.importDialog.candidateStatus }}</Badge>
        </div>
      </div>
    </template>

    <template #footer>
      <Button v-if="stage === 'path'" @click="emit('close')">{{ copy.skillWorkspace.importDialog.cancel }}</Button>
      <Button v-else @click="stage = 'path'">{{ copy.skillWorkspace.importDialog.back }}</Button>
      <Button variant="primary" @click="previewImport">{{ stage === 'path' ? copy.skillWorkspace.importDialog.preview : copy.skillWorkspace.importDialog.addToReview }}</Button>
    </template>
  </AppDialog>
</template>
