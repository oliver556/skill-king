export function isBackendSourceFile(filename) {
  const normalized = String(filename ?? "").replaceAll("\\", "/");
  if (normalized === "go.mod" || normalized === "go.sum") return true;
  return normalized.endsWith(".go") && /^(api|cmd|internal)\//.test(normalized);
}
