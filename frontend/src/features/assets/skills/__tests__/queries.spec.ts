import { describe, expect, it } from "vitest";

import { catalogMatchRefetchInterval } from "../queries";

describe("catalogMatchRefetchInterval", () => {
  it("polls only while background catalog matching is pending", () => {
    expect(catalogMatchRefetchInterval({ catalogMatchPending: true })).toBe(1_500);
    expect(catalogMatchRefetchInterval({ catalogMatchPending: false })).toBe(false);
    expect(catalogMatchRefetchInterval(undefined)).toBe(false);
  });
});
