import type { Page } from "@playwright/test";
import { toolsFixture } from "./ai-tools";

const DETERMINISTIC_AVATAR_SVG = `<svg xmlns="http://www.w3.org/2000/svg" width="80" height="80" viewBox="0 0 80 80">
  <rect width="80" height="80" rx="14" fill="#182234"/>
  <text x="40" y="48" text-anchor="middle" font-family="ui-monospace, monospace" font-size="26" font-weight="700" fill="#7dd3fc">SK</text>
</svg>`;

const FIXED_TIMESTAMP = "2026-07-19T08:00:00Z";

export const managedSkillDetailFixture = {
  id: "finesse-ui",
  name: "finesse-ui",
  description: "High-craft UI guidance for desktop and web interfaces.",
  version: "1.0.0",
  workflowState: "in_use",
  managementState: "managed",
  availabilityState: "direct",
  sourceId: "shared",
  contentHash: "sha256:finesse-ui",
  upstreamState: "tracked",
  customizationState: "clean",
  baseContentHash: "sha256:finesse-ui",
  upstreamRevision: "0123456789abcdef0123456789abcdef01234567",
  provenance: {
    kind: "github",
    repositoryId: "openai/skill-king",
    repositoryLabel: "openai/skill-king",
    repositoryUrl: "https://github.com/openai/skill-king",
    revision: "0123456789abcdef0123456789abcdef01234567",
    sourcePath: "skills/finesse-ui",
    sourceUrl: "https://github.com/openai/skill-king/tree/main/skills/finesse-ui",
    evidenceKind: "verified_catalog",
  },
  bindings: [
    {
      harness: "codex",
      scope: "user",
      bindingState: "direct_enabled",
      availabilityState: "direct",
      targetPath: "/fixture/home/.agents/skills/finesse-ui",
      observationIds: ["obs-1"],
    },
    {
      harness: "claude_code",
      scope: "user",
      bindingState: "direct_enabled",
      availabilityState: "direct",
      targetPath: "/fixture/home/.claude/skills/finesse-ui",
      observationIds: ["obs-2"],
    },
    {
      harness: "cursor",
      scope: "user",
      bindingState: "disabled",
      availabilityState: "none",
      targetPath: "/fixture/home/.cursor/skills/finesse-ui",
      observationIds: [],
    },
    {
      harness: "antigravity",
      scope: "user",
      bindingState: "direct_enabled",
      availabilityState: "direct",
      targetPath: "/fixture/home/.gemini/config/skills/finesse-ui",
      observationIds: ["obs-3"],
    },
    {
      harness: "opencode",
      scope: "user",
      bindingState: "deferred",
      availabilityState: "none",
      targetPath: "/fixture/home/.config/opencode/skills/finesse-ui",
      observationIds: [],
    },
    {
      harness: "openclaw",
      scope: "user",
      bindingState: "deferred",
      availabilityState: "none",
      targetPath: "/fixture/home/.openclaw/skills/finesse-ui",
      observationIds: [],
    },
  ],
  source: {
    id: "shared",
    kind: "canonical",
    name: "Shared store",
    repositoryId: "openai/skill-king",
    repositoryLabel: "openai/skill-king",
    repositoryUrl: "https://github.com/openai/skill-king",
  },
  document: {
    path: "/fixture/data/shared/skills/finesse-ui/SKILL.md",
    raw: [
      "# finesse-ui",
      "",
      "Design and audit high-craft web interfaces with clear visual hierarchy, crisp typography, and resilient responsive layouts.",
      "",
      "## Checklist",
      ...Array.from({ length: 24 }, (_, idx) => `- Guideline ${idx + 1}: Keep spacing, contrast, and interaction feedback consistent.`),
    ].join("\n"),
    parsed: true,
  },
  physicalLocations: [
    {
      id: "loc-canonical",
      path: "/fixture/data/shared/skills/finesse-ui",
      realPath: "/fixture/data/shared/skills/finesse-ui",
      entryType: "directory",
      contentHash: "sha256:finesse-ui",
    },
    {
      id: "loc-codex",
      path: "/fixture/home/.agents/skills/finesse-ui",
      realPath: "/fixture/data/shared/skills/finesse-ui",
      entryType: "symlink",
      contentHash: "sha256:finesse-ui",
    },
  ],
  discoveryObservations: [
    { id: "obs-1", physicalLocationId: "loc-codex", harness: "codex", scope: "user", relation: "direct" },
    { id: "obs-2", physicalLocationId: "loc-canonical", harness: "claude_code", scope: "user", relation: "direct" },
    { id: "obs-3", physicalLocationId: "loc-canonical", harness: "antigravity", scope: "user", relation: "direct" },
  ],
  diagnostics: [],
};

