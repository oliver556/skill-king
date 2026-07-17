import { screen } from "@testing-library/vue";
import { describe, expect, it } from "vitest";

import { render } from "@/test/render";
import SkillWorkspaceHeader from "../SkillWorkspaceHeader.vue";

describe("SkillWorkspaceHeader", () => {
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
    });

    expect(screen.getByRole("button", { name: "In use 0" })).toBeInTheDocument();
    expect(screen.getByRole("button", { name: "Needs review 40" })).toBeInTheDocument();
  });
});
