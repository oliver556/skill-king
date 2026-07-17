<script setup lang="ts">
import { shallowRef, watch } from "vue";
import { Check, Maximize2, Minimize2, Pencil, X } from "lucide-vue-next";

import { Button } from "@/components/ui/button";
import { Textarea } from "@/components/ui/textarea";
import type { SkillRecord } from "../types";
import { useAssetsCopy } from "../i18n";

interface Props {
  skill: SkillRecord;
  reading: boolean;
  editable?: boolean;
  saving?: boolean;
}

const props = withDefaults(defineProps<Props>(), { editable: false, saving: false });

const emit = defineEmits<{
  toggleReading: [];
  save: [raw: string];
}>();

const copy = useAssetsCopy();
const editing = shallowRef(false);
const draft = shallowRef(props.skill.document?.raw ?? "");

watch(
  () => props.skill.document?.raw,
  (raw) => {
    if (!editing.value) draft.value = raw ?? "";
  },
);

function startEditing() {
  draft.value = props.skill.document?.raw ?? "";
  editing.value = true;
}

function cancelEditing() {
  draft.value = props.skill.document?.raw ?? "";
  editing.value = false;
}

function saveDocument() {
  emit("save", draft.value);
  editing.value = false;
}
</script>

<template>
  <main data-slot="skill-document-panel" class="flex min-h-0 min-w-0 flex-col border-b border-[var(--border)] px-6 pb-[18px] max-[860px]:h-[360px] max-[860px]:px-[18px]" :class="{ 'h-full border-b-0 px-6 pb-6 max-[860px]:h-full max-[860px]:px-[18px] max-[860px]:pb-[18px]': reading }">
    <div class="flex min-h-[46px] shrink-0 items-center justify-between gap-4" :class="{ 'min-h-[52px]': reading }">
      <strong class="text-[13px] font-[760] text-[var(--muted)]">{{ copy.skillWorkspace.dialog.skillDocument }}</strong>
      <div class="flex items-center gap-1.5">
        <template v-if="editing">
          <Button size="icon" class="size-[34px] text-[var(--muted)]" :aria-label="copy.skillWorkspace.dialog.cancelEdit" :title="copy.skillWorkspace.dialog.cancelEdit" @click="cancelEditing"><X class="size-4" aria-hidden="true" /></Button>
          <Button size="icon" variant="primary" class="size-[34px]" :loading="saving" :aria-label="copy.skillWorkspace.dialog.saveChanges" :title="copy.skillWorkspace.dialog.saveChanges" @click="saveDocument"><Check class="size-4" aria-hidden="true" /></Button>
        </template>
        <Button v-else-if="editable" size="icon" class="size-[34px] text-[var(--muted)]" :aria-label="copy.skillWorkspace.dialog.editDocument" :title="copy.skillWorkspace.dialog.editDocument" @click="startEditing"><Pencil class="size-4" aria-hidden="true" /></Button>
        <Button size="icon" class="size-[34px] text-[var(--muted)]" :aria-label="reading ? copy.skillWorkspace.dialog.exitReading : copy.skillWorkspace.dialog.fullScreenReading" :aria-pressed="reading" :title="reading ? copy.skillWorkspace.dialog.exitReading : copy.skillWorkspace.dialog.fullScreenReading" @click="emit('toggleReading')">
          <Minimize2 v-if="reading" class="size-4" aria-hidden="true" />
          <Maximize2 v-else class="size-4" aria-hidden="true" />
        </Button>
      </div>
    </div>

    <Textarea v-if="editing" v-model="draft" class="h-0 min-h-0 flex-1 resize-none border-[var(--accent-line)] bg-[var(--bg)] p-4 font-[var(--font-mono)] text-xs leading-[1.7]" :aria-label="copy.skillWorkspace.dialog.documentContent" spellcheck="false" />
    <article v-else data-slot="skill-document-scroll" class="document-scroll h-0 min-h-0 flex-1 overflow-x-hidden overflow-y-auto rounded-[var(--radius-md)] border border-[var(--border)] bg-[color-mix(in_srgb,var(--bg)_58%,var(--panel-2))] [scrollbar-color:var(--border-strong)_transparent] [scrollbar-gutter:stable] [scrollbar-width:thin]" tabindex="0">
      <div class="px-5 pt-[18px] pb-[22px] leading-[1.72] text-[var(--muted)] [&_h3]:text-[var(--ink)] [&_h3]:text-[19px] [&_h3]:mb-3 [&_h4]:mt-[22px] [&_h4]:mb-2 [&_h4]:text-sm [&_h4]:text-[var(--ink)] [&_p]:mb-2.5 [&_ul]:mt-2 [&_ul]:grid [&_ul]:gap-1.5 [&_ul]:pl-5">
        <h3>{{ skill.name }}</h3>
        <p>{{ skill.description }}</p>
        <pre class="min-w-0 max-w-full whitespace-pre-wrap font-[var(--font-mono)] text-xs leading-[1.72] [overflow-wrap:anywhere] [word-break:break-word]">{{ skill.document?.raw }}</pre>
      </div>
    </article>
  </main>
</template>

<style scoped>
.document-scroll::-webkit-scrollbar { width: 8px; }
.document-scroll::-webkit-scrollbar-track { background: transparent; }
.document-scroll::-webkit-scrollbar-thumb { border: 2px solid transparent; border-radius: 999px; background: var(--border-strong); background-clip: padding-box; }
</style>
