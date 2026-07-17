import { QueryClient, VueQueryPlugin } from "@tanstack/vue-query";
import { fireEvent, screen } from "@testing-library/vue";
import { afterEach, describe, expect, it, vi } from "vitest";

import { render } from "@/test/render";
import { getMarketplaceSkill } from "../../api";
import type { MarketplaceSkillDetailDto } from "../../types";
import MarketplaceSkillDialog from "../MarketplaceSkillDialog.vue";

vi.mock("../../api", () => ({
  createMarketplaceInstallIntent: vi.fn(),
  createMarketplaceInstallPlan: vi.fn(),
  getMarketplaceSkill: vi.fn(),
  listMarketplaceSkills: vi.fn(),
}));

const detail: MarketplaceSkillDetailDto = {
  item: {
    id: "skillssh:vuejs-ai/skills:vue-best-practices",
    name: "vue-best-practices",
    description: "Vue 3 project practices.",
    repository: "vuejs-ai/skills",
    repositoryUrl: "https://github.com/vuejs-ai/skills",
    skillId: "vue-best-practices",
    catalogUrl: "https://skills.sh/vuejs-ai/skills/vue-best-practices",
    catalogSource: "skills.sh",
    installs: 9800,
    trustLevel: "source_verified",
    resolutionStatus: "resolved",
    scanStatus: "not_scanned",
    installationStatus: "installable",
  },
  resolved: {
    repository: "vuejs-ai/skills",
    repositoryUrl: "https://github.com/vuejs-ai/skills",
    revision: "0123456789abcdef0123456789abcdef01234567",
    sourcePath: "skills/vue-best-practices",
    sourceUrl: "https://github.com/vuejs-ai/skills/tree/0123456789abcdef0123456789abcdef01234567/skills/vue-best-practices",
    contentHash: "sha256:0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef",
    name: "vue-best-practices",
    description: "Vue 3 project practices.",
    document: "# Vue\n\n<script>alert('unsafe')</script>",
    files: [{ path: "skills/vue-best-practices/SKILL.md", size: 44 }],
    totalBytes: 44,
    trustLevel: "source_verified",
    resolutionStatus: "resolved",
  },
  fetchedAt: "2026-07-17T08:02:00Z",
  cacheStatus: "fresh",
};

function renderDialog() {
  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false, gcTime: 0 } },
  });
  return render(MarketplaceSkillDialog, {
    props: { open: true, skillId: detail.item.id },
    global: { plugins: [[VueQueryPlugin, { queryClient }]] },
  });
}

afterEach(() => {
  vi.clearAllMocks();
});

describe("MarketplaceSkillDialog", () => {
  it("shows detail loading before immutable source resolves", async () => {
    vi.mocked(getMarketplaceSkill).mockReturnValue(new Promise(() => undefined));

    renderDialog();

    expect(await screen.findByRole("status", { name: "Loading Skill details" })).toBeInTheDocument();
  });

  it("renders escaped Markdown, exact source links, and install command", async () => {
    vi.mocked(getMarketplaceSkill).mockResolvedValue(detail);

    const { container } = renderDialog();

    expect(await screen.findByRole("dialog", { name: "vue-best-practices" })).toBeInTheDocument();
    expect(screen.getByText(/<script>alert\('unsafe'\)<\/script>/)).toBeInTheDocument();
    expect(container.querySelector("script")).toBeNull();
    expect(screen.getByRole("link", { name: "GitHub repository" })).toHaveAttribute("href", detail.resolved.repositoryUrl);
    expect(screen.getByRole("link", { name: "View Skill on GitHub" })).toHaveAttribute("href", detail.resolved.sourceUrl);
    expect(screen.getByRole("link", { name: "View on skills.sh" })).toHaveAttribute("href", detail.item.catalogUrl);
    expect(screen.getByText(detail.resolved.revision)).toBeInTheDocument();
    expect(screen.getByText(detail.resolved.contentHash)).toBeInTheDocument();
    expect(screen.getByText("1 file")).toBeInTheDocument();
    expect(screen.getByRole("button", { name: "Install" })).toBeInTheDocument();
  });

  it("emits local open for an installed Skill", async () => {
    vi.mocked(getMarketplaceSkill).mockResolvedValue({
      ...detail,
      item: { ...detail.item, installationStatus: "installed", localSkillId: "local-reviewer" },
    });

    const rendered = renderDialog();
    await fireEvent.click(await screen.findByRole("button", { name: "Open in Skills" }));

    expect(rendered.emitted("openLocal")).toEqual([["local-reviewer", "in_use"]]);
  });
});
