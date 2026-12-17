import type { paths } from "@/api/generated";
import { fetchJson } from "@/api/client";

type CreateAdoptPlanOperation = NonNullable<paths["/skills/{skillId}/plans/adopt"]["post"]>;
type CreateBindPlanOperation = NonNullable<paths["/skills/{skillId}/plans/bind"]["post"]>;
type CreateUnbindPlanOperation = NonNullable<paths["/skills/{skillId}/plans/unbind"]["post"]>;
type CreateCopyPlanOperation = NonNullable<paths["/skills/{skillId}/plans/copy"]["post"]>;
type CreateEditPlanOperation = NonNullable<paths["/skills/{skillId}/plans/edit"]["post"]>;
type CreateDeletePlanOperation = NonNullable<paths["/skills/{skillId}/plans/delete"]["post"]>;
type CreateUpdatePlanOperation = NonNullable<paths["/skills/{skillId}/plans/update"]["post"]>;
type GetPlanOperation = NonNullable<paths["/plans/{planId}"]["get"]>;
type ApplyPlanOperation = NonNullable<paths["/plans/{planId}/apply"]["post"]>;
type ListOperationsOperation = NonNullable<paths["/operations"]["get"]>;
type GetOperationOperation = NonNullable<paths["/operations/{operationId}"]["get"]>;

export type SkillAdoptPlanRequestDto = CreateAdoptPlanOperation["requestBody"]["content"]["application/json"];
export type SkillBindPlanRequestDto = CreateBindPlanOperation["requestBody"]["content"]["application/json"];
export type SkillUnbindPlanRequestDto = CreateUnbindPlanOperation["requestBody"]["content"]["application/json"];
export type SkillCopyPlanRequestDto = CreateCopyPlanOperation["requestBody"]["content"]["application/json"];
export type SkillEditPlanRequestDto = CreateEditPlanOperation["requestBody"]["content"]["application/json"];
export type SkillDeletePlanRequestDto = CreateDeletePlanOperation["requestBody"]["content"]["application/json"];
export type SkillUpdatePlanRequestDto = CreateUpdatePlanOperation["requestBody"]["content"]["application/json"];
export type SkillPlanDto = CreateAdoptPlanOperation["responses"][201]["content"]["application/json"];
export type SkillPlanApplyResponseDto = ApplyPlanOperation["responses"][200]["content"]["application/json"];
export type OperationListQueryDto = NonNullable<ListOperationsOperation["parameters"]["query"]>;
export type OperationListResponseDto = ListOperationsOperation["responses"][200]["content"]["application/json"];
export type OperationDto = GetOperationOperation["responses"][200]["content"]["application/json"];

function postPlan<RequestDto>(path: string, request: RequestDto): Promise<SkillPlanDto> {
  return fetchJson<SkillPlanDto>(path, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(request),
  });
}

export function createAdoptPlan(skillId: string, request: SkillAdoptPlanRequestDto): Promise<SkillPlanDto> {
  return postPlan(`/skills/${encodeURIComponent(skillId)}/plans/adopt`, request);
}

export function createBindPlan(skillId: string, request: SkillBindPlanRequestDto): Promise<SkillPlanDto> {
  return postPlan(`/skills/${encodeURIComponent(skillId)}/plans/bind`, request);
}

export function createUnbindPlan(skillId: string, request: SkillUnbindPlanRequestDto): Promise<SkillPlanDto> {
  return postPlan(`/skills/${encodeURIComponent(skillId)}/plans/unbind`, request);
}

export function createCopyPlan(skillId: string, request: SkillCopyPlanRequestDto): Promise<SkillPlanDto> {
  return postPlan(`/skills/${encodeURIComponent(skillId)}/plans/copy`, request);
}

export function createEditPlan(skillId: string, request: SkillEditPlanRequestDto): Promise<SkillPlanDto> {
  return postPlan(`/skills/${encodeURIComponent(skillId)}/plans/edit`, request);
}

export function createDeletePlan(skillId: string, request: SkillDeletePlanRequestDto): Promise<SkillPlanDto> {
  return postPlan(`/skills/${encodeURIComponent(skillId)}/plans/delete`, request);
}

export function createUpdatePlan(skillId: string, request: SkillUpdatePlanRequestDto): Promise<SkillPlanDto> {
  return postPlan(`/skills/${encodeURIComponent(skillId)}/plans/update`, request);
}

export function getPlan(planId: string): Promise<SkillPlanDto> {
  return fetchJson<GetPlanOperation["responses"][200]["content"]["application/json"]>(
    `/plans/${encodeURIComponent(planId)}`,
  );
}

export function applyPlan(
  planId: string,
  options?: { skipBackup?: boolean },
): Promise<SkillPlanApplyResponseDto> {
  if (options?.skipBackup) {
    return fetchJson<SkillPlanApplyResponseDto>(`/plans/${encodeURIComponent(planId)}/apply`, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ skipBackup: true }),
    });
  }
  return fetchJson<SkillPlanApplyResponseDto>(`/plans/${encodeURIComponent(planId)}/apply`, {
    method: "POST",
  });
}

export function listOperations(query?: OperationListQueryDto): Promise<OperationListResponseDto> {
  const searchParams = new URLSearchParams();
  if (query?.planId !== undefined) searchParams.set("planId", query.planId);
  if (query?.skillId !== undefined) searchParams.set("skillId", query.skillId);
  if (query?.status !== undefined) searchParams.set("status", query.status);
  if (query?.limit !== undefined) searchParams.set("limit", String(query.limit));
  if (query?.cursor !== undefined) searchParams.set("cursor", query.cursor);

  const queryString = searchParams.toString();
  return fetchJson<OperationListResponseDto>(`/operations${queryString ? `?${queryString}` : ""}`);
}

export function getOperation(operationId: string): Promise<OperationDto> {
  return fetchJson<OperationDto>(`/operations/${encodeURIComponent(operationId)}`);
}