export const managedSkillsScanFixture = {
  snapshotId: "snap-managed-fixture",
  scannedAt: FIXED_TIMESTAMP,
  catalogMatchPending: false,
  sourceGroups: [
    {
      source: {
        id: "shared",
        kind: "canonical",
        name: "Shared store",
        repositoryId: "openai/skill-king",
        repositoryLabel: "openai/skill-king",
        repositoryUrl: "https://github.com/openai/skill-king",
      },
      skills: [
        {
          id: managedSkillDetailFixture.id,
          name: managedSkillDetailFixture.name,
          description: managedSkillDetailFixture.description,
          version: managedSkillDetailFixture.version,
          workflowState: managedSkillDetailFixture.workflowState,
          managementState: managedSkillDetailFixture.managementState,
          availabilityState: managedSkillDetailFixture.availabilityState,
          sourceId: managedSkillDetailFixture.sourceId,
          contentHash: managedSkillDetailFixture.contentHash,
          upstreamState: managedSkillDetailFixture.upstreamState,
          customizationState: managedSkillDetailFixture.customizationState,
          baseContentHash: managedSkillDetailFixture.baseContentHash,
          upstreamRevision: managedSkillDetailFixture.upstreamRevision,
          provenance: managedSkillDetailFixture.provenance,
          bindings: managedSkillDetailFixture.bindings,
        },
        {
          id: "api-guard",
          name: "api-guard",
          description: "Validate OpenAPI contracts and HTTP error boundaries before shipping.",
          version: "1.2.0",
          workflowState: "in_use",
          managementState: "managed",
          availabilityState: "direct",
          sourceId: "shared",
          contentHash: "sha256:api-guard",
          upstreamState: "native",
          customizationState: "clean",
          bindings: [
            {
              harness: "codex",
              scope: "user",
              bindingState: "direct_enabled",
              availabilityState: "direct",
              targetPath: "/fixture/home/.agents/skills/api-guard",
              observationIds: [],
            },
            {
              harness: "claude_code",
              scope: "user",
              bindingState: "disabled",
              availabilityState: "none",
              targetPath: "/fixture/home/.claude/skills/api-guard",
              observationIds: [],
            },
          ],
        },
      ],
    },
  ],
  diagnostics: [],
};

export const reviewSkillsScanFixture = {
  snapshotId: "snap-review-fixture",
  scannedAt: FIXED_TIMESTAMP,
  catalogMatchPending: false,
  sourceGroups: [
    {
      source: {
        id: "external:codex",
        kind: "external",
        name: "Codex local",
      },
      skills: [
        {
          id: "candidate/draft-helper",
          name: "draft-helper",
          description: "External candidate skill awaiting review.",
          workflowState: "needs_review",
          managementState: "candidate",
          availabilityState: "direct",
          sourceId: "external:codex",
          contentHash: "sha256:draft-helper",
          bindings: [
            {
              harness: "codex",
              scope: "user",
              bindingState: "external_direct",
              availabilityState: "direct",
              targetPath: "/fixture/home/.agents/skills/draft-helper",
              observationIds: [],
            },
          ],
        },
      ],
    },
  ],
  diagnostics: [],
};

