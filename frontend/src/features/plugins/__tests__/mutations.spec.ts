import { QueryClient, VueQueryPlugin } from "@tanstack/vue-query";
import { createApp } from "vue";
import { afterEach, describe, expect, it, vi } from "vitest";

import { queryKeys } from "@/api/queryKeys";
import { applyPluginPlan } from "../api";
import { useApplyPluginPlanMutation } from "../queries";

vi.mock("../api", () => ({
  applyPluginPlan: vi.fn(),
}));

function mountMutation(queryClient: QueryClient) {
  let result!: ReturnType<typeof useApplyPluginPlanMutation>;
  const app = createApp({
    setup() {
      result = useApplyPluginPlanMutation();
      return () => null;
    },
  });
  app.use(VueQueryPlugin, { queryClient });
  app.mount(document.createElement("div"));
  return { result, unmount: () => app.unmount() };
}

afterEach(() => vi.clearAllMocks());

describe("Plugin mutations", () => {
  it("invalidates Plugin and operation data after a failed Apply", async () => {
    vi.mocked(applyPluginPlan).mockRejectedValue(new Error("apply failed"));
    const queryClient = new QueryClient({ defaultOptions: { mutations: { retry: false } } });
    const invalidateQueries = vi.spyOn(queryClient, "invalidateQueries");
    const { result, unmount } = mountMutation(queryClient);

    await expect(result.mutateAsync("plan-1")).rejects.toThrow("apply failed");

    expect(invalidateQueries).toHaveBeenCalledWith({ queryKey: queryKeys.plugins.all });
    expect(invalidateQueries).toHaveBeenCalledWith({ queryKey: queryKeys.operations.all });
    unmount();
  });
});
