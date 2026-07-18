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

    const logo = screen.getByRole("img", { name: "vue-best-practices logo" });
    expect(logo).toHaveAttribute(
      "src",
      "https://github.com/vuejs-ai.png?size=80",
    );
    await fireEvent.load(logo);
    expect(screen.getByText("Vue 3 project practices.")).toBeInTheDocument();
    expect(screen.getByText("vuejs-ai/skills")).toBeInTheDocument();
    expect(screen.getByText("9.8K installs")).toBeInTheDocument();

    await fireEvent.click(screen.getByRole("button", { name: "Install vue-best-practices" }));
    expect(rendered.emitted("install")).toEqual([[item.id]]);
    expect(rendered.emitted("select")).toBeUndefined();
  });

  it("keeps list installs and its action in a compact right-aligned group", async () => {
    const rendered = renderList("list");
    const card = rendered.container.querySelector<HTMLElement>("[data-marketplace-skill-card]");
    const skeletons = card?.querySelectorAll<HTMLElement>('[data-slot="skeleton"]');
    const skeletonActions = skeletons?.[skeletons.length - 1]?.parentElement;

    expect(skeletonActions).toHaveClass("justify-end", "gap-4");
    expect(skeletonActions).not.toHaveClass("justify-between", "min-w-[250px]");

    await fireEvent.load(screen.getByRole("img", { name: "vue-best-practices logo" }));

    const actions = screen.getByRole("button", { name: "Install vue-best-practices" }).closest("footer");
    expect(actions).toHaveClass("justify-end", "gap-4");
    expect(actions).not.toHaveClass("justify-between", "min-w-[250px]");
    expect(screen.getByText("9.8K installs")).toHaveClass("text-right");
  });

  it("opens details from content and opens exact local Skill from installed action", async () => {
    const installed = { ...item, installationStatus: "installed" as const, localSkillId: "local-vue", localSkillState: "in_use" as const };
    const rendered = renderList("card", installed);
    await fireEvent.load(screen.getByRole("img", { name: "vue-best-practices logo" }));

    await fireEvent.click(screen.getByRole("button", { name: "Open vue-best-practices details" }));
    expect(rendered.emitted("select")).toEqual([[item.id]]);

    await fireEvent.click(screen.getByRole("button", { name: "Open vue-best-practices in Skills" }));
    expect(rendered.emitted("openLocal")).toEqual([["local-vue", "in_use"]]);
  });

  it("keeps the whole card in a matching skeleton until its logo loads", async () => {
    const rendered = renderList("card");
    const card = rendered.container.querySelector<HTMLElement>("[data-marketplace-skill-card]");

    expect(card).toHaveAttribute("data-loading", "true");
    expect(card?.querySelector('[data-slot="skeleton"]')).toBeInTheDocument();

    await fireEvent.load(screen.getByRole("img", { name: "vue-best-practices logo" }));

    expect(card).toHaveAttribute("data-loading", "false");
    expect(card?.querySelector('[data-slot="skeleton"]')).not.toBeInTheDocument();
    expect(screen.getByRole("button", { name: "Open vue-best-practices details" })).not.toHaveClass("invisible");
  });

  it("settles cards independently and reveals the fallback after a logo failure", async () => {
    const second = {
      ...item,
      id: "skillssh:acme/skills:browser",
      name: "browser",
      repository: "acme/skills",
      repositoryUrl: "https://github.com/acme/skills",
    };
    const rendered = render(MarketplaceSkillList, {
      props: { items: [item, second], layout: "card", pending: false, error: false },
      global: { plugins: [createLocalePlugin()] },
    });
    const cards = rendered.container.querySelectorAll<HTMLElement>("[data-marketplace-skill-card]");

    await fireEvent.load(screen.getByRole("img", { name: "vue-best-practices logo" }));

    expect(cards[0]).toHaveAttribute("data-loading", "false");
    expect(cards[1]).toHaveAttribute("data-loading", "true");

    await fireEvent.error(screen.getByRole("img", { name: "browser logo" }));

    expect(cards[1]).toHaveAttribute("data-loading", "false");
    expect(screen.getByRole("img", { name: "browser logo" })).toHaveTextContent("SK");
  });

  it("returns a settled card to loading when its repository changes", async () => {
    const rendered = renderList("card");
    const card = rendered.container.querySelector<HTMLElement>("[data-marketplace-skill-card]");
    await fireEvent.load(screen.getByRole("img", { name: "vue-best-practices logo" }));

    await rendered.rerender({
      items: [{ ...item, repository: "vuejs-ai/new-skills" }],
      layout: "card",
      pending: false,
      error: false,
    });

    expect(card).toHaveAttribute("data-loading", "true");
    expect(screen.getByRole("img", { name: "vue-best-practices logo" })).toHaveAttribute(
      "src",
      "https://github.com/vuejs-ai.png?size=80",
    );
  });
});
