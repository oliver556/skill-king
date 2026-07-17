import { screen } from "@testing-library/vue";
import { describe, expect, it } from "vitest";

import { render } from "@/test/render";
import SkillWorkspaceControls from "../SkillWorkspaceControls.vue";

describe("SkillWorkspaceControls", () => {
  it("lets only the search shell render the focus ring", () => {
    render(SkillWorkspaceControls, {
      props: {
        search: "",
        layout: "list",
        grouping: "source",
        status: "all",
        platform: "all",
        sort: "name",
        resultCount: 40,
        sourceCount: 34,
      },
    });

    const input = screen.getByRole("textbox", { name: "Search local Skills" });
    expect(input).toHaveClass("focus:border-transparent", "focus:shadow-none");
  });
});
