<script setup lang="ts">
import { computed, onScopeDispose, shallowRef, watch } from "vue";
import { useRouter } from "vue-router";

import { useCommonCopy } from "@/i18n";
import { Loader2, Trash2, X } from "lucide-vue-next";

import { Button } from "@/components/ui/button";
import { useClientsQuery } from "@/features/clients/queries";
import { clientPresenceFromList } from "@/features/clients/types";

import { useAssetsCopy } from "../i18n";
import {
  useApplyPlanMutation,
  useCreateAdoptPlanMutation,
  useCreateBindPlanMutation,
  useCreateCopyPlanMutation,
  useCreateDeletePlanMutation,
  useCreateEditPlanMutation,
  useCreateUnbindPlanMutation,
  useCreateUpdatePlanMutation,
  useUpdateSkillSourceMutation,
} from "../skills/mutations";
import type { SkillPlanDto, SkillUpdatePlanRequestDto } from "../skills/plans";
import { useScanSkillsMutation, useSkillDetailQuery, useSkillsQuery } from "../skills/queries";
import {
  isSkillAvailableOn,
  mapSkillDetailToRecord,
  mapSkillScanToSources,
  skillBindingCoverage,
  skillScanCount,
} from "../skills/viewMappers";
import type { SkillListView, SkillSourceUpdateRequestDto } from "../skills/types";
import {
  type SkillBindingRequest,
  type SkillGrouping,
  type SkillLayout,
  type SkillPlatformFilter,
  type SkillRecord,
  type SkillSort,
  type SkillSource,
  type SkillSourceAction,
  type SkillStatusFilter,
  type SkillWorkspaceState,
} from "../types";
import ImportSkillDialog from "./ImportSkillDialog.vue";
import SkillDetailDialog from "./SkillDetailDialog.vue";
import SkillDeleteDialog from "./SkillDeleteDialog.vue";
import SkillSourceGroup from "./SkillSourceGroup.vue";
import SkillWorkspaceControls from "./SkillWorkspaceControls.vue";
import SkillWorkspaceHeader from "./SkillWorkspaceHeader.vue";
import SkillUpdateDialog from "./SkillUpdateDialog.vue";

interface Props {
  state: SkillWorkspaceState;
  importRequested: boolean;
  requestedSkillId?: string;
}

const props = defineProps<Props>();
const router = useRouter();

const emit = defineEmits<{
  setState: [state: SkillWorkspaceState];
  closeImport: [];
  clearRequestedSkill: [];
}>();

const copy = useAssetsCopy();
const common = useCommonCopy();
const searchQuery = shallowRef("");
const layout = shallowRef<SkillLayout>("list");
const grouping = shallowRef<SkillGrouping>("source");
const statusFilter = shallowRef<SkillStatusFilter>("all");
const platformFilter = shallowRef<SkillPlatformFilter>("all");
const sortBy = shallowRef<SkillSort>("name");
const collapsedSources = shallowRef<ReadonlySet<string>>(new Set(["local"]));
const selectedIds = shallowRef<ReadonlySet<string>>(new Set());
const selectedSkillId = shallowRef<string | null>(null);
const pendingBindingRequest = shallowRef<SkillBindingRequest | null>(null);
const importDialogOpen = shallowRef(false);
const toastMessage = shallowRef("");
const toastTone = shallowRef<"success" | "error">("success");
const updatePlan = shallowRef<SkillPlanDto | null>(null);
const deleteDialogSkill = shallowRef<SkillRecord | null>(null);
let toastTimer: number | undefined;

