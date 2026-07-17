import assert from "node:assert/strict";
import test from "node:test";

import { isSkillKingFrontendRunning } from "./dev-frontend.mjs";

test("recognizes an existing Skill King Vite frontend", async () => {
  const fetchImpl = async () => new Response(
    '<!doctype html><html><head><script type="module" src="/@vite/client"></script><title>skill-king</title></head><body><div id="app"></div><script type="module" src="/src/main.ts?t=1784274048377"></script></body></html>',
    { status: 200, headers: { "content-type": "text/html" } },
  );

  assert.equal(await isSkillKingFrontendRunning("http://127.0.0.1:15173", fetchImpl), true);
});

test("does not mistake another HTTP service for Skill King", async () => {
  const fetchImpl = async () => new Response("<html><title>Another app</title></html>", {
    status: 200,
    headers: { "content-type": "text/html" },
  });

  assert.equal(await isSkillKingFrontendRunning("http://127.0.0.1:15173", fetchImpl), false);
});

test("treats an unreachable frontend as not running", async () => {
  const fetchImpl = async () => {
    throw new TypeError("fetch failed");
  };

  assert.equal(await isSkillKingFrontendRunning("http://127.0.0.1:15173", fetchImpl), false);
});
