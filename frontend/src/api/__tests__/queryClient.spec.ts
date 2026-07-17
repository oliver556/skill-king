import { describe, expect, it } from "vitest";

import { createAppQueryClient } from "../queryClient";

describe("app query client", () => {
  it("does not retry failed local API requests", async () => {
    const queryClient = createAppQueryClient();
    let attempts = 0;

    await expect(
      queryClient.fetchQuery({
        queryKey: ["failing-local-request"],
        queryFn: () => {
          attempts += 1;
          return Promise.reject(new Error("failed"));
        },
      }),
    ).rejects.toThrow("failed");

    expect(attempts).toBe(1);
  });
});
