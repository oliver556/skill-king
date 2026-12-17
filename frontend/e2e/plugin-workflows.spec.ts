import AxeBuilder from "@axe-core/playwright";
import { expect, test, type Page } from "@playwright/test";

const capabilities = { discover: true, remove: true, updateMode: "reinstall", enableDisable: true, hotReload: false, scope: "user" };
const installed = {
  id: "codex:community:demo", selector: "demo@community", name: "demo", description: "Review pull requests from Codex.",
  marketplaceName: "community", sourceKind: "marketplace", sourcePath: "/fixture/community/demo", runtimePath: "/fixture/codex/cache/community/demo/1.0.0",
  installedVersion: "1.0.0", availableVersion: "1.1.0", contentHash: "sha256:demo",
  installationState: "installed", enabledState: "enabled", updateState: "update_available", healthState: "healthy",
  components: [{ id: "skill:review", name: "review", kind: "skill", relativePath: "skills/review", contentHash: "sha256:skill" }], capabilities, diagnostics: [],
};
const bundled = { ...installed, id: "codex:openai-bundled:browser", selector: "browser@openai-bundled", name: "browser", marketplaceName: "openai-bundled", sourceKind: "bundled", sourcePath: "/fixture/openai/browser", runtimePath: "/fixture/codex/cache/openai-bundled/browser/1.0.0", contentHash: "sha256:browser", availableVersion: "1.0.0", updateState: "auto_managed" };
function snapshot() { return { plugins: [installed, bundled], summary: { installed: 2, enabled: 2, disabled: 0, needsAttention: 0, components: 2 }, scannedAt: "2026-07-19T00:00:00Z", diagnostics: [] }; }
function plan(action: "enable" | "disable" | "update" | "uninstall", pluginId: string) {
  return { id: `plan-${action}`, skillId: "", pluginId, kind: `plugin_${action}`, status: "draft", snapshotId: "sha256:snapshot", planHash: `sha256:${action}`, sourcePath: "/fixture/source", targetPath: installed.selector, expectedContentHash: "sha256:reviewed", risks: ["A new Codex session may be required"], conflicts: [], actions: [{ id: action, order: 0, kind: action === "enable" || action === "disable" ? "set_plugin_enabled" : `codex_plugin_${action}`, description: `${action} Plugin through Codex`, sourcePath: "", targetPath: installed.selector, expectedContentHash: "" }], canApply: true, createdAt: "2026-07-19T00:00:00Z", expiresAt: "2026-07-19T00:15:00Z" };
}

async function mockPluginAPI(page: Page, failApply: false | "generic" | "host-running" = false) {
  await page.route(/^https?:\/\/[^/]+\/api\//, async (route) => {
    const path = decodeURIComponent(new URL(route.request().url()).pathname);
    if (path === "/api/plugins" || path === "/api/plugins/scan") return route.fulfill({ json: snapshot() });
    if (path === "/api/skills") return route.fulfill({ json: { snapshotId: "skills-empty", scannedAt: "2026-07-19T00:00:00Z", sourceGroups: [], diagnostics: [] } });
    if (path === "/api/plugin-operations") return route.fulfill({ json: { operations: [] } });
    if (path === `/api/plugins/${installed.id}`) return route.fulfill({ json: installed });
    const match = path.match(/^\/api\/plugins\/(.+)\/plans\/(enable|disable|update|uninstall)$/);
    if (match) return route.fulfill({ status: 201, json: plan(match[2] as "enable" | "disable" | "update" | "uninstall", match[1]) });
    if (path.startsWith("/api/plans/") && path.endsWith("/apply")) {
      if (failApply === "generic") return route.fulfill({ status: 500, json: { error: { code: "plugin_apply_failed", message: "Plugin operation failed", detail: "config.toml is read-only" } } });
      if (failApply === "host-running") return route.fulfill({ status: 409, json: { error: { code: "plugin_host_running", message: "Quit Codex Desktop before changing Plugins", detail: "operationId=plugin-1; Codex Desktop is running" } } });
      return route.fulfill({ json: { operationId: "op-2", planId: path.split("/")[3], applied: true, rolledBack: false, completedAt: "2026-07-19T00:00:01Z", pluginSnapshot: snapshot() } });
    }
    return route.fulfill({ status: 404, json: { code: "not_found", message: path } });
  });
}

