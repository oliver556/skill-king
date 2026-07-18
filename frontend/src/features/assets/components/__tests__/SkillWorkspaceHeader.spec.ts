import { screen } from "@testing-library/vue";
import { describe, expect, it } from "vitest";

import { createLocalePlugin } from "@/i18n";
import { render } from "@/test/render";
import SkillWorkspaceHeader from "../SkillWorkspaceHeader.vue";

describe("SkillWorkspaceHeader", () => {
  it("omits the repeated page title and description while keeping summary stats", () => {
    render(SkillWorkspaceHeader, {
      props: {
        state: "in-use",
        skillCount: 2,
        partialCount: 1,
        sourceCount: 1,
        managedCount: 2,
        reviewCount: 39,
      },
      global: { plugins: [createLocalePlugin()] },
    });

    expect(screen.queryByRole("heading", { name: "Local Skill" })).not.toBeInTheDocument();
    expect(screen.queryByText("Manage installed Skills, their sources, and enablement across harnesses.")).not.toBeInTheDocument();
    expect(screen.getByText("2 in use")).toBeInTheDocument();
    expect(screen.getByText("1 partially enabled")).toBeInTheDocument();
    expect(screen.getByText("1 sources")).toBeInTheDocument();
  });

  it("shows managed and review counts on both state switches", () => {
    render(SkillWorkspaceHeader, {
      props: {
        state: "review",
        skillCount: 40,
        partialCount: 0,
        sourceCount: 34,
        managedCount: 0,
        reviewCount: 40,
      },
      global: { plugins: [createLocalePlugin()] },
    });

    expect(screen.getByRole("button", { name: "In use 0" })).toBeInTheDocument();
    expect(screen.getByRole("button", { name: "Needs review 40" })).toBeInTheDocument();
  });
});