const listView = computed<SkillListView>(() => props.state === "in-use" ? "managed" : "review");
const managedSkillsQuery = useSkillsQuery("managed");
const reviewSkillsQuery = useSkillsQuery("review");
const clientsQuery = useClientsQuery();
const skillsQuery = computed(() => listView.value === "managed" ? managedSkillsQuery : reviewSkillsQuery);
const detailQuery = useSkillDetailQuery(selectedSkillId);
const scanSkillsMutation = useScanSkillsMutation();
const createAdoptPlanMutation = useCreateAdoptPlanMutation();
const createBindPlanMutation = useCreateBindPlanMutation();
const createUnbindPlanMutation = useCreateUnbindPlanMutation();
const createCopyPlanMutation = useCreateCopyPlanMutation();
const createEditPlanMutation = useCreateEditPlanMutation();
const createDeletePlanMutation = useCreateDeletePlanMutation();
const createUpdatePlanMutation = useCreateUpdatePlanMutation();
const updateSkillSourceMutation = useUpdateSkillSourceMutation();
const applyPlanMutation = useApplyPlanMutation();
const busyMessage = shallowRef("");
const bulkOperating = shallowRef(false);
const adoptPending = computed(() => createAdoptPlanMutation.isPending.value || applyPlanMutation.isPending.value);
const managedCount = computed(() => skillScanCount(managedSkillsQuery.data.value));
const reviewCount = computed(() => skillScanCount(reviewSkillsQuery.data.value));
const sources = computed(() => mapSkillScanToSources(skillsQuery.value.data.value));
const clientPresence = computed(() => clientPresenceFromList(clientsQuery.data.value));
const allSkills = computed(() => sources.value.flatMap((source) => source.skills));
const existingCustomGroups = computed(() => {
  const groups = new Set<string>();
  for (const source of mapSkillScanToSources(managedSkillsQuery.data.value)) {
    for (const skill of source.skills) {
      const g = skill.customGroup?.trim();
      if (g) groups.add(g);
    }
  }
  return [...groups].sort((a, b) => a.localeCompare(b));
});
const partialCount = computed(() => allSkills.value.filter((skill) => {
  const coverage = skillBindingCoverage(skill);
  return coverage.enabled > 0 && coverage.enabled < coverage.actionable;
}).length);

function statusMatches(skill: SkillRecord): boolean {
  if (statusFilter.value === "all") return true;
  const coverage = skillBindingCoverage(skill);
  if (statusFilter.value === "enabled") return coverage.actionable > 0 && coverage.enabled === coverage.actionable;
  if (statusFilter.value === "disabled") return skill.availabilityState === "none" || coverage.enabled === 0;
  return coverage.enabled > 0 && coverage.enabled < coverage.actionable;
}

function filterMatches(skill: SkillRecord): boolean {
  const query = searchQuery.value.trim().toLocaleLowerCase();
  const matchesQuery = !query || [skill.name, skill.description, skill.sourceName, skill.repositoryLabel ?? ""].some((value) => value.toLocaleLowerCase().includes(query));
  const matchesPlatform = platformFilter.value === "all" || isSkillAvailableOn(skill, platformFilter.value);
  return matchesQuery && matchesPlatform && statusMatches(skill);
}

function sortSkills(skills: readonly SkillRecord[]): SkillRecord[] {
  return [...skills].sort((left, right) => {
    if (sortBy.value === "name") return left.name.localeCompare(right.name);
    if (sortBy.value === "recent") return right.updatedRank - left.updatedRank;
    return skillBindingCoverage(right).enabled - skillBindingCoverage(left).enabled || left.name.localeCompare(right.name);
  });
}

const visibleSources = computed<readonly SkillSource[]>(() =>
  sources.value
    .map((source) => ({ ...source, skills: sortSkills(source.skills.filter(filterMatches)) }))
    .filter((source) => source.skills.length > 0)
    .sort((left, right) => (left.repositoryLabel ?? left.name).localeCompare(right.repositoryLabel ?? right.name)),
);
const resultCount = computed(() => visibleSources.value.reduce((total, source) => total + source.skills.length, 0));
const selectedSummary = computed(() => allSkills.value.find((skill) => skill.id === selectedSkillId.value) ?? null);
const selectedDetail = computed(() => {
  const detail = detailQuery.data.value;
  return detail && detail.id === selectedSkillId.value ? mapSkillDetailToRecord(detail) : null;
});
const selectedSkill = computed(() => selectedDetail.value ?? selectedSummary.value);
const dialogPhase = computed<"loading" | "detail" | null>(() => {
  if (!selectedSkillId.value) return null;
  if (detailQuery.isPending.value) return "loading";
  return selectedDetail.value ? "detail" : null;
});
const listErrorMessage = computed(() => {
  const error = skillsQuery.value.error.value;
  return error instanceof Error && error.message
    ? error.message
    : copy.value.skillWorkspace.list.errorCopy;
});