export const clientsFixture = {
  scannedAt: FIXED_TIMESTAMP,
  clients: [
    { id: "codex", name: "Codex", installed: true, detectionMethod: "path", executablePath: "/usr/local/bin/codex" },
    { id: "claude_code", name: "Claude Code", installed: true, detectionMethod: "path", executablePath: "/opt/homebrew/bin/claude" },
    { id: "cursor", name: "Cursor", installed: true, detectionMethod: "app", executablePath: "/Applications/Cursor.app" },
    { id: "antigravity", name: "Antigravity", installed: true, detectionMethod: "dir", executablePath: "/fixture/home/.gemini/config" },
    { id: "opencode", name: "OpenCode", installed: false, detectionMethod: "none" },
    { id: "openclaw", name: "OpenClaw", installed: false, detectionMethod: "none" },
  ],
};

export const toolSettingsFixture = {
  npmRegistryMode: "official",
  customNpmRegistry: "",
  fallbackToOfficial: true,
  officialNpmRegistry: "https://registry.npmjs.org/",
  systemNpmRegistry: "https://registry.npmjs.org/",
  effectiveNpmRegistry: "https://registry.npmjs.org/",
};

const pluginCapabilities = {
  discover: true,
  remove: true,
  updateMode: "reinstall",
  enableDisable: true,
  hotReload: false,
  scope: "user",
};

export const sitesPluginFixture = {
  id: "sites",
  selector: "sites@community",
  name: "sites",
  description: "Inspect and manage static site deployments directly from Codex.",
  marketplaceName: "community",
  sourceKind: "marketplace",
  sourcePath: "/fixture/community/sites",
  runtimePath: "/fixture/codex/cache/community/sites/1.0.0",
  installedVersion: "1.0.0",
  availableVersion: "1.1.0",
  contentHash: "sha256:sites",
  installationState: "installed",
  enabledState: "enabled",
  updateState: "update_available",
  healthState: "healthy",
  components: [
    {
      id: "skill:deploy-site",
      name: "deploy-site",
      kind: "skill",
      relativePath: "skills/deploy-site",
      contentHash: "sha256:deploy-site",
    },
  ],
  capabilities: pluginCapabilities,
  diagnostics: [],
};

export const pluginsSnapshotFixture = {
  plugins: [
    sitesPluginFixture,
    {
      ...sitesPluginFixture,
      id: "codex:openai-bundled:browser",
      selector: "browser@openai-bundled",
      name: "browser",
      description: "Bundled browser automation tools for local verification.",
      marketplaceName: "openai-bundled",
      sourceKind: "bundled",
      sourcePath: "/fixture/openai/browser",
      runtimePath: "/fixture/codex/cache/openai-bundled/browser/1.0.0",
      availableVersion: "1.0.0",
      contentHash: "sha256:browser",
      updateState: "auto_managed",
      components: [
        {
          id: "skill:browse",
          name: "browse",
          kind: "skill",
          relativePath: "skills/browse",
          contentHash: "sha256:browse",
        },
      ],
    },
  ],
  summary: {
    installed: 2,
    enabled: 2,
    disabled: 0,
    needsAttention: 0,
    components: 2,
  },
  scannedAt: FIXED_TIMESTAMP,
  diagnostics: [],
};

export const marketplaceSkillItemFixture = {
  id: "skillssh:vuejs-ai/skills:vue-best-practices",
  name: "vue-best-practices",
  description: "Vue 3 composition API, reactivity, and TypeScript component practices.",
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
};

export const marketplacePageFixture = {
  items: [
    marketplaceSkillItemFixture,
    {
      id: "skillssh:openai/skills:skill-creator",
      name: "skill-creator",
      description: "Author, validate, and package reusable agent Skills.",
      repository: "openai/skills",
      repositoryUrl: "https://github.com/openai/skills",
      skillId: "skill-creator",
      catalogUrl: "https://skills.sh/openai/skills/skill-creator",
      catalogSource: "skills.sh",
      installs: 6420,
      trustLevel: "source_verified",
      resolutionStatus: "resolved",
      scanStatus: "not_scanned",
      installationStatus: "installed",
      localSkillId: "finesse-ui",
      localSkillState: "in_use",
    },
  ],
  total: 2,
  offset: 0,
  limit: 20,
  hasMore: false,
  fetchedAt: FIXED_TIMESTAMP,
  cacheStatus: "fresh",
};

