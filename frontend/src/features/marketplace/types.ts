import type { components } from "@/api/generated";

export type MarketplaceSkillSummaryDto = components["schemas"]["MarketplaceSkillSummary"];
export type MarketplaceSkillPageDto = components["schemas"]["MarketplaceSkillPage"];
export type MarketplaceSkillDetailDto = components["schemas"]["MarketplaceSkillDetail"];
export type MarketplaceResolvedSkillDto = components["schemas"]["MarketplaceResolvedSkill"];
export type MarketplaceCacheStatus = components["schemas"]["MarketplaceCacheStatus"];
export type MarketplaceInstallIntentDto = components["schemas"]["MarketplaceInstallIntentResponse"];
export type MarketplaceInstallPlanRequestDto = components["schemas"]["MarketplaceInstallPlanRequest"];
export type MarketplaceInstallTargetDto = components["schemas"]["MarketplaceInstallTarget"];
export type MarketplaceSkillPlanDto = components["schemas"]["SkillPlan"];

export type MarketplaceKind = "skills" | "mcp" | "plugins";
export type MarketplaceLayout = "list" | "card";
export type MarketplaceSort = "relevance" | "popular" | "name";
