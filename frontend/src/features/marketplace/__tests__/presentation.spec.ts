import { describe, expect, it } from "vitest";

import { formatMarketplaceInstalls, sortMarketplaceSkills } from "../presentation";
import type { MarketplaceSkillSummaryDto } from "../types";

function skill(name: string, installs: number): MarketplaceSkillSummaryDto {
  return {
    id: name,
    name,
    description: "",
    repository: "acme/skills",
    repositoryUrl: "https://github.com/acme/skills",
    skillId: name,
    catalogUrl: `https://skills.sh/acme/skills/${name}`,
    catalogSource: "skills.sh",
    installs,
    trustLevel: "indexed",
    resolutionStatus: "unresolved",
    scanStatus: "not_scanned",
    installationStatus: "installable",
  };
}

describe("marketplace presentation", () => {
  const upstream = [skill("zeta", 4_700), skill("alpha", 2_500_000), skill("middle", 270_500)];

  it("defaults to popularity while preserving upstream relevance order", () => {
    expect(sortMarketplaceSkills(upstream, "popular").map(({ name }) => name)).toEqual(["alpha", "middle", "zeta"]);
    expect(sortMarketplaceSkills(upstream, "relevance").map(({ name }) => name)).toEqual(["zeta", "alpha", "middle"]);
    expect(upstream.map(({ name }) => name)).toEqual(["zeta", "alpha", "middle"]);
  });

  it("sorts names and formats stable English compact units", () => {
    expect(sortMarketplaceSkills(upstream, "name").map(({ name }) => name)).toEqual(["alpha", "middle", "zeta"]);
    expect([4_700, 270_500, 2_500_000].map(formatMarketplaceInstalls)).toEqual(["4.7K", "270.5K", "2.5M"]);
  });
});
