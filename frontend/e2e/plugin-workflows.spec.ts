import AxeBuilder from "@axe-core/playwright";
import { expect, test, type Page } from "@playwright/test";

function collectConsoleErrors(page: Page) {
  const errors: string[] = [];
  page.on("console", (message) => {
    if (message.type() === "error") errors.push(message.text());
  });
  page.on("pageerror", (error) => errors.push(error.message));
  return errors;
}

async function expectNoHorizontalOverflow(page: Page) {
  const sizes = await page.evaluate(() => ({
    body: document.body.scrollWidth,
    document: document.documentElement.scrollWidth,
    viewport: window.innerWidth,
  }));
  expect(sizes.body).toBeLessThanOrEqual(sizes.viewport);
  expect(sizes.document).toBeLessThanOrEqual(sizes.viewport);
}

async function expectNoBlockingAccessibilityViolations(page: Page) {
  const results = await new AxeBuilder({ page }).analyze();
  expect(results.violations.filter((violation) => violation.impact === "serious" || violation.impact === "critical")).toEqual([]);
}

test("Plugin list, detail breadcrumb, and lifecycle dialogs form one workflow", async ({ page }) => {
  const consoleErrors = collectConsoleErrors(page);
  await page.setViewportSize({ width: 1440, height: 900 });
  await page.goto("/plugins");

  await expect(page.getByRole("heading", { name: "Plugins", exact: true })).toBeVisible();
  await page.getByRole("link", { name: "sites" }).click();
  await expect(page).toHaveURL(/\/plugins\/sites$/);
  await expect(page.getByRole("heading", { name: "sites", exact: true })).toBeVisible();
  await expect(page.getByRole("navigation", { name: "Breadcrumb" }).getByRole("link", { name: "Plugins" })).toBeVisible();
  await expect(page.getByText("Enabled", { exact: true }).first()).toBeVisible();

  await page.getByRole("button", { name: "Check for updates" }).click();
  const updateDialog = page.getByRole("dialog", { name: "Update sites Plugin" });
  await expect(updateDialog.locator('[data-slot="app-dialog-content"]')).toBeVisible();
  await page.getByRole("button", { name: "Cancel" }).click();

  await page.getByRole("button", { name: "Uninstall" }).click();
  await expect(page.getByRole("alertdialog", { name: "Uninstall sites Plugin?" })).toBeVisible();
  await page.getByRole("button", { name: "Cancel" }).click();

  await page.getByRole("navigation", { name: "Breadcrumb" }).getByRole("link", { name: "Plugins" }).click();
  await expect(page).toHaveURL(/\/plugins$/);
  await expectNoBlockingAccessibilityViolations(page);
  await expectNoHorizontalOverflow(page);
  expect(consoleErrors).toEqual([]);
});

test("Plugin marketplace opens an installation review on mobile", async ({ page }) => {
  const consoleErrors = collectConsoleErrors(page);
  await page.setViewportSize({ width: 390, height: 844 });
  await page.goto("/marketplace?kind=plugins");

  await expect(page.getByRole("heading", { name: "Plugin Marketplace" })).toBeVisible();
  await page.getByRole("button", { name: "Review and install visualize" }).click();
  const dialog = page.getByRole("dialog", { name: "Install visualize Plugin?" });
  await expect(dialog.locator('[data-slot="app-dialog-header"]')).toBeVisible();
  await expect(dialog.locator('[data-slot="app-dialog-content"]')).toBeVisible();
  await expect(dialog.locator('[data-slot="app-dialog-footer"]')).toBeVisible();
  await expect(page.getByText("Package source", { exact: true })).toBeVisible();
  await expect(page.getByText("Managed component ownership", { exact: true })).toBeVisible();
  await expectNoBlockingAccessibilityViolations(page);
  await expectNoHorizontalOverflow(page);
  expect(consoleErrors).toEqual([]);
});

test("AI tools and Plugin-owned Skills stay separate from package ownership", async ({ page }) => {
  const consoleErrors = collectConsoleErrors(page);
  await page.setViewportSize({ width: 1440, height: 900 });

  await page.goto("/tools");
  await expect(page.getByRole("heading", { name: "AI tools", exact: true })).toBeVisible();
  await expect(page.getByRole("heading", { name: "Claude Code CLI" })).toBeVisible();

  await page.goto("/assets?kind=skills&state=in-use");
  await expect(page.getByRole("heading", { name: "Plugin components" })).toBeVisible();
  await expect(page.getByText("From Plugin sites", { exact: true })).toBeVisible();
  await page.getByRole("button", { name: "View Plugin" }).click();
  await expect(page).toHaveURL(/\/plugins\/sites$/);
  await expect(page.getByRole("heading", { name: "sites", exact: true })).toBeVisible();

  await expectNoHorizontalOverflow(page);
  expect(consoleErrors).toEqual([]);
});

test("Plugin pages remain accessible without overflow across supported themes and viewports", async ({ page }) => {
  const consoleErrors = collectConsoleErrors(page);
  const viewports = [
    { width: 1440, height: 900 },
    { width: 1024, height: 768 },
    { width: 390, height: 844 },
  ];

  for (const viewport of viewports) {
    await page.setViewportSize(viewport);
    for (const path of ["/plugins", "/plugins/sites"] as const) {
      await page.goto(path);
      for (const theme of ["dark", "light"] as const) {
        await page.evaluate((nextTheme) => {
          document.documentElement.dataset.theme = nextTheme;
        }, theme);
        await page.waitForTimeout(200);
        await expectNoHorizontalOverflow(page);
        await expectNoBlockingAccessibilityViolations(page);
      }
    }
  }

  expect(consoleErrors).toEqual([]);
});

test("Plugin detail tabs expose complete responsive management views", async ({ page }) => {
  const consoleErrors = collectConsoleErrors(page);
  const tabs = [
    ["Components", "Managed components"],
    ["Target tools", "Target tools and scope"],
    ["Configuration and permissions", "Installation configuration"],
    ["Versions", "Version history"],
    ["Operations", "Operation history"],
  ] as const;

  for (const viewport of [{ width: 1440, height: 900 }, { width: 1024, height: 768 }, { width: 390, height: 844 }]) {
    await page.setViewportSize(viewport);
    await page.goto("/plugins/sites");

    for (const [tab, heading] of tabs) {
      await page.getByRole("tab", { name: tab }).click();
      await expect(page.getByRole("heading", { name: heading })).toBeVisible();
      await expectNoHorizontalOverflow(page);
    }

    await page.getByRole("tab", { name: "Components" }).click();
    const componentColumns = await page.getByTestId("plugin-component-table").evaluate((element) => getComputedStyle(element).gridTemplateColumns.split(" ").length);
    expect(componentColumns).toBe(viewport.width >= 1180 ? 4 : viewport.width >= 680 ? 2 : 1);
    await expectNoBlockingAccessibilityViolations(page);
  }

  expect(consoleErrors).toEqual([]);
});

test("Plugin ownership notice retains the V11 blue information treatment", async ({ page }) => {
  await page.setViewportSize({ width: 1440, height: 900 });
  await page.goto("/plugins/sites");
  await page.evaluate(() => {
    document.documentElement.dataset.theme = "light";
  });
  await page.getByRole("tab", { name: "Components" }).click();

  const notice = page.getByTestId("plugin-ownership-note");
  await expect(notice).toHaveCSS("background-color", "rgba(29, 111, 168, 0.1)");
  await expect(notice.getByText("Package owned", { exact: true })).toHaveCSS("color", "rgb(29, 111, 168)");
});