export const marketplaceDetailFixture = {
  item: marketplaceSkillItemFixture,
  resolved: {
    repository: "vuejs-ai/skills",
    repositoryUrl: "https://github.com/vuejs-ai/skills",
    revision: "0123456789abcdef0123456789abcdef01234567",
    sourcePath: "skills/vue-best-practices",
    sourceUrl: "https://github.com/vuejs-ai/skills/tree/0123456789abcdef0123456789abcdef01234567/skills/vue-best-practices",
    contentHash: "sha256:0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef",
    name: "vue-best-practices",
    description: "Vue 3 composition API, reactivity, and TypeScript component practices.",
    document: "# Vue Best Practices\n\nPrefer `<script setup lang=\"ts\">` and explicit typed props.",
    files: [{ path: "skills/vue-best-practices/SKILL.md", size: 78 }],
    totalBytes: 78,
    trustLevel: "source_verified",
    resolutionStatus: "resolved",
  },
  fetchedAt: FIXED_TIMESTAMP,
  cacheStatus: "fresh",
};

export const overviewFixture = {
  summary: {
    skills: { total: 3, inUse: 2, needsReview: 1 },
    slashCommands: { total: 2, inUse: 2, needsReview: 0 },
    mcpServers: { total: 2, inUse: 2, needsReview: 0 },
    plugins: { total: 2, inUse: 2, needsReview: 1 },
    rules: { total: 0, inUse: 0, needsReview: 0 },
    hooks: { total: 0, inUse: 0, needsReview: 0 },
    harnessRoots: 4,
  },
  queues: [
    {
      kind: "skill",
      label: "Skills to review",
      count: 1,
      route: "/assets?kind=skills&state=review",
      description: "1 discovered skill waiting for adoption.",
    },
  ],
  harnesses: [
    { id: "codex", label: "Codex", enabled: true, detected: true },
    { id: "claude_code", label: "Claude Code", enabled: true, detected: true },
    { id: "cursor", label: "Cursor", enabled: true, detected: true },
    { id: "antigravity", label: "Antigravity", enabled: true, detected: true },
  ],
  serviceStatus: {
    running: true,
    version: "0.1.0-e2e",
    address: "http://127.0.0.1:8001",
    port: 8001,
    recentScanAt: FIXED_TIMESTAMP,
    inventoryHealthy: true,
    degradedModules: [],
  },
};

export const appSettingsFixture = {
  general: {
    locale: "en",
    theme: "dark",
    autoCheckUpdates: true,
    openBrowserOnStart: true,
    scanOnStartup: true,
    onboardingDoctorCompleted: true,
  },
  harnesses: [
    { id: "codex", label: "Codex", enabled: true, customPath: "", defaultPath: "/fixture/home/.agents/skills" },
    { id: "claude_code", label: "Claude Code", enabled: true, customPath: "", defaultPath: "/fixture/home/.claude/skills" },
    { id: "cursor", label: "Cursor", enabled: true, customPath: "", defaultPath: "/fixture/home/.cursor/skills" },
    { id: "antigravity", label: "Antigravity", enabled: true, customPath: "", defaultPath: "/fixture/home/.gemini/config/skills" },
    { id: "opencode", label: "OpenCode", enabled: false, customPath: "", defaultPath: "/fixture/home/.config/opencode/skills" },
    { id: "openclaw", label: "OpenClaw", enabled: false, customPath: "", defaultPath: "/fixture/home/.openclaw/skills" },
  ],
  backup: {
    autoBackup: true,
    confirmBeforeApply: true,
    retentionDays: 30,
    maxBackups: 50,
  },
  storage: {
    dataDir: "/fixture/data",
    sharedSkillsDir: "/fixture/data/shared/skills",
    pluginPackagesDir: "/fixture/data/plugins/packages",
    pluginInstallationsDir: "/fixture/data/plugins/installations",
    manifestDir: "/fixture/data/manifests",
    backupDir: "/fixture/data/backups",
    databaseFile: "/fixture/data/skill-king.db",
    marketplaceCacheDir: "/fixture/data/cache/marketplace",
    logFile: "/fixture/data/runtime/server.log",
    settingsFile: "/fixture/data/settings.json",
  },
  tools: toolSettingsFixture,
};