function setState(state: SkillWorkspaceState) {
  emit("setState", state);
}

function toggleSource(sourceId: string) {
  const next = new Set(collapsedSources.value);
  if (next.has(sourceId)) next.delete(sourceId);
  else next.add(sourceId);
  collapsedSources.value = next;
}

function toggleSelection(skillId: string) {
  const next = new Set(selectedIds.value);
  if (next.has(skillId)) next.delete(skillId);
  else next.add(skillId);
  selectedIds.value = next;
}

function openSkill(skillId: string) {
  selectedSkillId.value = skillId;
}

function closeSkillDialog() {
  const clearRequested = Boolean(props.requestedSkillId && selectedSkillId.value === props.requestedSkillId);
  selectedSkillId.value = null;
  if (clearRequested) emit("clearRequestedSkill");
}

function planErrorMessage(error: unknown, fallback: string): string {
  return error instanceof Error && error.message ? error.message : fallback;
}

function requestAdoptPlan() {
  const skill = selectedSkill.value;
  if (adoptPending.value || !skill || skill.managementState !== "candidate") return;
  void createAdoptPlan(skill);
}

async function createAdoptPlan(skill: SkillRecord) {
  if (adoptPending.value || skill.managementState !== "candidate") return;

  try {
    const plan = await createAdoptPlanMutation.mutateAsync({
      skillId: skill.id,
      request: { expectedContentHash: skill.contentHash },
    });
    if (!plan.canApply) {
      showToast(copy.value.skillWorkspace.messages.planApplyFailed, "error");
      return;
    }
    await applyPlanMutation.mutateAsync({ planId: plan.id, skipBackup: true });
    showToast(copy.value.skillWorkspace.messages.adopted(skill.name));
  } catch (error) {
    void error;
    showToast(copy.value.skillWorkspace.messages.adoptFailed, "error");
  }
}

async function handleUpdateSource(request: SkillSourceUpdateRequestDto, successMessage: string) {
  const skill = selectedSkill.value;
  if (!skill || skill.managementState !== "managed") return;
  busyMessage.value = "正在更新来源归属…";
  try {
    await updateSkillSourceMutation.mutateAsync({ skillId: skill.id, request });
    showToast(successMessage);
  } catch (error) {
    showToast(planErrorMessage(error, "更新来源失败"), "error");
  } finally {
    busyMessage.value = "";
  }
}

async function saveManagedDocument(raw: string) {
  const skill = selectedSkill.value;
  if (!skill || skill.managementState !== "managed") return;
  try {
    const plan = await createEditPlanMutation.mutateAsync({
      skillId: skill.id,
      request: { expectedContentHash: skill.contentHash, documentRaw: raw },
    });
    await applyPlanMutation.mutateAsync(plan.id);
    showToast(copy.value.skillWorkspace.messages.edited(skill.name));
  } catch (error) {
    showToast(planErrorMessage(error, copy.value.skillWorkspace.messages.editFailed), "error");
  }
}

function openDeleteDialog(target?: SkillRecord) {
  const skill = target ?? selectedSkill.value;
  if (!skill || (skill.managementState !== "managed" && skill.managementState !== "candidate")) return;
  deleteDialogSkill.value = skill;
}

function closeDeleteDialog() {
  if (createDeletePlanMutation.isPending.value || applyPlanMutation.isPending.value) return;
  deleteDialogSkill.value = null;
}

async function deleteManagedSkill(skill: SkillRecord, options?: { skipBackup?: boolean }) {
  if (!skill || (skill.managementState !== "managed" && skill.managementState !== "candidate")) return;
  const skipBackup = options?.skipBackup ?? false;
  busyMessage.value = `正在删除 ${skill.name}…`;
  try {
    const plan = await createDeletePlanMutation.mutateAsync({
      skillId: skill.id,
      request: { expectedContentHash: skill.contentHash },
    });
    if (!plan.canApply) {
      showToast(copy.value.skillWorkspace.messages.planApplyFailed, "error");
      return;
    }
    await applyPlanMutation.mutateAsync({ planId: plan.id, skipBackup });
    deleteDialogSkill.value = null;
    if (selectedSkillId.value === skill.id) {
      closeSkillDialog();
    }
    showToast(skipBackup ? `已直接删除 ${skill.name}` : copy.value.skillWorkspace.messages.deleted(skill.name));
  } catch (error) {
    showToast(planErrorMessage(error, copy.value.skillWorkspace.messages.deleteFailed), "error");
  } finally {
    busyMessage.value = "";
  }
}

