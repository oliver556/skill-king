import { screen, within } from "@testing-library/vue";
import { describe, expect, it } from "vitest";

import { createLocalePlugin } from "@/i18n";
import { render } from "@/test/render";
import MarketplaceControls from "../MarketplaceControls.vue";

describe("MarketplaceControls", () => {
  it("uses the shared search field without showing a result-count badge", () => {
    render(MarketplaceControls, {
      props: {
        search: "",
        layout: "card",
        sort: "popular",
      },
      global: { plugins: [createLocalePlugin()] },
    });

    const input = screen.getByRole("textbox", { name: "Search Marketplace Skills" });
    const searchField = input.closest('[data-slot="search-field"]');

    expect(searchField).not.toBeNull();
    expect(searchField).toHaveClass("focus-within:shadow-[var(--ring)]");
    expect(within(searchField as HTMLElement).queryByText(/\d+/)).not.toBeInTheDocument();
    expect(input).toHaveClass("focus:border-transparent!", "focus:shadow-none!");
  });
});
