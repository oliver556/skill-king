// TC-025: Web 全屏设置工作区分组导航与搜索过滤
import { fireEvent, screen, waitFor } from "@testing-library/vue";
import { defineComponent, shallowRef } from "vue";
import { createMemoryHistory, createRouter } from "vue-router";
import { beforeEach, describe, expect, it, vi } from "vitest";

import { createLocalePlugin, LOCALE_STORAGE_KEY } from "@/i18n";
import { render } from "@/test/render";
import type { ToolSettingsResponse, ToolSettingsUpdateRequest } from "@/features/tools/types";
import type { AppSettingsResponse, AppSettingsUpdateRequest, DoctorReport, HealthResponse } from "../types";
import SettingsPage from "../pages/SettingsPage.vue";

const mocks = vi.hoisted(() => ({
  appSettingsData: undefined as ReturnType<typeof shallowRef<AppSettingsResponse | undefined>> | undefined,
  toolSettingsData: undefined as ReturnType<typeof shallowRef<ToolSettingsResponse | undefined>> | undefined,
  doctorData: undefined as ReturnType<typeof shallowRef<DoctorReport | undefined>> | undefined,
  doctorPending: undefined as ReturnType<typeof shallowRef<boolean>> | undefined,
  doctorError: undefined as ReturnType<typeof shallowRef<Error | null>> | undefined,
  healthData: undefined as ReturnType<typeof shallowRef<HealthResponse | undefined>> | undefined,
  updateSettingsPending: undefined as ReturnType<typeof shallowRef<boolean>> | undefined,
  updateToolPending: undefined as ReturnType<typeof shallowRef<boolean>> | undefined,
  runDoctorPending: undefined as ReturnType<typeof shallowRef<boolean>> | undefined,
  runDoctorError: undefined as ReturnType<typeof shallowRef<Error | null>> | undefined,
  updateSettingsMutate: vi.fn<(payload: AppSettingsUpdateRequest) => Promise<AppSettingsResponse>>(),
  updateToolMutate: vi.fn<(payload: ToolSettingsUpdateRequest) => Promise<ToolSettingsResponse>>(),
  runDoctorMutate: vi.fn<() => Promise<DoctorReport>>(),
  refetchSettings: vi.fn(),
  refetchToolSettings: vi.fn(),
  refetchDoctor: vi.fn(),
}));

vi.mock("../queries", () => ({
  useAppSettingsQuery: () => ({
    data: mocks.appSettingsData!,
    refetch: mocks.refetchSettings,
  }),
  useDoctorQuery: () => ({
    data: mocks.doctorData!,
    isPending: mocks.doctorPending!,
    error: mocks.doctorError!,
    refetch: mocks.refetchDoctor,
  }),
  useHealthQuery: () => ({
    data: mocks.healthData!,
  }),
}));

vi.mock("../mutations", () => ({
  useUpdateSettingsMutation: () => ({
    isPending: mocks.updateSettingsPending!,
    mutateAsync: mocks.updateSettingsMutate,
  }),
  useRunDoctorMutation: () => ({
    isPending: mocks.runDoctorPending!,
    error: mocks.runDoctorError!,
    mutateAsync: mocks.runDoctorMutate,
  }),
}));

vi.mock("@/features/tools/queries", () => ({
  useToolSettingsQuery: () => ({
    data: mocks.toolSettingsData!,
    refetch: mocks.refetchToolSettings,
  }),
}));

vi.mock("@/features/tools/mutations", () => ({
  useUpdateToolSettingsMutation: () => ({
    isPending: mocks.updateToolPending!,
    mutateAsync: mocks.updateToolMutate,
  }),
}));

const sampleToolSettings: ToolSettingsResponse = {
  npmRegistryMode: "official",
  customNpmRegistry: "",
  fallbackToOfficial: true,
  effectiveNpmRegistry: "https://registry.npmjs.org/",
  systemNpmRegistry: "https://mirrors.corp.internal/npm/",
  officialNpmRegistry: "https://registry.npmjs.org/",
};

