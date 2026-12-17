import { fetchJson } from "@/api/client";

import type {
  SkillDetailDto,
  SkillListView,
  SkillScanDto,
  SkillScanRequestDto,
  SkillSourceUpdateRequestDto,
} from "./types";

export function listSkills(view: SkillListView): Promise<SkillScanDto> {
  return fetchJson<SkillScanDto>(`/skills?view=${encodeURIComponent(view)}`);
}

export function getSkill(id: string): Promise<SkillDetailDto> {
  return fetchJson<SkillDetailDto>(`/skills/${encodeURIComponent(id)}`);
}

export function updateSkillSource(
  id: string,
  request: SkillSourceUpdateRequestDto,
): Promise<SkillDetailDto> {
  return fetchJson<SkillDetailDto>(`/skills/${encodeURIComponent(id)}/source`, {
    method: "PATCH",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(request),
  });
}

export function scanSkills(): Promise<SkillScanDto> {
  const body: SkillScanRequestDto = {};
  return fetchJson<SkillScanDto>("/skills/scan", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(body),
  });
}
