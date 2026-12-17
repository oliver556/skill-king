import { useMutation, useQueryClient, type QueryClient } from "@tanstack/vue-query";

import { queryKeys } from "@/api/queryKeys";

import { updateSkillSource } from "./api";
import type { SkillSourceUpdateRequestDto } from "./types";
import {
  applyPlan,
  createAdoptPlan,
  createBindPlan,
  createCopyPlan,
  createDeletePlan,
  createEditPlan,
  createUnbindPlan,
  createUpdatePlan,
  type SkillAdoptPlanRequestDto,
  type SkillBindPlanRequestDto,
  type SkillCopyPlanRequestDto,
  type SkillDeletePlanRequestDto,
  type SkillEditPlanRequestDto,
  type SkillUnbindPlanRequestDto,
  type SkillUpdatePlanRequestDto,
} from "./plans";

export interface CreateAdoptPlanVariables {
  skillId: string;
  request: SkillAdoptPlanRequestDto;
}

export interface CreateBindingPlanVariables {
  skillId: string;
  request: SkillBindPlanRequestDto;
}

export interface CreateUnbindPlanVariables {
  skillId: string;
  request: SkillUnbindPlanRequestDto;
}

export interface CreateLifecyclePlanVariables<Request> {
  skillId: string;
  request: Request;
}

async function invalidatePlanData(queryClient: QueryClient) {
  await Promise.all([
    queryClient.invalidateQueries({ queryKey: queryKeys.skills.lists() }),
    queryClient.invalidateQueries({ queryKey: queryKeys.skills.details() }),
    queryClient.invalidateQueries({ queryKey: queryKeys.overview.all }),
    queryClient.invalidateQueries({ queryKey: queryKeys.plans.all }),
    queryClient.invalidateQueries({ queryKey: queryKeys.operations.all }),
    queryClient.invalidateQueries({ queryKey: queryKeys.marketplace.all }),
  ]);
}

export function useCreateAdoptPlanMutation() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: ({ skillId, request }: CreateAdoptPlanVariables) => createAdoptPlan(skillId, request),
    onSuccess: () => invalidatePlanData(queryClient),
  });
}

export function useCreateBindPlanMutation() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: ({ skillId, request }: CreateBindingPlanVariables) => createBindPlan(skillId, request),
    onSuccess: () => invalidatePlanData(queryClient),
  });
}

export function useCreateUnbindPlanMutation() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: ({ skillId, request }: CreateUnbindPlanVariables) => createUnbindPlan(skillId, request),
    onSuccess: () => invalidatePlanData(queryClient),
  });
}

export function useCreateCopyPlanMutation() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: ({ skillId, request }: CreateLifecyclePlanVariables<SkillCopyPlanRequestDto>) => createCopyPlan(skillId, request),
    onSuccess: () => invalidatePlanData(queryClient),
  });
}

export function useCreateEditPlanMutation() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: ({ skillId, request }: CreateLifecyclePlanVariables<SkillEditPlanRequestDto>) => createEditPlan(skillId, request),
    onSuccess: () => invalidatePlanData(queryClient),
  });
}

export function useCreateDeletePlanMutation() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: ({ skillId, request }: CreateLifecyclePlanVariables<SkillDeletePlanRequestDto>) => createDeletePlan(skillId, request),
    onSuccess: () => invalidatePlanData(queryClient),
  });
}

export function useCreateUpdatePlanMutation() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: ({ skillId, request }: CreateLifecyclePlanVariables<SkillUpdatePlanRequestDto>) => createUpdatePlan(skillId, request),
    onSuccess: () => invalidatePlanData(queryClient),
  });
}

export type ApplyPlanVariables = string | { planId: string; skipBackup?: boolean };

export function useApplyPlanMutation() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (input: ApplyPlanVariables) =>
      typeof input === "string" ? applyPlan(input) : applyPlan(input.planId, { skipBackup: input.skipBackup }),
    onSuccess: () => invalidatePlanData(queryClient),
  });
}

export function useUpdateSkillSourceMutation() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: ({ skillId, request }: { skillId: string; request: SkillSourceUpdateRequestDto }) =>
      updateSkillSource(skillId, request),
    onSuccess: () => invalidatePlanData(queryClient),
  });
}