const sampleSettings: AppSettingsResponse = {
  general: {
    locale: "en",
    theme: "system",
    autoCheckUpdates: true,
    openBrowserOnStart: true,
    scanOnStartup: true,
    onboardingDoctorCompleted: true,
  },
  harnesses: [
    { id: "codex", label: "Codex", enabled: true, customPath: "", defaultPath: "/Users/test/.agents/skills" },
    { id: "claude_code", label: "Claude Code", enabled: true, customPath: "", defaultPath: "/Users/test/.claude/skills" },
  ],
  backup: {
    autoBackup: true,
    confirmBeforeApply: true,
    retentionDays: 30,
    maxBackups: 50,
  },
  storage: {
    dataDir: "/Users/test/Library/Application Support/skill-king",
    sharedSkillsDir: "/Users/test/Library/Application Support/skill-king/shared/skills",
    pluginPackagesDir: "/Users/test/Library/Application Support/skill-king/plugins/packages",
    pluginInstallationsDir: "/Users/test/Library/Application Support/skill-king/plugins/installations",
    manifestDir: "/Users/test/Library/Application Support/skill-king/manifests",
    backupDir: "/Users/test/Library/Application Support/skill-king/backups",
    databaseFile: "/Users/test/Library/Application Support/skill-king/skill-king.db",
    marketplaceCacheDir: "/Users/test/Library/Application Support/skill-king/cache/marketplace",
    logFile: "/Users/test/Library/Application Support/skill-king/runtime/server.log",
    settingsFile: "/Users/test/Library/Application Support/skill-king/settings.json",
  },
  tools: sampleToolSettings,
};

const sampleDoctor: DoctorReport = {
  checkedAt: "2026-12-17T12:00:00Z",
  version: "0.2.0",
  platform: { os: "darwin", arch: "arm64" },
  service: { name: "skill-king", status: "running", version: "0.2.0", apiRevision: 3, pid: 1234 },
  summary: { overallStatus: "error", total: 3, healthy: 1, warnings: 1, errors: 1, notInstalled: 0, disabled: 0 },
  harnesses: [
    {
      id: "codex",
      label: "Codex",
      enabled: true,
      installed: true,
      status: "healthy",
      assetPath: "/Users/test/.agents/skills",
      configPath: "/Users/test/.codex",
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
      status: "error",
      assetPath: "/Users/test/.claude/skills",
      configPath: "/Users/test/.claude",
      usingCustomPath: false,
      exists: true,
      readable: true,
      writable: false,
      message: "Asset directory is read-only (Apply is blocked)",
      remediation: 'Grant write permission before applying changes: chmod u+rwX "/Users/test/.claude/skills"',
    },
  ],
  storage: [
    {
      id: "canonical_store",
      label: "Canonical Store",
      kind: "directory",
      path: "/Users/test/Library/Application Support/skill-king/shared/skills",
      status: "warning",
      exists: false,
      readable: false,
      writable: false,
      message: "Canonical Store is not initialized yet",
      remediation: 'Run mkdir -p "/Users/test/Library/Application Support/skill-king/shared/skills"',
    },
  ],
  sanitizedReport: "Skill King Doctor Report (~/.claude/skills)",
};

async function renderSettingsPage(initialPath = "/settings") {
  const router = createRouter({
    history: createMemoryHistory(),
    routes: [
      { path: "/settings", component: SettingsPage },
      { path: "/overview", component: defineComponent({ template: "<div>Overview</div>" }) },
    ],
  });
  await router.push(initialPath);
  await router.isReady();
  return render(SettingsPage, {
    global: { plugins: [createLocalePlugin(), router] },
  });
}

