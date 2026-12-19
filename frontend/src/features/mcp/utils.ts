import { ApiError } from "@/api/client";

import {
  MCP_HARNESS_IDS,
  type MCPHarnessBindingState,
  type MCPHarnessKind,
  type MCPServerItem,
  type MCPVariantSnapshot,
} from "./api";
import type { McpCopy } from "./i18n";

const CJK_RE = /[\u4e00-\u9fff]/;

export function formatMcpError(err: unknown, fallback: string, copy?: McpCopy): string {
  const isChineseCopy = Boolean(copy && CJK_RE.test(copy.cancel));
  if (err instanceof ApiError) {
    const code = err.code.trim();
    if (copy && code && code in copy.errors) {
      return copy.errors[code as keyof McpCopy["errors"]];
    }
    const msg = err.message.trim();
    if (msg) {
      if (isChineseCopy && !CJK_RE.test(msg)) {
        return fallback;
      }
      return msg;
    }
    return fallback;
  }
  if (err instanceof Error && err.message.trim()) {
    const msg = err.message.trim();
    if (isChineseCopy && !CJK_RE.test(msg)) {
      return fallback;
    }
    return msg;
  }
  if (typeof err === "string" && err.trim()) return err;
  return fallback;
}

export function isServerAdopted(server: MCPServerItem): boolean {
  if (typeof server.adopted === "boolean") {
    return server.adopted;
  }
  if (server.managementState === "managed" || server.managementState === "disabled") {
    return true;
  }
  if (server.managementState === "observed" || server.managementState === "external_readonly") {
    return false;
  }
  if (server.originHarness) {
    return true;
  }
  const states = Object.values(server.harnessStates ?? {});
  return states.some((st) => st === "synced" || st === "drifted");
}

export function isUnadoptedDrifted(server: MCPServerItem): boolean {
  return server.managementState === "drifted" && !isServerAdopted(server);
}

export function isApiErrorCode(err: unknown, code: string): boolean {
  return err instanceof ApiError && err.code === code;
}

export function harnessLabel(harness: string, copy: McpCopy): string {
  const dict = copy.harnesses as Record<string, string>;
  return dict[harness] ?? harness;
}

export function formatCommandLine(item: {
  transport: string;
  command?: string;
  args?: string[];
  url?: string;
  healthNote?: string;
}): string {
  if (item.command) {
    const argsText = (item.args ?? []).join(" ").trim();
    return argsText ? `${item.command} ${argsText}` : item.command;
  }
  if (item.url) return item.url;
  return item.healthNote ?? "";
}

export function formatRedactionLabel(server: MCPServerItem, copy: McpCopy): string | null {
  const summary = server.redactionSummary;
  const parts: string[] = [];
  if (summary) {
    if (summary.argCount > 0) parts.push(copy.redaction.args(summary.argCount));
    if (summary.envCount > 0) parts.push(copy.redaction.env(summary.envCount));
    if (summary.headerCount > 0) parts.push(copy.redaction.headers(summary.headerCount));
    if (summary.urlRedacted) parts.push(copy.redaction.url);
    if (parts.length > 0) return copy.redaction.detail(parts);
  }
  const envKeys = Object.keys(server.maskedEnv ?? {}).length;
  const headerKeys = Object.keys(server.maskedHeaders ?? {}).length;
  if (envKeys > 0) parts.push(copy.redaction.env(envKeys));
  if (headerKeys > 0) parts.push(copy.redaction.headers(headerKeys));
  if (parts.length > 0) return copy.redaction.detail(parts);
  return null;
}

export function resolveHarnessState(
  server: MCPServerItem,
  harness: MCPHarnessKind,
): MCPHarnessBindingState {
  if (server.managementState === "external_readonly") {
    return "readonly_external";
  }
  const explicit = server.harnessStates?.[harness];
  if (explicit) return explicit;
  if (server.issues?.some((issue) => issue.harness === harness)) {
    return "broken_path";
  }
  if (server.bindings?.[harness]) {
    return server.managementState === "observed" ? "unmanaged" : "synced";
  }
  return "disabled";
}

export function listOrderedVariants(server: MCPServerItem): MCPVariantSnapshot[] {
  const variants = server.variants ?? {};
  const ordered: MCPVariantSnapshot[] = [];
  for (const harness of MCP_HARNESS_IDS) {
    const snap = variants[harness];
    if (snap) ordered.push(snap);
  }
  for (const [key, snap] of Object.entries(variants)) {
    if (!MCP_HARNESS_IDS.includes(key as MCPHarnessKind) && snap) {
      ordered.push(snap);
    }
  }
  return ordered;
}

export function hasVariantConflict(server: MCPServerItem): boolean {
  const variants = listOrderedVariants(server);
  if (variants.length < 2) return false;
  const fingerprints = new Set(variants.map((variant) => variant.fingerprint).filter(Boolean));
  return fingerprints.size > 1;
}

export function formatSecretRef(name: string): string {
  return `\${secret:${name}}`;
}

export function parseKeyValueLines(raw: string): Record<string, string> {
  const result: Record<string, string> = {};
  for (const line of raw.split(/\r?\n/)) {
    const trimmed = line.trim();
    if (!trimmed) continue;
    const eqIndex = trimmed.indexOf("=");
    if (eqIndex <= 0) continue;
    const key = trimmed.slice(0, eqIndex).trim();
    const value = trimmed.slice(eqIndex + 1).trim();
    if (key) {
      result[key] = value;
    }
  }
  return result;
}
