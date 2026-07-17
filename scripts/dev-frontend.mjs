export async function isSkillKingFrontendRunning(url, fetchImpl = fetch) {
  try {
    const response = await fetchImpl(url, { signal: AbortSignal.timeout(800) });
    if (!response.ok || !response.headers.get("content-type")?.includes("text/html")) return false;
    const body = await response.text();
    return body.includes("<title>skill-king</title>")
      && body.includes('id="app"')
      && body.includes('src="/src/main.ts');
  } catch {
    return false;
  }
}
