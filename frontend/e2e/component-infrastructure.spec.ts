import { expect, test, type Page } from "@playwright/test";
import AxeBuilder from "@axe-core/playwright";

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
  const blocking = results.violations.filter(
    (violation) => violation.impact === "serious" || violation.impact === "critical",
  );
  expect(blocking).toEqual([]);
}

test("Skill dialogs keep fixed regions and business states", async ({ page }) => {
  const consoleErrors = collectConsoleErrors(page);
  await page.setViewportSize({ width: 1440, height: 900 });
  await page.goto("/assets?kind=skills&state=in-use");

  await page.getByRole("button", { name: "Open finesse-ui" }).click();
  await expect(page.getByRole("dialog")).toBeVisible();
  await expect(page.getByRole("dialog", { name: "finesse-ui" })).toBeVisible({ timeout: 2_000 });
  await expectNoBlockingAccessibilityViolations(page);

  const dialog = page.getByRole("dialog", { name: "finesse-ui" });
  const header = dialog.locator('[data-slot="app-dialog-header"]');
  const content = dialog.locator('[data-slot="app-dialog-content"]');
  const footer = dialog.locator('[data-slot="app-dialog-footer"]');
  const before = {
    header: await header.boundingBox(),
    footer: await footer.boundingBox(),
  };
  await content.evaluate((element) => {
    element.scrollTop = element.scrollHeight;
  });
  expect(await header.boundingBox()).toEqual(before.header);
  expect(await footer.boundingBox()).toEqual(before.footer);

  await page.getByRole("button", { name: "Read SKILL.md full screen" }).click();
  await expect(dialog.locator('[data-slot="app-dialog-footer"]')).toBeHidden();
  await page.getByRole("button", { name: "Exit full-screen reading" }).click();

  await page.getByRole("button", { name: "Remove from skill-king" }).click();
  await expect(page.getByRole("alertdialog", { name: "Remove finesse-ui from active use?" })).toBeVisible();
  await page.getByRole("button", { name: "Cancel" }).click();
  await expect(page.getByRole("dialog", { name: "finesse-ui" })).toBeVisible();

  expect(consoleErrors).toEqual([]);
});

test("Import and Marketplace use shared dialog flows", async ({ page }) => {
  const consoleErrors = collectConsoleErrors(page);
  await page.setViewportSize({ width: 390, height: 844 });
  await page.goto("/assets?kind=skills&state=in-use&dialog=import");

  const importDialog = page.getByRole("dialog", { name: "Import folder" });
  await expect(importDialog.locator('[data-slot="app-dialog-content"]')).toBeVisible();
  await expectNoBlockingAccessibilityViolations(page);
  await page.getByRole("button", { name: "Preview import" }).click();
  await expect(page.getByText("2 Skills found")).toBeVisible();
  await page.getByRole("button", { name: "Add to review" }).click();
  await expect(importDialog).toBeHidden();

  await page.goto("/marketplace?kind=skills");
  await page.getByRole("heading", { name: "vue-best-practices" }).click();
  const marketplaceDialog = page.getByRole("dialog", { name: "vue-best-practices" });
  await expect(marketplaceDialog.locator('[data-slot="app-dialog-content"]')).toBeVisible();
  await expectNoBlockingAccessibilityViolations(page);
  await marketplaceDialog.locator('[data-slot="app-dialog-footer"]').getByRole("button", { name: "Install Skill" }).click();
  await expect(page.getByRole("dialog", { name: "Install vue-best-practices?" })).toBeVisible();
  await expect(page.getByRole("checkbox", { name: "Enable in Codex after install" })).toBeChecked();

  expect(consoleErrors).toEqual([]);
});

test("responsive Light and Dark layouts do not overflow", async ({ page }) => {
  const consoleErrors = collectConsoleErrors(page);
  const viewports = [
    { width: 1440, height: 900 },
    { width: 1024, height: 768 },
    { width: 390, height: 844 },
  ];

  for (const viewport of viewports) {
    await page.setViewportSize(viewport);
    await page.goto("/assets?kind=skills&state=in-use");
    for (const theme of ["dark", "light"] as const) {
      await page.evaluate((nextTheme) => {
        document.documentElement.dataset.theme = nextTheme;
      }, theme);
      await page.waitForTimeout(200);
      await expectNoHorizontalOverflow(page);
      await expectNoBlockingAccessibilityViolations(page);
    }
  }

  await page.getByRole("button", { name: "Open navigation" }).click();
  await expect(page.getByRole("button", { name: "Close navigation" })).toBeVisible();
  expect(consoleErrors).toEqual([]);
});