describe("SettingsPage", () => {
  beforeEach(() => {
    window.localStorage.removeItem(LOCALE_STORAGE_KEY);
    mocks.appSettingsData = shallowRef(sampleSettings);
    mocks.toolSettingsData = shallowRef(sampleToolSettings);
    mocks.doctorData = shallowRef(sampleDoctor);
    mocks.doctorPending = shallowRef(false);
    mocks.doctorError = shallowRef(null);
    mocks.healthData = shallowRef({ ok: true, version: "0.2.0", service: "skill-king", apiRevision: 3 });
    mocks.updateSettingsPending = shallowRef(false);
    mocks.updateToolPending = shallowRef(false);
    mocks.runDoctorPending = shallowRef(false);
    mocks.runDoctorError = shallowRef(null);
    mocks.updateSettingsMutate.mockReset().mockResolvedValue(sampleSettings);
    mocks.updateToolMutate.mockReset().mockResolvedValue(sampleToolSettings);
    mocks.runDoctorMutate.mockReset().mockResolvedValue(sampleDoctor);
  });

  it("switches sections, displays real storage paths, and saves general and backup settings", async () => {
    await renderSettingsPage();

    // Starts on General
    expect(screen.getByRole("heading", { name: "General" })).toBeInTheDocument();
    await fireEvent.click(screen.getByRole("button", { name: "Save general settings" }));
    await waitFor(() => {
      expect(mocks.updateSettingsMutate).toHaveBeenCalledWith({
        general: {
          locale: "en",
          theme: "system",
          autoCheckUpdates: true,
          scanOnStartup: true,
          openBrowserOnStart: true,
        },
      });
    });
    expect(await screen.findByText("Settings saved")).toBeInTheDocument();

    // Switch to Storage & Backup
    await fireEvent.click(screen.getByTestId("settings-nav-storage"));
    expect(screen.getByRole("heading", { name: "Storage & Backup" })).toBeInTheDocument();
    expect(screen.getByText("/Users/test/Library/Application Support/skill-king/shared/skills")).toBeInTheDocument();

    const retentionInput = screen.getByLabelText("Backup retention (days)");
    await fireEvent.update(retentionInput, "45");
    await fireEvent.click(screen.getByRole("button", { name: "Save backup policy" }));
    await waitFor(() => {
      expect(mocks.updateSettingsMutate).toHaveBeenCalledWith({
        backup: { retentionDays: 45, maxBackups: 50 },
      });
    });

    // Switch to About & Engine
    await fireEvent.click(screen.getByTestId("settings-nav-about"));
    expect(screen.getByRole("heading", { name: "About & Engine" })).toBeInTheDocument();
    expect(screen.getByText("0.2.0")).toBeInTheDocument();
    expect(screen.getByText("darwin/arm64")).toBeInTheDocument();
  });

  it("switches to Doctor panel, shows unwritable harness remediation, and triggers re-run", async () => {
    await renderSettingsPage();

    await fireEvent.click(screen.getByTestId("settings-nav-doctor"));
    expect(screen.getByRole("heading", { name: "Environment Doctor" })).toBeInTheDocument();

    const claudeCard = screen.getByTestId("doctor-harness-claude_code");
    expect(claudeCard).toHaveTextContent("Read-only");
    expect(claudeCard).toHaveTextContent('chmod u+rwX "/Users/test/.claude/skills"');

    await fireEvent.click(screen.getByRole("button", { name: "Run diagnostics" }));
    await waitFor(() => {
      expect(mocks.runDoctorMutate).toHaveBeenCalledOnce();
    });
  });

  it("surfaces inline error when saving Harness settings fails", async () => {
    mocks.updateSettingsMutate.mockRejectedValueOnce(new Error("directory does not exist"));
    await renderSettingsPage("/settings?section=tools-registry");

    expect(screen.getByRole("heading", { name: "Tools & Registry" })).toBeInTheDocument();
    const codexPathInput = screen.getByLabelText("Codex Custom path override (optional)");
    await fireEvent.update(codexPathInput, "/nonexistent/path");

    await fireEvent.click(screen.getByRole("button", { name: "Save Harness settings" }));
    expect(await screen.findByRole("alert")).toHaveTextContent("directory does not exist");
  });
});
