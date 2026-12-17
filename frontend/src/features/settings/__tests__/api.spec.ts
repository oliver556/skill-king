import { afterEach, describe, expect, it, vi } from "vitest";

import { getDoctorReport, getHealth, getSettings, runDoctor, updateSettings } from "../api";

afterEach(() => vi.unstubAllGlobals());

describe("Settings & Doctor API", () => {
  it("loads application settings from /api/settings", async () => {
    const response = {
      general: {
        locale: "zh-CN",
        theme: "system",
        autoCheckUpdates: true,
        openBrowserOnStart: true,
        scanOnStartup: true,
        onboardingDoctorCompleted: false,
      },
      harnesses: [],
      backup: { autoBackup: true, confirmBeforeApply: true, retentionDays: 30, maxBackups: 50 },
      storage: {
        dataDir: "/tmp/sk",
        sharedSkillsDir: "/tmp/sk/shared/skills",
        pluginPackagesDir: "/tmp/sk/plugins/packages",
        pluginInstallationsDir: "/tmp/sk/plugins/installations",
        manifestDir: "/tmp/sk/manifests",
        backupDir: "/tmp/sk/backups",
        databaseFile: "/tmp/sk/skill-king.db",
        marketplaceCacheDir: "/tmp/sk/cache/marketplace",
        logFile: "/tmp/sk/runtime/server.log",
        settingsFile: "/tmp/sk/settings.json",
      },
    };
    const fetchMock = vi.fn().mockResolvedValue({ ok: true, status: 200, json: vi.fn().mockResolvedValue(response) });
    vi.stubGlobal("fetch", fetchMock);

    await expect(getSettings()).resolves.toEqual(response);
    expect(fetchMock).toHaveBeenCalledWith("/api/settings");
  });

  it("updates application settings via PUT /api/settings", async () => {
    const payload = {
      general: { locale: "en" as const, theme: "dark" as const },
      backup: { retentionDays: 60, maxBackups: 100 },
    };
    const fetchMock = vi.fn().mockResolvedValue({ ok: true, status: 200, json: vi.fn().mockResolvedValue({ general: payload.general }) });
    vi.stubGlobal("fetch", fetchMock);

    await updateSettings(payload);
    expect(fetchMock).toHaveBeenCalledWith("/api/settings", {
      method: "PUT",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(payload),
    });
  });

  it("loads and triggers environment doctor via /api/doctor and /api/doctor/run", async () => {
    const report = {
      checkedAt: "2026-12-17T12:00:00Z",
      version: "0.1.0",
      platform: { os: "darwin", arch: "arm64" },
      service: { name: "skill-king", status: "running", version: "0.1.0", apiRevision: 3, pid: 100 },
      summary: { overallStatus: "healthy", total: 13, healthy: 13, warnings: 0, errors: 0, notInstalled: 0, disabled: 0 },
      harnesses: [],
      storage: [],
      sanitizedReport: "Skill King Doctor Report",
    };
    const fetchMock = vi.fn().mockResolvedValue({ ok: true, status: 200, json: vi.fn().mockResolvedValue(report) });
    vi.stubGlobal("fetch", fetchMock);

    await expect(getDoctorReport()).resolves.toEqual(report);
    expect(fetchMock).toHaveBeenCalledWith("/api/doctor");

    await expect(runDoctor()).resolves.toEqual(report);
    expect(fetchMock).toHaveBeenCalledWith("/api/doctor/run", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({}),
    });
  });

  it("loads health status from /api/health", async () => {
    const health = { ok: true, version: "0.1.0", service: "skill-king", apiRevision: 3 };
    const fetchMock = vi.fn().mockResolvedValue({ ok: true, status: 200, json: vi.fn().mockResolvedValue(health) });
    vi.stubGlobal("fetch", fetchMock);

    await expect(getHealth()).resolves.toEqual(health);
    expect(fetchMock).toHaveBeenCalledWith("/api/health");
  });
});
