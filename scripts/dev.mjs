import { spawn } from "node:child_process";
import { mkdtempSync, rmSync, watch } from "node:fs";
import { tmpdir } from "node:os";
import { fileURLToPath } from "node:url";
import path from "node:path";

import { isSkillKingFrontendRunning } from "./dev-frontend.mjs";
import { isBackendSourceFile } from "./dev-watch.mjs";

const repoRoot = path.resolve(path.dirname(fileURLToPath(import.meta.url)), "..");
const frontendRoot = path.join(repoRoot, "frontend");
const apiTarget = process.env.VITE_API_TARGET || "http://127.0.0.1:8001";
const healthUrl = new URL("/api/health", apiTarget).toString();
const frontendUrl = process.env.VITE_FRONTEND_URL || "http://127.0.0.1:15173";
const npmCommand = process.platform === "win32" ? "npm.cmd" : "npm";
const backendBuildDir = mkdtempSync(path.join(tmpdir(), "skill-king-dev-"));
const backendBinary = path.join(backendBuildDir, process.platform === "win32" ? "skill-king.exe" : "skill-king");
const requiredAPIRevision = 3;

let backend;
let frontend;
let backendWatcher;
let restartTimer;
let restartingBackend = false;
let restartRequested = false;
let stopping = false;

function start(command, args, cwd, env = process.env) {
  return spawn(command, args, { cwd, env, stdio: "inherit" });
}

async function readHealth() {
  try {
    const response = await fetch(healthUrl, { signal: AbortSignal.timeout(800) });
    if (!response.ok) return null;
    const body = await response.json();
    return body?.ok === true && body?.service === "skill-king" ? body : null;
  } catch {
    return null;
  }
}

async function waitForBackend(timeoutMs = 30_000) {
  const deadline = Date.now() + timeoutMs;
  while (Date.now() < deadline) {
    const health = await readHealth();
    if (health?.apiRevision >= requiredAPIRevision) return;
    if (backend?.exitCode !== null) {
      throw new Error(`Skill King backend exited with code ${backend.exitCode}`);
    }
    await new Promise((resolve) => setTimeout(resolve, 250));
  }
  throw new Error(`Skill King backend did not become ready at ${healthUrl}`);
}

function waitForExit(child) {
  if (!child || child.exitCode !== null) return Promise.resolve();
  return new Promise((resolve) => child.once("exit", resolve));
}

function runToCompletion(command, args, cwd) {
  return new Promise((resolve, reject) => {
    const child = start(command, args, cwd);
    child.once("error", reject);
    child.once("exit", (code, signal) => {
      if (code === 0) resolve();
      else reject(new Error(`${command} ${args.join(" ")} failed with ${signal ?? `code ${code}`}`));
    });
  });
}

async function buildBackend() {
  await runToCompletion("go", ["build", "-o", backendBinary, "./cmd/skill-king"], repoRoot);
}

function startBackend() {
  backend = start(backendBinary, ["serve", "--open-browser=false"], repoRoot);
  const started = backend;
  started.once("exit", (code) => {
    if (!stopping && !restartingBackend && backend === started) shutdown(code ?? 1);
  });
}

async function restartBackend() {
  if (restartingBackend) {
    restartRequested = true;
    return;
  }
  restartingBackend = true;
  try {
    do {
      restartRequested = false;
      const previous = backend;
      stopChild(previous);
      await waitForExit(previous);
      await buildBackend();
      if (stopping) return;
      startBackend();
      await waitForBackend();
      console.log("Skill King backend restarted after Go source changes.");
    } while (restartRequested && !stopping);
  } catch (error) {
    console.error(error instanceof Error ? error.message : error);
  } finally {
    restartingBackend = false;
  }
}

function watchBackend() {
  backendWatcher = watch(repoRoot, { recursive: true }, (_event, filename) => {
    if (!isBackendSourceFile(filename)) return;
    clearTimeout(restartTimer);
    restartTimer = setTimeout(() => void restartBackend(), 180);
  });
}

function stopChild(child) {
  if (child && child.exitCode === null && !child.killed) child.kill("SIGTERM");
}

function shutdown(exitCode = 0) {
  if (stopping) return;
  stopping = true;
  clearTimeout(restartTimer);
  backendWatcher?.close();
  stopChild(frontend);
  stopChild(backend);
  try {
    rmSync(backendBuildDir, { force: true, recursive: true });
  } catch {
    // Best-effort cleanup; the OS temp directory remains safe if a process still holds the binary.
  }
  process.exitCode = exitCode;
}

async function main() {
  const backendHealth = await readHealth();
  if (backendHealth && Number(backendHealth.apiRevision ?? 0) < requiredAPIRevision) {
    throw new Error(`Skill King backend at ${apiTarget} is stale (API revision ${backendHealth.apiRevision ?? 0}); stop it and restart npm run dev.`);
  }
  if (!backendHealth) {
    await buildBackend();
    startBackend();
    await waitForBackend();
    watchBackend();
  }

  if (await isSkillKingFrontendRunning(frontendUrl)) {
    console.log(`Skill King frontend is already running at ${frontendUrl}; reusing it.`);
    shutdown(0);
    return;
  }

  frontend = start(
    npmCommand,
    ["run", "dev:web", "--", ...process.argv.slice(2)],
    frontendRoot,
    { ...process.env, VITE_API_TARGET: apiTarget },
  );
  frontend.once("exit", (code, signal) => shutdown(code ?? (signal ? 1 : 0)));
}

process.on("SIGINT", () => shutdown(130));
process.on("SIGTERM", () => shutdown(143));

main().catch((error) => {
  console.error(error instanceof Error ? error.message : error);
  shutdown(1);
});
