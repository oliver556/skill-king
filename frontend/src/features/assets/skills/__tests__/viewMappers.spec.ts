import { describe, expect, it } from "vitest";

import type { SkillDetailModel, SkillScanModel } from "../types";
import {
  bindingVisualState,
  isSkillAvailableOn,
  mapSkillDetailToRecord,
  mapSkillScanToSources,
  skillBindingCoverage,
} from "../viewMappers";

const scan: SkillScanModel = {
  snapshotId: "snapshot-1",
  scannedAt: "2026-07-15T08:00:00Z",
  sourceGroups: [
    {
      source: {
        id: "canonical-source",
        kind: "canonical",
        name: "Skill King shared",
        repositoryLabel: "openai/skill-king",
        repositoryUrl: "https://github.com/openai/skill-king",
      },
      skills: [
        {
          id: "reviewer",
          name: "reviewer",
          description: "Reviews code changes.",
          version: "1.2.3",
          workflowState: "in_use",
          managementState: "managed",
          availabilityState: "direct",
          sourceId: "canonical-source",
          contentHash: "sha256:skill",
          provenance: {
            kind: "github",
            repositoryId: "github:mattpocock/skills",
            repositoryLabel: "mattpocock/skills",
            repositoryUrl: "https://github.com/mattpocock/skills",
            sourcePath: "skills/reviewer",
            sourceUrl: "https://github.com/openai/skill-king/tree/main/skills/reviewer",
          },
          bindings: [
            {
              harness: "codex",
              scope: "user",
              availabilityState: "direct",
              bindingState: "direct_enabled",
              targetPath: "/home/test/.agents/skills/reviewer",
              observationIds: [],
            },
            {
              harness: "claude_code",
              scope: "user",
              availabilityState: "indirect",
              bindingState: "drifted",
              targetPath: "/home/test/.claude/skills/reviewer",
              observationIds: [],
            },
            {
              harness: "opencode",
              scope: "user",
              availabilityState: "none",
              bindingState: "deferred",
              targetPath: "/home/test/.config/opencode/skills/reviewer",
              observationIds: [],
            },
          ],
        },
      ],
    },
  ],
  diagnostics: [],
};

