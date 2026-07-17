import { describe, expect, it } from "vitest";

import { mapSkillDetail, mapSkillScan } from "../mappers";
import type { SkillScanDto } from "../types";

describe("Skill API mappers", () => {
  it("reports an incompatible service response instead of leaking a map error", () => {
    const incompatibleResponse = {
      summary: { total: 41 },
      rows: [],
    } as unknown as SkillScanDto;

    expect(() => mapSkillScan(incompatibleResponse)).toThrow(
      "Skill API response is incompatible; verify the frontend is connected to the Skill King backend.",
    );
  });

  it("keeps availability and binding states on separate axes", () => {
    const result = mapSkillScan({
      snapshotId: "snapshot-1",
      scannedAt: "2026-07-15T08:00:00Z",
      sourceGroups: [
        {
          source: {
            id: "canonical-source",
            kind: "canonical",
            name: "Skill King shared",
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
              bindings: [
                {
                  harness: "codex",
                  scope: "user",
                  availabilityState: "direct",
                  bindingState: "conflict",
                  targetPath: "/home/test/.agents/skills/reviewer",
                  observationIds: ["observation-codex"],
                },
                {
                  harness: "claude_code",
                  scope: "user",
                  availabilityState: "indirect",
                  bindingState: "drifted",
                  targetPath: "/home/test/.claude/skills/reviewer",
                  observationIds: ["observation-claude"],
                },
                {
                  harness: "cursor",
                  scope: "repo",
                  availabilityState: "direct",
                  bindingState: "plugin_provided",
                  targetPath: "/repo/.cursor/skills/reviewer",
                  observationIds: ["observation-cursor"],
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
    });

    const skill = result.sourceGroups[0]?.skills[0];
    expect(skill).toMatchObject({
      workflowState: "in_use",
      managementState: "managed",
      availabilityState: "direct",
    });
    expect(skill?.bindings).toEqual([
      expect.objectContaining({ harness: "codex", availabilityState: "direct", bindingState: "conflict" }),
      expect.objectContaining({ harness: "claude_code", availabilityState: "indirect", bindingState: "drifted" }),
      expect.objectContaining({ harness: "cursor", availabilityState: "direct", bindingState: "plugin_provided" }),
      expect.objectContaining({ harness: "opencode", availabilityState: "none", bindingState: "deferred" }),
    ]);
    expect(skill?.provenance).toBeUndefined();
  });

  it("preserves repository provenance, physical locations, observations, and diagnostics", () => {
    const result = mapSkillDetail({
      id: "plugin-skill",
      name: "plugin-skill",
      description: "Owned by a Plugin.",
      workflowState: "in_use",
      managementState: "plugin_component",
      availabilityState: "direct",
      sourceId: "plugin-source",
      originPluginId: "plugin-sites",
      contentHash: "sha256:plugin-skill",
      provenance: {
        kind: "plugin",
        repositoryId: "github:openai/sites",
        repositoryLabel: "openai/sites",
        repositoryUrl: "https://github.com/openai/sites",
        revision: "main",
        sourcePath: "skills/plugin-skill",
        sourceUrl: "https://github.com/openai/sites/tree/main/skills/plugin-skill",
        evidenceKind: "plugin_manifest",
      },
      bindings: [
        {
          harness: "claude_code",
          scope: "user",
          bindingState: "plugin_provided",
          availabilityState: "direct",
          targetPath: "/plugins/sites/skills/plugin-skill",
          observationIds: ["observation-plugin"],
        },
      ],
      source: {
        id: "plugin-source",
        kind: "plugin",
        name: "Sites Plugin",
        pluginId: "plugin-sites",
        repositoryId: "github:openai/sites",
        repositoryLabel: "openai/sites",
        repositoryUrl: "https://github.com/openai/sites",
      },
      document: {
        path: "/plugins/sites/skills/plugin-skill/SKILL.md",
        raw: "---\nname: plugin-skill\n---\n",
        parsed: true,
      },
      physicalLocations: [
        {
          id: "location-plugin",
          path: "/plugins/sites/skills/plugin-skill",
          realPath: "/plugins/sites/skills/plugin-skill",
          entryType: "directory",
          contentHash: "sha256:plugin-skill",
        },
      ],
      discoveryObservations: [
        {
          id: "observation-plugin",
          physicalLocationId: "location-plugin",
          harness: "claude_code",
          scope: "user",
          relation: "plugin_owned",
        },
      ],
      diagnostics: [
        {
          code: "plugin_notice",
          severity: "info",
          message: "Lifecycle belongs to the Plugin.",
          recoverable: true,
          path: "/plugins/sites/skills/plugin-skill",
          physicalLocationId: "location-plugin",
          observationId: "observation-plugin",
          skillId: "plugin-skill",
          harness: "claude_code",
        },
      ],
    });

    expect(result.source).toEqual({
      id: "plugin-source",
      kind: "plugin",
      name: "Sites Plugin",
      pluginId: "plugin-sites",
      repositoryId: "github:openai/sites",
      repositoryLabel: "openai/sites",
      repositoryUrl: "https://github.com/openai/sites",
    });
    expect(result.provenance).toEqual({
      kind: "plugin",
      repositoryId: "github:openai/sites",
      repositoryLabel: "openai/sites",
      repositoryUrl: "https://github.com/openai/sites",
      revision: "main",
      sourcePath: "skills/plugin-skill",
      sourceUrl: "https://github.com/openai/sites/tree/main/skills/plugin-skill",
      evidenceKind: "plugin_manifest",
    });
    expect(result.physicalLocations).toEqual([
      expect.objectContaining({ id: "location-plugin", entryType: "directory" }),
    ]);
    expect(result.discoveryObservations).toEqual([
      expect.objectContaining({ harness: "claude_code", relation: "plugin_owned" }),
    ]);
    expect(result.diagnostics).toEqual([
      expect.objectContaining({ code: "plugin_notice", harness: "claude_code" }),
    ]);
  });
});