async function copyPluginSkill() {
  const skill = selectedSkill.value;
  if (!skill || skill.managementState !== "plugin_component") return;
  try {
    const plan = await createCopyPlanMutation.mutateAsync({
      skillId: skill.id,
      request: { expectedContentHash: skill.contentHash },
    });
    if (!plan.canApply) {
      showToast(copy.value.skillWorkspace.messages.planApplyFailed, "error");
      return;
    }
    await applyPlanMutation.mutateAsync(plan.id);
    closeSkillDialog();
    showToast(copy.value.skillWorkspace.messages.copied(skill.name));
  } catch (error) {
    showToast(planErrorMessage(error, copy.value.skillWorkspace.messages.copyFailed), "error");
  }
}

async function createUpdateReview(strategy: SkillUpdatePlanRequestDto["strategy"] = "merge") {
  const skill = selectedSkill.value;
  if (!skill || skill.managementState !== "managed") return;
  try {
    updatePlan.value = await createUpdatePlanMutation.mutateAsync({
      skillId: skill.id,
      request: { expectedContentHash: skill.contentHash, strategy },
    });
  } catch (error) {
    showToast(planErrorMessage(error, copy.value.skillWorkspace.messages.updateFailed), "error");
  }
}

async function applyUpdateReview() {
  const plan = updatePlan.value;
  if (!plan?.canApply) return;
  try {
    await applyPlanMutation.mutateAsync(plan.id);
    updatePlan.value = null;
    const name = selectedSkill.value?.name ?? "Skill";
    if (plan.updateStrategy === "restore_upstream") showToast(copy.value.skillWorkspace.messages.restored(name));
    else if (plan.updateStrategy === "reconnect_upstream") showToast(copy.value.skillWorkspace.messages.reconnected(name));
    else if (plan.updateStrategy === "keep_local_detach") showToast(copy.value.skillWorkspace.messages.detached(name));
    else showToast(copy.value.skillWorkspace.messages.updated(name));
  } catch (error) {
    showToast(planErrorMessage(error, copy.value.skillWorkspace.messages.updateFailed), "error");
  }
}

async function createBindingPlan(request: SkillBindingRequest) {
  const skill = selectedSkill.value;
  if (pendingBindingRequest.value || applyPlanMutation.isPending.value || !skill || skill.managementState !== "managed") return;

  pendingBindingRequest.value = request;
  try {
    const plan = request.kind === "bind"
      ? await createBindPlanMutation.mutateAsync({
          skillId: skill.id,
          request: {
            harness: request.harness,
            scope: "user",
            expectedContentHash: skill.contentHash,
          },
        })
      : await createUnbindPlanMutation.mutateAsync({
          skillId: skill.id,
          request: {
            harness: request.harness,
            scope: request.scope,
            expectedContentHash: skill.contentHash,
          },
        });
    if (!plan.canApply) {
      showToast(copy.value.skillWorkspace.messages.planApplyFailed, "error");
      return;
    }
    await applyPlanMutation.mutateAsync(plan.id);
    showToast(copy.value.skillWorkspace.messages.planApplied(skill.name));
  } catch (error) {
    showToast(planErrorMessage(error, copy.value.skillWorkspace.messages.planApplyFailed), "error");
  } finally {
    pendingBindingRequest.value = null;
  }
}

function closeImportDialog() {
  importDialogOpen.value = false;
  if (props.importRequested) emit("closeImport");
}

function showToast(message: string, tone: "success" | "error" = "success") {
  toastMessage.value = message;
  toastTone.value = tone;
  if (toastTimer) window.clearTimeout(toastTimer);
  toastTimer = window.setTimeout(() => {
    toastMessage.value = "";
  }, 2800);
}

function handleSourceAction(action: SkillSourceAction, source: SkillSource) {
  if (action === "plugin" && source.pluginId) {
    void router.push(`/plugins/${source.pluginId}`);
  }
}

