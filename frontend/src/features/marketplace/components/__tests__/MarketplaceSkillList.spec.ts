import { fireEvent, screen } from "@testing-library/vue";
import { describe, expect, it } from "vitest";

import { createLocalePlugin } from "@/i18n";
import { render } from "@/test/render";
import type { MarketplaceSkillSummaryDto } from "../../types";
import MarketplaceSkillList from "../MarketplaceSkillList.vue";

const item: MarketplaceSkillSummaryDto = {
  id: "skillssh:vuejs-ai/skills:vue-best-practices",
  name: "vue-best-practices",
  description: "Vue 3 project practices.",
  repository: "vuejs-ai/skills",
  repositoryUrl: "https://github.com/vuejs-ai/skills",
  skillId: "vue-best-practices",
  catalogUrl: "https://skills.sh/vuejs-ai/skills/vue-best-practices",
  catalogSource: "skills.sh",
  installs: 9800,
  trustLevel: "indexed",
  resolutionStatus: "unresolved",
  scanStatus: "not_scanned",
  installationStatus: "installable",
};

function renderList(layout: "list" | "card", current: MarketplaceSkillSummaryDto = item) {
  return render(MarketplaceSkillList, {
    props: { items: [current], layout, pending: false, error: false },
    global: { plugins: [createLocalePlugin()] },
  });
}

describe("MarketplaceSkillList", () => {
  it.each(["list", "card"] as const)("renders required %s information and explicit install action", async (layout) => {
    const rendered = renderList(layout);

    expect(screen.getByRole("img", { name: "vue-best-practices logo" })).toHaveAttribute(
      "src",
      "https://github.com/vuejs-ai.png?size=80",
    );
    expect(screen.getByText("Vue 3 project practices.")).toBeInTheDocument();
    expect(screen.getByText("vuejs-ai/skills")).toBeInTheDocument();
    expect(screen.getByText("9.8K installs")).toBeInTheDocument();

    await fireEvent.click(screen.getByRole("button", { name: "Install vue-best-practices" }));
    expect(rendered.emitted("install")).toEqual([[item.id]]);
    expect(rendered.emitted("select")).toBeUndefined();
  });

  it("opens details from content and opens exact local Skill from installed action", async () => {
    const installed = { ...item, installationStatus: "installed" as const, localSkillId: "local-vue", localSkillState: "in_use" as const };
    const rendered = renderList("card", installed);

    await fireEvent.click(screen.getByRole("button", { name: "Open vue-best-practices details" }));
    expect(rendered.emitted("select")).toEqual([[item.id]]);

    await fireEvent.click(screen.getByRole("button", { name: "Open vue-best-practices in Skills" }));
    expect(rendered.emitted("openLocal")).toEqual([["local-vue", "in_use"]]);
  });
});