async function expectNoHorizontalOverflow(page: Page) {
  const sizes = await page.evaluate(() => ({ body: document.body.scrollWidth, document: document.documentElement.scrollWidth, viewport: window.innerWidth }));
  expect(sizes.body).toBeLessThanOrEqual(sizes.viewport);
  expect(sizes.document).toBeLessThanOrEqual(sizes.viewport);
}

test("Plugin lifecycle covers enable state, update, uninstall, and responsive detail", async ({ page }, testInfo) => {
  await mockPluginAPI(page);
  await page.setViewportSize({ width: 1440, height: 900 });
  await page.goto("/plugins");
  await expect(page.getByText("2 installed")).toBeVisible();
  await expect(page.getByRole("link", { name: "demo" })).toBeVisible();

  await page.goto(`/plugins/${encodeURIComponent(installed.id)}`);
  await expect(page.getByRole("heading", { name: "Host lifecycle" })).toBeVisible();
  await expect(page.getByText(installed.sourcePath)).toBeVisible();
  await expect(page.getByText(installed.runtimePath)).toBeVisible();
  await expect(page.getByText(`${installed.selector} · enabled`)).toBeVisible();
  await expect(page.getByText(/Skill King managed package/i)).toHaveCount(0);
  await page.getByRole("button", { name: "Update" }).click();
  await expect(page.getByRole("dialog", { name: "Update demo Plugin" })).toBeVisible();
  await page.getByRole("button", { name: "Cancel" }).click();
  await page.getByRole("button", { name: "Uninstall" }).click();
  await expect(page.getByRole("dialog", { name: "Uninstall demo Plugin?" })).toBeVisible();
  await page.getByRole("button", { name: "Cancel" }).click();
  await expectNoHorizontalOverflow(page);
  const violations = await new AxeBuilder({ page })
    .exclude('a[aria-label="skill-king"]')
    .exclude('a[aria-label="Skill"]')
    .analyze();
  expect(violations.violations.filter((item) => item.impact === "serious" || item.impact === "critical")).toEqual([]);
  await page.screenshot({ path: testInfo.outputPath("plugin-detail-desktop.png"), fullPage: true });

  await page.setViewportSize({ width: 390, height: 844 });
  await page.goto(`/plugins/${encodeURIComponent(installed.id)}`);
  await expect(page.getByRole("heading", { name: "demo" })).toBeVisible();
  await expect(page.getByRole("heading", { name: "Host lifecycle" })).toBeVisible();
  await expectNoHorizontalOverflow(page);
  await page.screenshot({ path: testInfo.outputPath("plugin-detail-mobile.png"), fullPage: true });

  await page.goto("/plugins");
  await expect(page.getByRole("searchbox", { name: "Search Plugins" })).toBeVisible();
  await expectNoHorizontalOverflow(page);
});

test("failed Apply keeps reviewed Plan open with an error", async ({ page }) => {
  await mockPluginAPI(page, "generic");
  await page.goto(`/plugins/${encodeURIComponent(installed.id)}`);
  await page.getByRole("button", { name: "Update" }).click();
  const dialog = page.getByRole("dialog", { name: "Update demo Plugin" });
  await dialog.getByRole("button", { name: "Update Plugin" }).click();
  await expect(dialog).toBeVisible();
  await expect(dialog.getByRole("alert")).toContainText("Plugin operation failed: config.toml is read-only");
});

test("running Codex shows localized restart guidance without backend details", async ({ page }) => {
  await page.addInitScript(() => window.localStorage.setItem("skill-king:locale", "zh-CN"));
  await mockPluginAPI(page, "host-running");
  await page.goto("/plugins");
  await page.locator("#plugin-source-community").getByRole("button", { name: "停用" }).click();
  const dialog = page.getByRole("dialog", { name: "停用 demo Plugin" });

  await expect(dialog.getByText("操作前必须退出 Codex")).toBeVisible();
  await dialog.getByRole("button", { name: "停用 Plugin" }).click();
  await expect(dialog.getByRole("alert")).toHaveText("Codex Desktop 仍在运行。请完全退出后重试。");
  await expect(dialog.getByRole("button", { name: "Codex 运行中，无法停用" })).toBeDisabled();
  await expect(dialog).not.toContainText("operationId");
});
