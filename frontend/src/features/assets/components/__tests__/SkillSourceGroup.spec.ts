import { fireEvent, screen } from "@testing-library/vue";
import { describe, expect, it } from "vitest";

import { createLocalePlugin, LOCALE_STORAGE_KEY } from "@/i18n";
import { render } from "@/test/render";
import type { SkillSource } from "../../types";
import SkillSourceGroup from "../SkillSourceGroup.vue";

const source: SkillSource = {
  id: "shared",
  kind: "canonical",
  name: "Skill King shared",
  repositoryLabel: "openai/skill-king",
  repositoryUrl: "https://github.com/openai/skill-king",
  badgeTone: "accent",
  skills: [],
};

describe("SkillSourceGroup", () => {
  it("renders source identity instead of a generated letter mark", async () => {
    const rendered = render(SkillSourceGroup, {
      props: {
        source,
        layout: "list",
        showHeader: true,
        collapsed: false,
        selectedIds: new Set<string>(),
      },
    });

    expect(rendered.container.querySelector('[data-source-logo="canonical"]')).toBeInTheDocument();
    expect(screen.queryByText("SK", { exact: true })).not.toBeInTheDocument();

    await rendered.rerender({
      source: { ...source, kind: "external" },
      layout: "list",
      showHeader: true,
      collapsed: false,
      selectedIds: new Set<string>(),
    });

    const avatar = rendered.container.querySelector<HTMLImageElement>('[data-source-logo="github-avatar"]');
    expect(avatar).toHaveAttribute("src", "https://github.com/openai.png?size=80");
    expect(rendered.container.querySelector('[data-source-logo="github-fallback"]')).toBeInTheDocument();

    await fireEvent.load(avatar!);
    expect(rendered.container.querySelector('[data-source-logo="github-fallback"]')).not.toBeInTheDocument();

    await fireEvent.error(avatar!);
    expect(rendered.container.querySelector('[data-source-logo="github-fallback"]')).toBeInTheDocument();

    await rendered.rerender({
      source: { ...source, kind: "external", repositoryLabel: undefined, repositoryUrl: undefined },
      layout: "list",
      showHeader: true,
      collapsed: false,
      selectedIds: new Set<string>(),
    });
    expect(rendered.container.querySelector('[data-source-logo="local"]')).toBeInTheDocument();

    await rendered.rerender({
      source: { ...source, kind: "plugin", pluginId: "sites" },
      layout: "list",
      showHeader: true,
      collapsed: false,
      selectedIds: new Set<string>(),
    });
    expect(rendered.container.querySelector('[data-source-logo="plugin"]')).toBeInTheDocument();
  });

  it("uses semantic surfaces for the source-group hierarchy", () => {
    const { container } = render(SkillSourceGroup, {
      props: {
        source: {
          ...source,
          skills: [{
            id: "reviewer",
            name: "reviewer",
            description: "Reviews changes.",
            sourceId: source.id,
            sourceName: source.name,
            managementState: "managed",
            contentHash: "sha256:reviewer",
            badge: "Managed",
            badgeTone: "accent",
            harnesses: [],
            bindings: [],
            updatedRank: 1,
          }],
        },
        layout: "list",
        showHeader: true,
        collapsed: false,
        selectedIds: new Set<string>(),
      },
    });

    expect(container.querySelector("section")).toHaveClass("border-[var(--skill-group-line)]", "bg-[var(--skill-group)]");
    expect(container.querySelector("header")).toHaveClass("border-[var(--skill-group-divider)]", "bg-[var(--skill-group-head)]");
    expect(container.querySelector("header + div")).toHaveClass("bg-[var(--skill-group-items)]");
    expect(container.querySelector("article")).toHaveClass("border-[var(--skill-row-line)]", "bg-[var(--skill-row)]");
    expect(container.querySelector('[data-slot="collapsible-source-group"]')).toBeInTheDocument();
  });

  it("links the repository and omits local paths and fake folder actions", () => {
    render(SkillSourceGroup, {
      props: {
        source: {
          ...source,
          skills: [{
            id: "reviewer",
            name: "reviewer",
            description: "Reviews changes.",
            sourceId: source.id,
            sourceName: source.name,
            managementState: "managed",
            contentHash: "sha256:reviewer",
            badge: "Managed",
            badgeTone: "accent",
            harnesses: [],
            bindings: [],
            updatedRank: 1,
          }],
        },
        layout: "list",
        showHeader: true,
        collapsed: false,
        selectedIds: new Set<string>(),
      },
    });

    const repository = screen.getByRole("link", { name: "openai/skill-king" });
    expect(repository).toHaveAttribute("href", "https://github.com/openai/skill-king");
    expect(repository).toHaveAttribute("target", "_blank");
    expect(repository).toHaveAttribute("rel", "noreferrer noopener");
    expect(screen.queryByText("/Users/test/.agents/skills/reviewer")).not.toBeInTheDocument();
    expect(screen.queryByRole("button", { name: "Open folder" })).not.toBeInTheDocument();
    expect(screen.getByLabelText("Codex · Not detected")).toHaveAttribute("data-logo", "codex-logo.svg");
  });

  it("uses the full header as an icon-only up/down disclosure control", async () => {
    const rendered = render(SkillSourceGroup, {
      props: {
        source,
        layout: "list",
        showHeader: true,
        collapsed: false,
        selectedIds: new Set<string>(),
      },
    });

    const disclosure = screen.getByRole("button", { name: "Collapse" });
    const expandedIcon = disclosure.querySelector('[data-slot="source-accordion-icon"]');
    expect(disclosure).toHaveClass("absolute", "inset-0");
    expect(disclosure).not.toHaveTextContent("Collapse");
    expect(expandedIcon).toBeInstanceOf(SVGElement);
    expect(expandedIcon).toHaveClass("rotate-180");

    await fireEvent.click(disclosure);
    expect(rendered.emitted("toggleGroup")).toEqual([[source.id]]);

    await rendered.rerender({
      source,
      layout: "list",
      showHeader: true,
      collapsed: true,
      selectedIds: new Set<string>(),
    });

    const collapsedDisclosure = screen.getByRole("button", { name: "Expand" });
    expect(collapsedDisclosure).not.toHaveTextContent("Expand");
    expect(collapsedDisclosure.querySelector('[data-slot="source-accordion-icon"]')).not.toHaveClass("rotate-180");
  });

  it("localizes the external source badge", () => {
    window.localStorage.setItem(LOCALE_STORAGE_KEY, "zh-CN");

    render(SkillSourceGroup, {
      props: {
        source: { ...source, kind: "external" },
        layout: "list",
        showHeader: true,
        collapsed: false,
        selectedIds: new Set<string>(),
      },
      global: { plugins: [createLocalePlugin()] },
    });
    window.localStorage.removeItem(LOCALE_STORAGE_KEY);

    expect(screen.getByText("外部来源")).toBeInTheDocument();
    expect(screen.queryByText("External source")).not.toBeInTheDocument();
  });

  it("routes Plugin-owned Skills through their owning Plugin", () => {
    const pluginSource = {
      ...source,
      id: "plugin-sites",
      name: "Plugin sites",
      action: "plugin",
      pluginId: "sites",
    } as unknown as SkillSource;

    render(SkillSourceGroup, {
      props: {
        source: pluginSource,
        layout: "list",
        showHeader: true,
        collapsed: false,
        selectedIds: new Set<string>(),
      },
    });

    expect(screen.getByRole("button", { name: "View Plugin" })).toBeInTheDocument();
  });

  it("aggregates every Binding for a Harness before rendering its marker", () => {
    render(SkillSourceGroup, {
      props: {
        source: {
          ...source,
          skills: [{
            id: "reviewer",
            name: "reviewer",
            description: "Reviews changes.",
            sourceId: source.id,
            sourceName: source.name,
            managementState: "managed",
            contentHash: "sha256:reviewer",
            badge: "Managed",
            badgeTone: "accent",
            harnesses: ["codex"],
            bindings: [
              {
                harness: "codex",
                scope: "repo",
                availabilityState: "none",
                bindingState: "disabled",
                targetPath: "/repo/.agents/skills/reviewer",
              },
              {
                harness: "codex",
                scope: "user",
                availabilityState: "direct",
                bindingState: "direct_enabled",
                targetPath: "/home/test/.agents/skills/reviewer",
              },
            ],
            updatedRank: 1,
          }],
        },
        layout: "list",
        showHeader: true,
        collapsed: false,
        selectedIds: new Set<string>(),
      },
    });

    const marker = screen.getByLabelText("Codex · Enabled");
    expect(marker).toHaveAttribute("data-state", "enabled");
    expect(screen.getByText("1", { selector: "strong" })).toBeInTheDocument();
  });

  it("shows discovery evidence instead of enablement coverage for a candidate", () => {
    const { container } = render(SkillSourceGroup, {
      props: {
        source: {
          ...source,
          skills: [{
            id: "candidate",
            name: "candidate",
            description: "Candidate Skill.",
            sourceId: source.id,
            sourceName: source.name,
            managementState: "candidate",
            contentHash: "sha256:candidate",
            badge: "Candidate",
            badgeTone: "warning",
            harnesses: [],
            bindings: [
              { harness: "codex", scope: "user", availabilityState: "direct", bindingState: "disabled", targetPath: "/home/test/.agents/skills/candidate" },
              { harness: "claude_code", scope: "user", availabilityState: "indirect", bindingState: "disabled", targetPath: "/home/test/.claude/skills/candidate" },
              { harness: "openclaw", scope: "user", availabilityState: "none", bindingState: "deferred", targetPath: "/home/test/.openclaw/skills/candidate" },
            ],
            updatedRank: 1,
          }],
        },
        layout: "card",
        showHeader: true,
        collapsed: false,
        selectedIds: new Set<string>(),
      },
    });

    expect(screen.getByText("Discovered in 2 Harnesses")).toBeInTheDocument();
    expect(screen.getByLabelText("Codex · Externally available")).toHaveAttribute("data-size", "xs");
    expect(screen.getByLabelText("Claude Code · Externally available")).toBeInTheDocument();
    expect(screen.queryByLabelText("OpenClaw · Not detected")).not.toBeInTheDocument();
    expect(screen.queryByLabelText("Harness enablement status")).not.toBeInTheDocument();
    expect(screen.queryByText("0/5")).not.toBeInTheDocument();
    const card = container.querySelector("article");
    expect(card).not.toHaveClass("min-h-[144px]");
    expect(card).toHaveClass("min-h-0");
    expect(card).toHaveClass("grid-cols-[22px_minmax(0,1fr)]");
    expect(card).not.toHaveClass("grid-cols-[22px_minmax(0,1fr)_28px]");
    expect(container.querySelector('[data-slot="skill-card-open"]')).toHaveClass("absolute");
    expect(container.querySelector('[data-slot="skill-card-content"]')).not.toHaveClass("pr-8");
    expect(container.querySelector('[data-slot="skill-card-title"]')).toHaveClass("pr-8");
    expect(container.querySelector('[data-slot="skill-card-candidate-evidence"]')).toHaveClass("w-full");
    expect(container.querySelector('[data-slot="skill-card-description"]')).toHaveClass("w-full");
  });

  it("uses a compact two-line description for managed Skill cards", () => {
    const { container } = render(SkillSourceGroup, {
      props: {
        source: {
          ...source,
          skills: [{
            id: "managed-card",
            name: "managed-card",
            description: "A long managed Skill description that should use two lines before truncating the remaining text in card layout.",
            sourceId: source.id,
            sourceName: source.name,
            managementState: "managed",
            contentHash: "sha256:managed-card",
            badge: "Managed",
            badgeTone: "accent",
            harnesses: ["codex"],
            bindings: [{ harness: "codex", scope: "user", availabilityState: "direct", bindingState: "direct_enabled", targetPath: "/home/test/.agents/skills/managed-card" }],
            updatedRank: 1,
          }],
        },
        layout: "card",
        showHeader: true,
        collapsed: false,
        selectedIds: new Set<string>(),
      },
    });

    expect(container.querySelector("article")).not.toHaveClass("min-h-[204px]");
    expect(container.querySelector("article")).toHaveClass("grid-rows-[auto_auto]");
    expect(container.querySelector('[data-slot="skill-card-description"]')).toHaveClass("line-clamp-2", "whitespace-normal");
    expect(container.querySelector('[data-slot="skill-card-description"]')).not.toHaveClass("whitespace-nowrap");
  });
});
