import { describe, expect, it } from "vitest";

import themes from "../themes.css?raw";

describe("Skill source-group theme", () => {
  it("defines the approved hierarchy in dark and light themes", () => {
    expect(themes).toContain("--skill-group: #0f1721;");
    expect(themes).toContain("--skill-group-head: #172535;");
    expect(themes).toContain("--skill-group-items: #0a111a;");
    expect(themes).toContain("--skill-row: #111a24;");
    expect(themes).toContain("--skill-group: #e7edf4;");
    expect(themes).toContain("--skill-group-head: #dce7f1;");
    expect(themes).toContain("--skill-group-items: #edf3f8;");
    expect(themes).toContain("--skill-row: #fbfcfe;");
  });
});
