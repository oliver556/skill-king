import AxeBuilder from "@axe-core/playwright";
import { expect, test, type Page } from "@playwright/test";
import { toolDetectedAt, toolsFixture } from "./fixtures/ai-tools";

async function mockTools(page: Page) {
  await page.route("**/api/tools", (route) => route.fulfill({ json: toolsFixture }));
  await page.route("**/api/tool-operations/*", (route) => route.fulfill({
    json: {
      id: "mock-operation",
      planId: "mock-plan",
      toolId: "claude_code",
      action: "update",
      status: "succeeded",
      startedAt: toolDetectedAt,
      events: [],
      compensationAttempted: false,
      compensationSucceeded: false,
    },
  }));
}

test("AI tool update is one click while uninstall requires UI confirmation", async ({ page }) => {
  await mockTools(page);
  const actions: Array<{ url: string; body: string | null; idempotencyKey: string | undefined }> = [];
  await page.route("**/api/tools/*/actions/*", async (route) => {
    const request = route.request();
    actions.push({
      url: request.url(),
      body: request.postData(),
      idempotencyKey: request.headers()["idempotency-key"],
    });
    await route.fulfill({ status: 202, json: { operationId: "mock-operation" } });
  });

  await page.goto("/tools");
  await page.getByRole("button", { name: "Update", exact: true }).click();

  await expect.poll(() => actions.length).toBe(1);
  expect(actions[0].url).toContain("/claude_code/actions/update");
  expect(actions[0].idempotencyKey).toBeTruthy();
  expect(JSON.parse(actions[0].body ?? "{}")).toEqual({ version: "stable", channel: "auto" });
  await expect(page.getByRole("alertdialog")).toHaveCount(0);

  await page.getByRole("button", { name: "Manage" }).first().click();
  await page.getByRole("button", { name: "Uninstall", exact: true }).click();
  await expect(page.getByRole("alertdialog", { name: "Uninstall Codex CLI?" })).toBeVisible();
  await page.getByRole("button", { name: "Cancel", exact: true }).click();
  expect(actions).toHaveLength(1);

  await page.getByRole("button", { name: "Uninstall", exact: true }).click();
  await page.getByRole("button", { name: "Uninstall program", exact: true }).click();
  await expect.poll(() => actions.length).toBe(2);
  expect(actions[1].url).toContain("/codex/actions/uninstall");
});

test("AI tool page is responsive, accessible, searchable, and keeps Cursor detect-only", async ({ page }) => {
  await mockTools(page);
  await page.setViewportSize({ width: 390, height: 844 });
  await page.goto("/tools");

  await expect(page.getByText("3 detected", { exact: true })).toBeVisible();
  await expect(page.getByText("Scope User", { exact: true }).first()).toBeVisible();
  await page.getByRole("textbox", { name: "Search AI tools" }).fill("Cursor");
  await expect(page.getByRole("heading", { name: "Cursor", exact: true })).toBeVisible();
  await expect(page.getByRole("heading", { name: "Codex CLI", exact: true })).toHaveCount(0);

  await page.getByRole("button", { name: "Manage", exact: true }).click();
  const dialog = page.getByRole("dialog", { name: "Cursor" });
  await expect(dialog.getByRole("link", { name: "Official docs" })).toBeVisible();
  await expect(dialog.getByRole("button", { name: "Repair" })).toHaveCount(0);
  await expect(dialog.getByRole("button", { name: "Uninstall" })).toHaveCount(0);

  const sizes = await page.evaluate(() => ({ viewport: innerWidth, document: document.documentElement.scrollWidth }));
  expect(sizes.document).toBeLessThanOrEqual(sizes.viewport);
  const axe = await new AxeBuilder({ page }).analyze();
  expect(axe.violations.filter((violation) => violation.impact === "serious" || violation.impact === "critical")).toEqual([]);
});