export const doctorReportFixture = {
  checkedAt: FIXED_TIMESTAMP,
  version: "0.1.0-e2e",
  platform: { os: "darwin", arch: "arm64" },
  service: { name: "skill-king", status: "running", version: "0.1.0-e2e", apiRevision: 3, pid: 1234 },
  summary: { overallStatus: "healthy", total: 4, healthy: 4, warnings: 0, errors: 0, notInstalled: 0, disabled: 0 },
  harnesses: [
    {
      id: "codex",
      label: "Codex",
      enabled: true,
      installed: true,
      status: "healthy",
      assetPath: "/fixture/home/.agents/skills",
      configPath: "/fixture/home/.codex",
      usingCustomPath: false,
      exists: true,
      readable: true,
      writable: true,
      message: "Codex asset directory is ready and writable",
    },
    {
      id: "claude_code",
      label: "Claude Code",
      enabled: true,
      installed: true,
      status: "healthy",
      assetPath: "/fixture/home/.claude/skills",
      configPath: "/fixture/home/.claude",
      usingCustomPath: false,
      exists: true,
      readable: true,
      writable: true,
      message: "Claude Code asset directory is ready and writable",
    },
  ],
  storage: [
    {
      id: "canonical_store",
      label: "Canonical Store",
      kind: "directory",
      path: "/fixture/data/shared/skills",
      status: "healthy",
      exists: true,
      readable: true,
      writable: true,
      message: "Canonical Store is initialized and writable",
    },
  ],
  sanitizedReport: "Skill King Doctor Report (healthy)",
};

