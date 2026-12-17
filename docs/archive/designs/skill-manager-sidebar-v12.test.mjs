import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import test from "node:test";

const html = readFileSync(
  new URL("./skill-manager-sidebar-v12.html", import.meta.url),
  "utf8",
);

test("V12 source groups use approved hierarchy tokens", () => {
  const required = [
    "--skill-group: #0f1721;",
    "--skill-group-head: #172535;",
    "--skill-group-items: #0a111a;",
    "--skill-row: #111a24;",
    "--skill-group: #e7edf4;",
    "--skill-group-head: #dce7f1;",
    "--skill-group-items: #edf3f8;",
    "--skill-row: #fbfcfe;",
    "background: var(--skill-group-head);",
    "background: var(--skill-group-items);",
    "background: var(--skill-row);",
  ];

  for (const value of required) {
    assert.match(
      html,
      new RegExp(value.replace(/[.*+?^${}()|[\]\\]/g, "\\$&")),
    );
  }
});
