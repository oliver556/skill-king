import { fetchJson } from "@/api/client";

import type { SkillDetailDto, SkillListView, SkillScanDto, SkillScanRequestDto } from "./types";

export function listSkills(view: SkillListView): Promise<SkillScanDto> {
  return fetchJson<SkillScanDto>(`/skills?view=${encodeURIComponent(view)}`);
}

export function getSkill(id: string): Promise<SkillDetailDto> {
  return fetchJson<SkillDetailDto>(`/skills/${encodeURIComponent(id)}`);
}

export function scanSkills(): Promise<SkillScanDto> {
  const body: SkillScanRequestDto = {};
  return fetchJson<SkillScanDto>("/skills/scan", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(body),
  });
}