describe("Skill view mappers", () => {
  it("maps API source, availability, and bindings without synthesizing paths", () => {
    const sources = mapSkillScanToSources(scan);
    const skill = sources[0]?.skills[0];

    expect(sources[0]).toMatchObject({
      id: "github:mattpocock/skills",
      kind: "external",
      name: "mattpocock/skills",
      repositoryLabel: "mattpocock/skills",
      repositoryUrl: "https://github.com/mattpocock/skills",
    });
    expect(skill).toMatchObject({
      id: "reviewer",
      managementState: "managed",
      contentHash: "sha256:skill",
      sourceName: "mattpocock/skills",
      sourceKind: "external",
      repositoryLabel: "mattpocock/skills",
      repositoryUrl: "https://github.com/mattpocock/skills",
      provenance: expect.objectContaining({
        sourceUrl: "https://github.com/openai/skill-king/tree/main/skills/reviewer",
      }),
      availabilityState: "direct",
    });
    expect(skill?.bindings).toEqual([
      expect.objectContaining({ harness: "codex", bindingState: "direct_enabled" }),
      expect.objectContaining({ harness: "claude_code", bindingState: "drifted" }),
      expect.objectContaining({ harness: "opencode", bindingState: "deferred" }),
    ]);
    expect(isSkillAvailableOn(skill!, "claude_code")).toBe(true);
    expect(isSkillAvailableOn(skill!, "opencode")).toBe(false);
    expect(skillBindingCoverage(skill!)).toEqual({ enabled: 1, actionable: 2 });
    expect(skill).not.toHaveProperty("sourcePath");
    expect(bindingVisualState(skill!, [skill!.bindings![0]!])).toBe("enabled");
  });

  it("keeps a native managed Skill in the canonical group", () => {
    const nativeScan: SkillScanModel = {
      ...scan,
      sourceGroups: [{
        ...scan.sourceGroups[0]!,
        skills: [{
          ...scan.sourceGroups[0]!.skills[0]!,
          provenance: { kind: "local_unknown" },
        }],
      }],
    };

    expect(mapSkillScanToSources(nativeScan)[0]).toMatchObject({
      id: "canonical-source",
      kind: "canonical",
      name: "Skill King shared",
    });
  });

  it("merges managed Skills from the same repository and splits different repositories", () => {
    const first = scan.sourceGroups[0]!.skills[0]!;
    const grouped = mapSkillScanToSources({
      ...scan,
      sourceGroups: [{
        ...scan.sourceGroups[0]!,
        skills: [
          first,
          { ...first, id: "reviewer-two", name: "reviewer-two" },
          {
            ...first,
            id: "azure-ai",
            name: "azure-ai",
            provenance: {
              ...first.provenance!,
              repositoryId: "github:microsoft/azure-skills",
              repositoryLabel: "microsoft/azure-skills",
              repositoryUrl: "https://github.com/microsoft/azure-skills",
            },
          },
        ],
      }],
    });

    expect(grouped.map((source) => [source.id, source.skills.length])).toEqual([
      ["github:mattpocock/skills", 2],
      ["github:microsoft/azure-skills", 1],
    ]);
  });

  it("keeps candidate availability external without counting it as enabled", () => {
    const candidateScan: SkillScanModel = {
      ...scan,
      sourceGroups: [{
        ...scan.sourceGroups[0]!,
        skills: [{
          ...scan.sourceGroups[0]!.skills[0]!,
          managementState: "candidate",
          workflowState: "needs_review",
        }],
      }],
    };

    const candidate = mapSkillScanToSources(candidateScan)[0]!.skills[0]!;

    expect(candidate.availabilityState).toBe("direct");
    expect(candidate.harnesses).toEqual([]);
    expect(skillBindingCoverage(candidate)).toEqual({ enabled: 0, actionable: 2 });
    expect(bindingVisualState(candidate, [candidate.bindings![0]!])).toBe("external");
    expect(bindingVisualState(candidate, [candidate.bindings![2]!])).toBe("unavailable");
  });

  it("deduplicates coverage by Harness and aggregates Binding state by priority", () => {
    const summary = scan.sourceGroups[0]!.skills[0]!;
    const duplicateHarnessScan: SkillScanModel = {
      ...scan,
      sourceGroups: [{
        ...scan.sourceGroups[0]!,
        skills: [{
          ...summary,
          bindings: [
            {
              ...summary.bindings[0]!,
              scope: "repo",
              availabilityState: "none",
              bindingState: "disabled",
              targetPath: "/repo/.agents/skills/reviewer",
            },
            summary.bindings[0]!,
            summary.bindings[1]!,
          ],
        }],
      }],
    };

    const skill = mapSkillScanToSources(duplicateHarnessScan)[0]!.skills[0]!;
    const codexBindings = skill.bindings!.filter((binding) => binding.harness === "codex");

    expect(skill.harnesses).toEqual(["codex"]);
    expect(skillBindingCoverage(skill)).toEqual({ enabled: 1, actionable: 2 });
    expect(bindingVisualState(skill, codexBindings)).toBe("enabled");
  });

  it("does not expose a Plugin action without a routable Plugin ID", () => {
    const pluginScan: SkillScanModel = {
      ...scan,
      sourceGroups: [{
        source: { id: "plugin-source", kind: "plugin", name: "Plugin source" },
        skills: [],
      }],
    };

    expect(mapSkillScanToSources(pluginScan)[0]?.action).toBeUndefined();
  });

  it("maps detail document and every backend location verbatim", () => {
    const summary = scan.sourceGroups[0]!.skills[0]!;
    const detail: SkillDetailModel = {
      ...summary,
      source: scan.sourceGroups[0]!.source,
      document: {
        path: "/data/shared/skills/reviewer/SKILL.md",
        raw: "---\nname: reviewer\n---\n\n# Reviewer\n",
        parsed: true,
      },
      physicalLocations: [
        {
          id: "physical-1",
          path: "/mnt/skills/reviewer",
          realPath: "/data/shared/skills/reviewer",
          entryType: "symlink",
          contentHash: "sha256:skill",
        },
      ],
      discoveryObservations: [{
        id: "observation-1",
        physicalLocationId: "physical-1",
        harness: "codex",
        scope: "user",
        relation: "direct",
      }],
      diagnostics: [],
    };

    const result = mapSkillDetailToRecord(detail);

    expect(result.document).toEqual(detail.document);
    expect(result.physicalLocations).toEqual(detail.physicalLocations);
    expect(result.discoveryObservations).toEqual(detail.discoveryObservations);
    expect(result).not.toHaveProperty("sourcePath");
    expect(result.repositoryUrl).toBe("https://github.com/openai/skill-king");
    expect(result.provenance?.sourceUrl).toBe("https://github.com/openai/skill-king/tree/main/skills/reviewer");
    expect(JSON.stringify(result)).not.toContain("/Users/jamison");
  });
});
