import assert from "node:assert/strict";
import test from "node:test";

import { isBackendSourceFile } from "./dev-watch.mjs";

test("detects backend source changes that require a restart", () => {
  for (const filename of ["go.mod", "go.sum", "api/types.go", "cmd/skill-king/main.go", "internal/httpserver/server.go"]) {
    assert.equal(isBackendSourceFile(filename), true, filename);
  }
});

test("ignores frontend, generated output, and unrelated files", () => {
  for (const filename of ["frontend/src/main.ts", "frontend/node_modules/flatted.go", "README.md", "output/test.go"]) {
    assert.equal(isBackendSourceFile(filename), false, filename);
  }
});