export async function mockAppAPI(page: Page) {
  await page.route(/^https:\/\/github\.com\/[^/]+\.png(\?.*)?$/, (route) =>
    route.fulfill({
      status: 200,
      contentType: "image/svg+xml",
      body: DETERMINISTIC_AVATAR_SVG,
    }),
  );

  await page.route(/^https?:\/\/[^/]+\/api\//, async (route) => {
    const reqUrl = new URL(route.request().url());
    const pathname = decodeURIComponent(reqUrl.pathname);
    const method = route.request().method();

    if (pathname === "/api/health") {
      return route.fulfill({ json: { ok: true, version: "0.1.0-e2e", service: "skill-king", apiRevision: 3 } });
    }
    if (pathname === "/api/overview") {
      return route.fulfill({ json: overviewFixture });
    }
    if (pathname === "/api/clients" || pathname === "/api/clients/scan") {
      return route.fulfill({ json: clientsFixture });
    }
    if (pathname === "/api/skills" || pathname === "/api/skills/scan") {
      const view = reqUrl.searchParams.get("view");
      return route.fulfill({ json: view === "review" ? reviewSkillsScanFixture : managedSkillsScanFixture });
    }
    if (pathname === `/api/skills/${managedSkillDetailFixture.id}`) {
      return route.fulfill({ json: managedSkillDetailFixture });
    }
    if (pathname.startsWith("/api/skills/")) {
      return route.fulfill({
        json: {
          ...managedSkillDetailFixture,
          id: pathname.slice("/api/skills/".length),
          name: pathname.slice("/api/skills/".length),
        },
      });
    }
    if (pathname === "/api/tools" || pathname === "/api/tools/scan") {
      return route.fulfill({ json: toolsFixture });
    }
    if (pathname === "/api/tools/settings") {
      return route.fulfill({ json: toolSettingsFixture });
    }
    if (pathname === "/api/settings") {
      return route.fulfill({ json: appSettingsFixture });
    }
    if (pathname === "/api/doctor" || pathname === "/api/doctor/run") {
      return route.fulfill({ json: doctorReportFixture });
    }
    if (pathname === "/api/plugins" || pathname === "/api/plugins/scan") {
      return route.fulfill({ json: pluginsSnapshotFixture });
    }
    if (pathname === `/api/plugins/${sitesPluginFixture.id}`) {
      return route.fulfill({ json: sitesPluginFixture });
    }
    if (pathname.startsWith("/api/plugins/")) {
      const id = pathname.slice("/api/plugins/".length);
      const match = pluginsSnapshotFixture.plugins.find((item) => item.id === id) ?? sitesPluginFixture;
      return route.fulfill({ json: match });
    }
    if (pathname === "/api/plugin-operations") {
      return route.fulfill({ json: { operations: [] } });
    }
    if (pathname === "/api/operations") {
      return route.fulfill({ json: { operations: [] } });
    }
    if (pathname === "/api/tool-operations") {
      return route.fulfill({ json: { operations: [] } });
    }
    if (pathname === "/api/logs/application") {
      return route.fulfill({ json: { entries: [] } });
    }
    if (pathname === "/api/mcp/servers") {
      return route.fulfill({ json: { servers: [], summary: { total: 0, healthy: 0, issues: 0 } } });
    }
    if (pathname === "/api/commands") {
      return route.fulfill({ json: { items: [], summary: { total: 0, synced: 0, drifted: 0 } } });
    }
    if (pathname === "/api/hooks") {
      return route.fulfill({ json: { items: [], summary: { total: 0, healthy: 0, zombie: 0, disabled: 0 } } });
    }
    if (pathname === "/api/rules") {
      return route.fulfill({ json: { rules: [], targets: [] } });
    }
    if (pathname === "/api/marketplace/skills/popular" || pathname === "/api/marketplace/skills/search") {
      return route.fulfill({ json: marketplacePageFixture });
    }
    if (pathname.startsWith("/api/marketplace/skills/items/") && pathname.endsWith("/install-intents") && method === "POST") {
      return route.fulfill({
        status: 201,
        json: {
          intent: {
            id: "intent-vue-best-practices",
            itemId: marketplaceSkillItemFixture.id,
            createdAt: FIXED_TIMESTAMP,
            expiresAt: FIXED_TIMESTAMP,
          },
          resolved: marketplaceDetailFixture.resolved,
        },
      });
    }
    if (pathname.startsWith("/api/marketplace/skills/items/")) {
      return route.fulfill({ json: marketplaceDetailFixture });
    }
    if (pathname.startsWith("/api/marketplace/skill-install-intents/") && pathname.endsWith("/plans") && method === "POST") {
      return route.fulfill({
        status: 201,
        json: {
          id: "plan-install-vue",
          skillId: "finesse-ui",
          kind: "install",
          status: "draft",
          snapshotId: "snap-managed-fixture",
          planHash: "sha256:plan-install-vue",
          sourcePath: "/fixture/staging/vue-best-practices",
          targetPath: "/fixture/data/shared/skills/vue-best-practices",
          expectedContentHash: marketplaceDetailFixture.resolved.contentHash,
          risks: [],
          conflicts: [],
          actions: [
            {
              id: "act-1",
              order: 0,
              kind: "copy_skill",
              description: "Install vue-best-practices into shared store",
              sourcePath: "/fixture/staging/vue-best-practices",
              targetPath: "/fixture/data/shared/skills/vue-best-practices",
              expectedContentHash: marketplaceDetailFixture.resolved.contentHash,
            },
          ],
          canApply: true,
          createdAt: FIXED_TIMESTAMP,
          expiresAt: FIXED_TIMESTAMP,
        },
      });
    }
    if (pathname.startsWith("/api/plans/") && pathname.endsWith("/apply") && method === "POST") {
      return route.fulfill({
        json: {
          operationId: "op-install-1",
          planId: pathname.split("/")[3],
          applied: true,
          rolledBack: false,
          completedAt: FIXED_TIMESTAMP,
          snapshot: managedSkillsScanFixture,
        },
      });
    }

    return route.fulfill({ status: 404, json: { error: { code: "not_found", message: pathname } } });
  });
}
