import { screen, within } from "@testing-library/vue";
import { describe, expect, it } from "vitest";

import { createLocalePlugin } from "@/i18n";
import { render } from "@/test/render";
import SkillWorkspaceControls from "../SkillWorkspaceControls.vue";

describe("SkillWorkspaceControls", () => {
  function renderControls() {
    return render(SkillWorkspaceControls, {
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
      global: { plugins: [createLocalePlugin()] },
    });
  }

  it("uses the shared search field without showing a result-count badge", () => {
    renderControls();

    const input = screen.getByRole("textbox", { name: "Search local Skills" });
    const searchField = input.closest('[data-slot="search-field"]');

    expect(searchField).not.toBeNull();
    expect(searchField).toHaveClass("focus-within:shadow-[var(--ring)]");
    expect(within(searchField as HTMLElement).queryByText("40")).not.toBeInTheDocument();
    expect(input).toHaveClass("focus:border-transparent!", "focus:shadow-none!");
    expect(input).toHaveAttribute("placeholder", "Search by name, description, or source");
  });

  it("removes redundant group labels and keeps view controls icon-only and accessible", () => {
    renderControls();

    expect(screen.queryByText("View")).not.toBeInTheDocument();
    expect(screen.queryByText("Group")).not.toBeInTheDocument();

    const listButton = screen.getByRole("button", { name: "List" });
    const cardButton = screen.getByRole("button", { name: "Cards" });
    expect(listButton.textContent?.trim()).toBe("");
    expect(cardButton.textContent?.trim()).toBe("");
    expect(listButton).toHaveAttribute("title", "List");
    expect(cardButton).toHaveAttribute("title", "Cards");
    expect(listButton).toHaveClass("max-[680px]:size-11");
    expect(cardButton).toHaveClass("max-[680px]:size-11");

    expect(screen.getByRole("button", { name: "None" })).toHaveTextContent("None");
    expect(screen.getByRole("button", { name: "By source" })).toHaveTextContent("By source");
  });

  it("shows only selected values inside the filter controls", () => {
    renderControls();

    const status = screen.getByRole("combobox", { name: "Status" });
    const harness = screen.getByRole("combobox", { name: "Harness" });
    const sort = screen.getByRole("combobox", { name: "Sort" });

    expect(status).toHaveTextContent("All statuses");
    expect(harness).toHaveTextContent("All harnesses");
    expect(sort).toHaveTextContent("Name");
    expect(screen.queryByText("Status", { exact: true })).not.toBeInTheDocument();
    expect(screen.queryByText("Harness", { exact: true })).not.toBeInTheDocument();
    expect(screen.queryByText("Sort", { exact: true })).not.toBeInTheDocument();
    expect(status.closest("label")).toBeNull();
    expect(harness.closest("label")).toBeNull();
    expect(sort.closest("label")).toBeNull();
    expect(status).toHaveClass("w-fit", "min-w-[128px]");
    expect(harness).toHaveClass("w-fit", "min-w-[128px]");
    expect(sort).toHaveClass("w-fit", "min-w-[128px]");
  });
});