function clearFilters() {
  searchQuery.value = "";
  statusFilter.value = "all";
  platformFilter.value = "all";
  sortBy.value = "name";
}

async function runDiscovery() {
  showToast(copy.value.skillWorkspace.messages.discoveryStarted);
  try {
    await scanSkillsMutation.mutateAsync(undefined);
  } catch (error) {
    showToast(
      error instanceof Error && error.message
        ? error.message
        : copy.value.skillWorkspace.messages.discoveryFailed,
      "error",
    );
  }
}

async function bulkAdoptSelected() {
  if (bulkOperating.value) return;
  const targets = allSkills.value.filter((s) => selectedIds.value.has(s.id) && s.managementState === "candidate");
  if (targets.length === 0) return;
  bulkOperating.value = true;
  let succeeded = 0;
  try {
    for (let i = 0; i < targets.length; i += 1) {
      const skill = targets[i];
      busyMessage.value = `正在接管 Skill (${i + 1}/${targets.length})：${skill.name}…`;
      try {
        const plan = await createAdoptPlanMutation.mutateAsync({
          skillId: skill.id,
          request: { expectedContentHash: skill.contentHash },
        });
        if (plan.canApply) {
          await applyPlanMutation.mutateAsync({ planId: plan.id, skipBackup: true });
          succeeded += 1;
        }
      } catch {
        // continue with remaining skills
      }
    }
    selectedIds.value = new Set();
    showToast(`批量接管完成：成功 ${succeeded}/${targets.length} 个 Skill`);
  } finally {
    bulkOperating.value = false;
    busyMessage.value = "";
  }
}

async function bulkSetBindingSelected(enable: boolean) {
  if (bulkOperating.value) return;
  const targets = allSkills.value.filter((s) => selectedIds.value.has(s.id) && s.managementState === "managed");
  if (targets.length === 0) return;
  const installedHarnesses = (Object.entries(clientPresence.value) as [SkillBindingRequest["harness"], boolean][])
    .filter(([, installed]) => installed)
    .map(([harness]) => harness);
  bulkOperating.value = true;
  let ops = 0;
  try {
    for (let i = 0; i < targets.length; i += 1) {
      const skill = targets[i];
      busyMessage.value = `正在${enable ? "启用" : "停用"} Skill (${i + 1}/${targets.length})：${skill.name}…`;
      for (const harness of installedHarnesses) {
        const currentlyOn = skill.harnesses.includes(harness);
        if (currentlyOn === enable) continue;
        try {
          const plan = enable
            ? await createBindPlanMutation.mutateAsync({
              skillId: skill.id,
              request: { harness, scope: "user", expectedContentHash: skill.contentHash },
            })
            : await createUnbindPlanMutation.mutateAsync({
              skillId: skill.id,
              request: { harness, scope: "user", expectedContentHash: skill.contentHash },
            });
          if (plan.canApply) {
            await applyPlanMutation.mutateAsync({ planId: plan.id, skipBackup: true });
            ops += 1;
          }
        } catch {
          // continue
        }
      }
    }
    selectedIds.value = new Set();
    showToast(`批量${enable ? "启用" : "停用"}完成：已应用 ${ops} 项绑定变更`);
  } finally {
    bulkOperating.value = false;
    busyMessage.value = "";
  }
}

async function bulkDeleteSelected(skipBackup = true) {
  if (bulkOperating.value) return;
  const targets = allSkills.value.filter(
    (s) => selectedIds.value.has(s.id) && (s.managementState === "managed" || s.managementState === "candidate"),
  );
  if (targets.length === 0) return;
  bulkOperating.value = true;
  let deleted = 0;
  try {
    for (let i = 0; i < targets.length; i += 1) {
      const skill = targets[i];
      busyMessage.value = `正在删除 Skill (${i + 1}/${targets.length})：${skill.name}…`;
      try {
        const plan = await createDeletePlanMutation.mutateAsync({
          skillId: skill.id,
          request: { expectedContentHash: skill.contentHash },
        });
        if (plan.canApply) {
          await applyPlanMutation.mutateAsync({ planId: plan.id, skipBackup });
          deleted += 1;
        }
      } catch {
        // continue
      }
    }
    selectedIds.value = new Set();
    showToast(skipBackup ? `批量删除完成：已直接删除 ${deleted} 个 Skill` : `批量删除完成：已备份并删除 ${deleted} 个 Skill`);
  } finally {
    bulkOperating.value = false;
    busyMessage.value = "";
  }
}

