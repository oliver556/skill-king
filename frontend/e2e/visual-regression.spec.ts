import { expect, test, type Page } from "@playwright/test";
import { toolsFixture } from "./fixtures/ai-tools";

async function openPage(page: Page, path: string, theme: "dark" | "light", width: number, height: number) {
  await page.setViewportSize({ width, height });
  await page.goto(path);
  await page.evaluate((nextTheme) => {
    document.documentElement.dataset.theme = nextTheme;
  }, theme);
  await page.waitForTimeout(200);
}

test("core pages retain their desktop visuals", async ({ page }) => {
  await openPage(page, "/assets?kind=skills&state=in-use", "dark", 1440, 900);
  await expect(page).toHaveScreenshot("assets-desktop-dark.png", { animations: "disabled" });

  await openPage(page, "/assets?kind=skills&state=in-use", "light", 1440, 900);
  await expect(page).toHaveScreenshot("assets-desktop-light.png", { animations: "disabled" });

  await openPage(page, "/overview", "dark", 1440, 900);
  await expect(page).toHaveScreenshot("overview-desktop-dark.png", { animations: "disabled" });

  await openPage(page, "/settings", "dark", 1440, 900);
  await expect(page).toHaveScreenshot("settings-desktop-dark.png", { animations: "disabled" });

  await openPage(page, "/marketplace?kind=skills", "dark", 1440, 900);
  await expect(page).toHaveScreenshot("marketplace-desktop-dark.png", { animations: "disabled" });
});

test("mobile and dialog visuals remain stable", async ({ page }) => {
  await openPage(page, "/assets?kind=skills&state=in-use", "dark", 390, 844);
  await expect(page).toHaveScreenshot("assets-mobile-dark.png", { animations: "disabled" });

  await page.getByRole("button", { name: "Open navigation" }).click();
  await expect(page).toHaveScreenshot("mobile-drawer-dark.png", { animations: "disabled" });

  await openPage(page, "/assets?kind=skills&state=in-use", "dark", 1440, 900);
  await page.getByRole("button", { name: "Open finesse-ui" }).click();
  await expect(page).toHaveScreenshot("skill-detail-desktop-dark.png", { animations: "disabled" });

  await openPage(page, "/marketplace?kind=skills", "dark", 1440, 900);
  await page.getByRole("heading", { name: "vue-best-practices" }).click();
  await expect(page).toHaveScreenshot("marketplace-detail-desktop-dark.png", { animations: "disabled" });
});

test("Plugin and AI tool surfaces retain the approved V11 visuals", async ({ page }) => {
  await page.route("**/api/tools", (route) => route.fulfill({ json: toolsFixture }));
  await openPage(page, "/tools", "dark", 1440, 900);
  await expect(page).toHaveScreenshot("tools-desktop-dark.png", { animations: "disabled" });

  await openPage(page, "/plugins", "dark", 1440, 900);
  await expect(page).toHaveScreenshot("plugins-desktop-dark.png", { animations: "disabled" });

  await openPage(page, "/plugins", "light", 1440, 900);
  await expect(page).toHaveScreenshot("plugins-desktop-light.png", { animations: "disabled" });

  await openPage(page, "/plugins", "dark", 1024, 768);
  await expect(page).toHaveScreenshot("plugins-tablet-dark.png", { animations: "disabled" });

  await openPage(page, "/plugins", "light", 1024, 768);
  await expect(page).toHaveScreenshot("plugins-tablet-light.png", { animations: "disabled" });

  await openPage(page, "/plugins", "dark", 390, 844);
  await expect(page).toHaveScreenshot("plugins-mobile-dark.png", { animations: "disabled" });

  await openPage(page, "/plugins", "light", 390, 844);
  await expect(page).toHaveScreenshot("plugins-mobile-light.png", { animations: "disabled" });

  await openPage(page, "/plugins/sites", "dark", 1440, 900);
  await expect(page).toHaveScreenshot("plugin-detail-desktop-dark.png", { animations: "disabled" });

  await openPage(page, "/plugins/sites", "dark", 390, 844);
  await expect(page).toHaveScreenshot("plugin-detail-mobile-dark.png", { animations: "disabled" });

  await openPage(page, "/marketplace?kind=plugins", "dark", 1440, 900);
  await expect(page).toHaveScreenshot("marketplace-plugins-desktop-dark.png", { animations: "disabled" });
});
