import type { MarketplaceSkillSummaryDto, MarketplaceSort } from "./types";

export function sortMarketplaceSkills(
  items: readonly MarketplaceSkillSummaryDto[],
  sort: MarketplaceSort,
): MarketplaceSkillSummaryDto[] {
  const sorted = [...items];
  if (sort === "popular") return sorted.sort((left, right) => right.installs - left.installs);
  if (sort === "name") return sorted.sort((left, right) => left.name.localeCompare(right.name));
  return sorted;
}

export function formatMarketplaceInstalls(count: number): string {
  return new Intl.NumberFormat("en", { notation: "compact", maximumFractionDigits: 1 }).format(count);
}