function notifyPlanUnavailable() {
  showToast("Plan not connected", "error");
}

watch(
  () => props.state,
  () => {
    pendingBindingRequest.value = null;
    updatePlan.value = null;
    deleteDialogSkill.value = null;
    closeSkillDialog();
    importDialogOpen.value = false;
    selectedIds.value = new Set();
  },
);

watch(
  () => props.importRequested,
  (requested) => {
    if (requested) importDialogOpen.value = true;
  },
  { immediate: true },
);

watch(
  [() => props.requestedSkillId, () => skillsQuery.value.data.value, () => skillsQuery.value.isPending.value],
  ([requestedSkillId, scan, pending]) => {
    if (!requestedSkillId) return;
    const exists = mapSkillScanToSources(scan).some((source) => source.skills.some((skill) => skill.id === requestedSkillId));
    if (exists) selectedSkillId.value = requestedSkillId;
    else if (!pending) emit("clearRequestedSkill");
  },
  { immediate: true },
);

watch(
  () => detailQuery.error.value,
  (error) => {
    if (error && selectedSkillId.value) {
      showToast(planErrorMessage(error, copy.value.skillWorkspace.messages.detailLoadFailed), "error");
    }
  },
);

onScopeDispose(() => {
  if (toastTimer) window.clearTimeout(toastTimer);
});
</script>

