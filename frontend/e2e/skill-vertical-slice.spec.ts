// TC-009: Skill 发现、采纳、绑定与审计纵向 E2E 闭环
import { lstat, readlink } from "node:fs/promises";
import path from "node:path";

import { expect, test, type Locator } from "@playwright/test";

const homeDir = process.env.SKILL_E2E_HOME;
const dataDir = process.env.SKILL_E2E_DATA_DIR;

function harnessRow(dialog: Locator, name: string) {
  return dialog.getByText(name, { exact: true }).locator("../..");
}

test("adopts, binds, unbinds, and audits one discovered Skill", async ({ page, request }) => {
  test.skip(!homeDir || !dataDir, "requires isolated Skill fixture paths");

  await page.goto("/assets?kind=skills&state=review");
  await page.getByRole("button", { name: "Open caveman" }).click();
  let detail = page.getByRole("dialog", { name: "caveman" });
  await expect(detail).toBeVisible();

  await detail.getByRole("button", { name: "Adopt Skill" }).click();
  await expect(page.getByRole("dialog", { name: "Review adopt Plan" })).toBeVisible();
  await page.getByRole("button", { name: "Apply Plan" }).click();
  await expect(page.getByText("Applied Plan for caveman")).toBeVisible();

  const canonicalPath = path.join(dataDir!, "shared", "skills", "caveman");
  await expect(lstat(path.join(canonicalPath, "SKILL.md"))).resolves.toBeTruthy();

  await page.goto("/assets?kind=skills&state=in-use");
  await page.getByRole("button", { name: "Open caveman" }).click();
  detail = page.getByRole("dialog", { name: "caveman" });
  const codex = harnessRow(detail, "Codex");
  await codex.getByRole("button", { name: "Enable" }).click();
  await expect(page.getByRole("dialog", { name: "Review bind Plan" })).toBeVisible();
  await page.getByRole("button", { name: "Apply Plan" }).click();

  const codexBinding = path.join(homeDir!, ".agents", "skills", "caveman");
  await expect(readlink(codexBinding)).resolves.toBe(canonicalPath);

  await page.getByRole("button", { name: "Open caveman" }).click();
  detail = page.getByRole("dialog", { name: "caveman" });
  await harnessRow(detail, "Codex").getByRole("button", { name: "Disable" }).click();
  await expect(page.getByRole("dialog", { name: "Review unbind Plan" })).toBeVisible();
  await page.getByRole("button", { name: "Apply Plan" }).click();

  await expect(lstat(codexBinding)).rejects.toMatchObject({ code: "ENOENT" });
  await expect(lstat(path.join(canonicalPath, "SKILL.md"))).resolves.toBeTruthy();

  const operationsResponse = await request.get("/api/operations");
  expect(operationsResponse.ok()).toBe(true);
  const operations = await operationsResponse.json() as { operations: Array<{ status: string }> };
  expect(operations.operations).toHaveLength(3);
  expect(operations.operations.every((operation) => operation.status === "succeeded")).toBe(true);
});
