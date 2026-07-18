import { fetchJson } from "@/api/client";

import type {
  MarketplaceInstallIntentDto,
  MarketplaceInstallPlanRequestDto,
  MarketplaceSkillDetailDto,
  MarketplaceSkillPageDto,
  MarketplaceSkillPlanDto,
} from "./types";

export function listMarketplaceSkills(query: string, offset = 0, limit = 20): Promise<MarketplaceSkillPageDto> {
  const trimmed = query.trim();
  const path = trimmed
    ? `/marketplace/skills/search?q=${encodeURIComponent(trimmed)}&limit=${limit}&offset=${offset}`
    : `/marketplace/skills/popular?limit=${limit}&offset=${offset}`;
  return fetchJson<MarketplaceSkillPageDto>(path);
}

export function getMarketplaceSkill(id: string): Promise<MarketplaceSkillDetailDto> {
  return fetchJson<MarketplaceSkillDetailDto>(`/marketplace/skills/items/${encodeURIComponent(id)}`);
}

export function createMarketplaceInstallIntent(itemId: string): Promise<MarketplaceInstallIntentDto> {
  return fetchJson<MarketplaceInstallIntentDto>(
    `/marketplace/skills/items/${encodeURIComponent(itemId)}/install-intents`,
    { method: "POST" },
  );
}

export function createMarketplaceInstallPlan(
  intentId: string,
  request: MarketplaceInstallPlanRequestDto,
): Promise<MarketplaceSkillPlanDto> {
  return fetchJson<MarketplaceSkillPlanDto>(
    `/marketplace/skill-install-intents/${encodeURIComponent(intentId)}/plans`,
    {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(request),
    },
  );
}
