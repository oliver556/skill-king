import { screen } from "@testing-library/vue";
import { beforeEach, describe, expect, it, vi } from "vitest";

import { render } from "@/test/render";
import { createLocalePlugin } from "@/i18n";
import MarketplacePage from "../MarketplacePage.vue";

const routerMocks = vi.hoisted(() => ({
  query: { kind: "skills" },
}));

vi.mock("vue-router", () => ({
  useRoute: () => ({ query: routerMocks.query }),
  useRouter: () => ({ push: vi.fn() }),
}));

describe("MarketplacePage", () => {
  beforeEach(() => {
    routerMocks.query.kind = "skills";
  });

  it("keeps the title and removes the marketplace description", () => {
    render(MarketplacePage, {
      global: {
        plugins: [createLocalePlugin()],
        stubs: {
          MarketplaceSkillsView: true,
        },
      },
    });

    expect(screen.getByRole("heading", { name: "Skill Marketplace" })).toBeInTheDocument();
    expect(screen.queryByText(/Browse and preview Skills indexed by skills\.sh/)).not.toBeInTheDocument();
  });

  it("keeps CLI as a distinct marketplace category", () => {
    routerMocks.query.kind = "cli";

    render(MarketplacePage, {
      global: {
        plugins: [createLocalePlugin()],
        stubs: {
          MarketplaceSkillsView: true,
        },
      },
    });

    expect(screen.getByRole("heading", { name: "CLI Marketplace" })).toBeInTheDocument();
    expect(screen.getByText("CLI catalog is not available yet.")).toBeInTheDocument();
  });

  it("does not expose a Plugin marketplace category", () => {
    routerMocks.query.kind = "plugins";
    render(MarketplacePage, {
      global: {
        plugins: [createLocalePlugin()],
        stubs: {
          MarketplaceSkillsView: true,
        },
      },
    });

    expect(screen.queryByRole("button", { name: "Plugin" })).not.toBeInTheDocument();
    expect(screen.getByRole("heading", { name: "Skill Marketplace" })).toBeInTheDocument();
    expect(screen.queryByText("Plugin catalog is not available yet.")).not.toBeInTheDocument();
  });
});