<template>
  <div class="grid content-start">
    <SkillDetailDialog
      v-if="dialogPhase !== null && selectedSkill"
      :inline="true"
      :phase="dialogPhase"
      :skill="selectedSkill"
      :existing-groups="existingCustomGroups"
      :source-update-pending="updateSkillSourceMutation.isPending.value"
      :clients="clientPresence"
      :adopt-pending="adoptPending"
      :pending-binding-request="pendingBindingRequest"
      :edit-pending="createEditPlanMutation.isPending.value || applyPlanMutation.isPending.value"
      :copy-pending="createCopyPlanMutation.isPending.value || applyPlanMutation.isPending.value"
      :update-pending="createUpdatePlanMutation.isPending.value"
      :delete-pending="createDeletePlanMutation.isPending.value || applyPlanMutation.isPending.value"
      @close="closeSkillDialog"
      @notify="showToast"
      @adopt="requestAdoptPlan"
      @binding-request="createBindingPlan"
      @save-document="saveManagedDocument"
      @copy-independent="copyPluginSkill"
      @check-update="createUpdateReview('merge')"
      @restore-upstream="createUpdateReview('restore_upstream')"
      @detach-upstream="createUpdateReview('keep_local_detach')"
      @reconnect-upstream="createUpdateReview('reconnect_upstream')"
      @delete-request="openDeleteDialog()"
      @update-source="handleUpdateSource"
    />

    <template v-else>
    <SkillWorkspaceHeader
      :state="state"
      :skill-count="allSkills.length"
      :partial-count="partialCount"
      :source-count="sources.length"
      :managed-count="managedCount"
      :review-count="reviewCount"
      @set-state="setState"
      @import-folder="importDialogOpen = true"
    />

    <SkillWorkspaceControls
        v-model:search="searchQuery"
        v-model:layout="layout"
        v-model:grouping="grouping"
        v-model:status="statusFilter"
        v-model:platform="platformFilter"
        v-model:sort="sortBy"
        :result-count="resultCount"
        :source-count="visibleSources.length"
    />

    <section
        v-if="skillsQuery.isPending.value"
        class="grid justify-items-center gap-3.5 rounded-[var(--radius-lg)] border border-[var(--border)] bg-[var(--panel)] px-[18px] py-[42px] text-center"
        :class="state === 'review' ? 'min-h-[360px]' : 'min-h-[280px]'"
        role="status"
        aria-live="polite"
    >
        <div class="grid size-[58px] place-items-center rounded-[15px] border border-[var(--accent-line)] bg-[var(--accent-soft)] font-[var(--font-mono)] text-xl font-extrabold text-[var(--accent)]">SK</div>
        <h2 class="text-lg">{{ copy.skillWorkspace.list.loadingTitle }}</h2>
        <p class="max-w-[52ch] text-[var(--muted)]">{{ copy.skillWorkspace.list.loadingCopy }}</p>
    </section>

    <section
        v-else-if="skillsQuery.isError.value"
        class="grid justify-items-center gap-3.5 rounded-[var(--radius-lg)] border border-[var(--border)] bg-[var(--panel)] px-[18px] py-[42px] text-center"
        :class="state === 'review' ? 'min-h-[360px]' : 'min-h-[280px]'"
        role="alert"
    >
        <div class="grid size-[58px] place-items-center rounded-[15px] border border-[var(--accent-line)] bg-[var(--accent-soft)] font-[var(--font-mono)] text-xl font-extrabold text-[var(--accent)]">SK</div>
        <h2 class="text-lg">{{ copy.skillWorkspace.list.errorTitle }}</h2>
        <p class="max-w-[52ch] text-[var(--muted)]">{{ listErrorMessage }}</p>
    </section>

    <section
        v-else-if="resultCount > 0"
        class="grid gap-3"
        :class="{ 'gap-2': grouping === 'none', 'grid-cols-3 gap-2.5 max-[1200px]:grid-cols-2 max-[680px]:grid-cols-1': grouping === 'none' && layout === 'card' }"
        :aria-label="copy.skillWorkspace.controls.resultsAria"
    >
        <SkillSourceGroup
          v-for="source in visibleSources"
          :key="source.id"
          :source="source"
          :layout="layout"
          :show-header="grouping === 'source'"
          :collapsed="grouping === 'source' && collapsedSources.has(source.id)"
          :selected-ids="selectedIds"
          @toggle-group="toggleSource"
          @toggle-selection="toggleSelection"
          @open-skill="openSkill"
          @source-action="handleSourceAction"
        />
    </section>

    <section v-else-if="state === 'review'" class="grid min-h-[360px] justify-items-center gap-3.5 rounded-[var(--radius-lg)] border border-[var(--border)] bg-[var(--panel)] px-[18px] py-[42px] text-center">
        <div class="grid size-[58px] place-items-center rounded-[15px] border border-[var(--accent-line)] bg-[var(--accent-soft)] font-[var(--font-mono)] text-xl font-extrabold text-[var(--accent)]">SK</div>
        <h2 class="text-lg">{{ copy.skillWorkspace.review.title }}</h2>
        <p class="max-w-[52ch] text-[var(--muted)]">{{ copy.skillWorkspace.review.copy }}</p>
        <Button variant="primary" :loading="scanSkillsMutation.isPending.value" @click="runDiscovery">{{ common.actions.runDiscovery }}</Button>
    </section>

    <section v-else class="grid min-h-[280px] justify-items-center gap-3.5 rounded-[var(--radius-lg)] border border-[var(--border)] bg-[var(--panel)] px-[18px] py-[42px] text-center">
        <div class="grid size-[58px] place-items-center rounded-[15px] border border-[var(--accent-line)] bg-[var(--accent-soft)] font-[var(--font-mono)] text-xl font-extrabold text-[var(--accent)]">SK</div>
        <h2 class="text-lg">{{ copy.skillWorkspace.controls.noResultsTitle }}</h2>
        <p class="max-w-[52ch] text-[var(--muted)]">{{ copy.skillWorkspace.controls.noResultsCopy }}</p>
        <Button @click="clearFilters">{{ copy.skillWorkspace.controls.clearFilters }}</Button>
    </section>

    <div v-if="selectedIds.size > 0" class="fixed bottom-5 left-[calc(var(--sidebar-width)+(100vw-var(--sidebar-width))/2)] z-40 flex -translate-x-1/2 items-center gap-2 rounded-[var(--radius-lg)] border border-[var(--border-strong)] bg-[color-mix(in_srgb,var(--panel)_94%,transparent)] py-[9px] pr-2.5 pl-3.5 shadow-[0_18px_46px_rgba(3,7,13,.34)] backdrop-blur-[18px] max-[680px]:bottom-3 max-[680px]:left-1/2 max-[680px]:w-[calc(100vw-24px)] max-[680px]:flex-wrap max-[680px]:justify-center max-[680px]:[&_[data-slot=button]]:min-h-11" role="toolbar" :aria-label="copy.skillWorkspace.bulk.selected(selectedIds.size)">
      <strong class="whitespace-nowrap pr-1.5 text-[13px]">{{ copy.skillWorkspace.bulk.selected(selectedIds.size) }}</strong>
      <Button v-if="state === 'review'" variant="primary" :disabled="bulkOperating" @click="bulkAdoptSelected">全部接管</Button>
      <template v-else>
        <Button variant="primary" :disabled="bulkOperating" @click="bulkSetBindingSelected(true)">{{ copy.skillWorkspace.bulk.enableAll }}</Button>
        <Button :disabled="bulkOperating" @click="bulkSetBindingSelected(false)">{{ copy.skillWorkspace.bulk.disableAll }}</Button>
      </template>
      <Button size="icon" variant="ghost" class="text-[var(--destructive)] hover:text-[var(--destructive)]" :disabled="bulkOperating" :aria-label="copy.skillWorkspace.bulk.deleteSelected" title="直接删除所选（不备份）" @click="bulkDeleteSelected(true)"><Trash2 class="size-4" aria-hidden="true" /></Button>
      <Button size="icon" class="text-[var(--muted)]" :disabled="bulkOperating" :aria-label="copy.skillWorkspace.bulk.clear" @click="selectedIds = new Set()"><X class="size-4" aria-hidden="true" /></Button>
    </div>
    </template>

    <SkillDeleteDialog
      v-if="deleteDialogSkill"
      :open="true"
      :skill="deleteDialogSkill"
      :pending="createDeletePlanMutation.isPending.value || applyPlanMutation.isPending.value"
      @update:open="!$event && closeDeleteDialog()"
      @confirm="deleteManagedSkill"
    />
    <SkillUpdateDialog
      :plan="updatePlan"
      :pending="createUpdatePlanMutation.isPending.value || applyPlanMutation.isPending.value"
      @close="updatePlan = null"
      @apply="applyUpdateReview"
      @accept-upstream="createUpdateReview('accept_upstream')"
      @restore-upstream="createUpdateReview('restore_upstream')"
    />
    <ImportSkillDialog :open="importDialogOpen" @close="closeImportDialog" @preview="notifyPlanUnavailable" />
    <div v-if="busyMessage" class="fixed right-6 bottom-6 z-[115] flex min-h-[46px] max-w-[min(420px,calc(100vw-32px))] items-center gap-2.5 rounded-[var(--radius-md)] border border-[var(--border-strong)] bg-[color-mix(in_srgb,var(--panel)_96%,transparent)] px-4 text-sm text-[var(--ink)] shadow-[0_18px_46px_rgba(3,7,13,.34)] backdrop-blur-[18px]" role="status" aria-live="polite">
      <Loader2 class="size-4 shrink-0 animate-spin text-[var(--accent)]" aria-hidden="true" />
      <span class="truncate">{{ busyMessage }}</span>
    </div>
    <div v-else-if="toastMessage" :data-tone="toastTone" class="fixed right-6 bottom-6 z-[110] flex min-h-[46px] max-w-[min(360px,calc(100vw-32px))] items-center gap-2.5 rounded-[var(--radius-md)] border bg-[color-mix(in_srgb,var(--panel)_96%,transparent)] px-4 text-[var(--ink)] shadow-[0_18px_46px_rgba(3,7,13,.34)] backdrop-blur-[18px] max-[680px]:right-3 max-[680px]:bottom-3" :class="toastTone === 'error' ? 'border-[var(--destructive-line)]' : 'border-[var(--border-strong)]'" :role="toastTone === 'error' ? 'alert' : 'status'" aria-live="polite"><span class="size-2 rounded-full" :class="toastTone === 'error' ? 'bg-[var(--destructive)] shadow-[0_0_0_4px_var(--destructive-soft)]' : 'bg-[var(--accent)] shadow-[0_0_0_4px_var(--accent-soft)]'"></span>{{ toastMessage }}</div>
  </div>
</template>
