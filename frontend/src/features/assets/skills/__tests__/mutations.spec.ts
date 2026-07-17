import { QueryClient, VueQueryPlugin } from "@tanstack/vue-query";
import { createApp } from "vue";
import { afterEach, describe, expect, it, vi } from "vitest";

import { queryKeys } from "@/api/queryKeys";

import {
  useApplyPlanMutation,
  useCreateAdoptPlanMutation,
  useCreateBindPlanMutation,
  useCreateCopyPlanMutation,
  useCreateDeletePlanMutation,
  useCreateEditPlanMutation,
  useCreateUnbindPlanMutation,
  useCreateUpdatePlanMutation,
} from "../mutations";
import { applyPlan, createAdoptPlan, createBindPlan, createCopyPlan, createDeletePlan, createEditPlan, createUnbindPlan, createUpdatePlan } from "../plans";

vi.mock("../plans", () => ({
  applyPlan: vi.fn(),
  createAdoptPlan: vi.fn(),
  createBindPlan: vi.fn(),
  createCopyPlan: vi.fn(),
  createDeletePlan: vi.fn(),
  createEditPlan: vi.fn(),
  createUnbindPlan: vi.fn(),
  createUpdatePlan: vi.fn(),
}));

function mountComposable<T>(composable: () => T, queryClient: QueryClient) {
  let result!: T;
  const app = createApp({
    setup() {
      result = composable();
      return () => null;
    },
  });
  app.use(VueQueryPlugin, { queryClient });
  app.mount(document.createElement("div"));
  return { result, unmount: () => app.unmount() };
}

function expectAllDataInvalidated(invalidateQueries: ReturnType<typeof vi.spyOn>) {
  expect(invalidateQueries).toHaveBeenCalledTimes(6);
  expect(invalidateQueries).toHaveBeenCalledWith({ queryKey: queryKeys.skills.lists() });
  expect(invalidateQueries).toHaveBeenCalledWith({ queryKey: queryKeys.skills.details() });
  expect(invalidateQueries).toHaveBeenCalledWith({ queryKey: queryKeys.overview.all });
  expect(invalidateQueries).toHaveBeenCalledWith({ queryKey: queryKeys.plans.all });
  expect(invalidateQueries).toHaveBeenCalledWith({ queryKey: queryKeys.operations.all });
  expect(invalidateQueries).toHaveBeenCalledWith({ queryKey: queryKeys.marketplace.all });
}

afterEach(() => {
  vi.clearAllMocks();
});

describe("Plan mutations", () => {
  it("creates an adopt Plan and invalidates affected data", async () => {
    vi.mocked(createAdoptPlan).mockResolvedValue({} as Awaited<ReturnType<typeof createAdoptPlan>>);
    const queryClient = new QueryClient();
    const invalidateQueries = vi.spyOn(queryClient, "invalidateQueries");
    const { result: mutation, unmount } = mountComposable(useCreateAdoptPlanMutation, queryClient);
    const request = { expectedContentHash: "sha256:reviewed" };

    await mutation.mutateAsync({ skillId: "candidate/sites", request });

    expect(createAdoptPlan).toHaveBeenCalledWith("candidate/sites", request);
    expectAllDataInvalidated(invalidateQueries);
    unmount();
  });

  it("creates a USER bind Plan and invalidates affected data", async () => {
    vi.mocked(createBindPlan).mockResolvedValue({} as Awaited<ReturnType<typeof createBindPlan>>);
    const queryClient = new QueryClient();
    const invalidateQueries = vi.spyOn(queryClient, "invalidateQueries");
    const { result: mutation, unmount } = mountComposable(useCreateBindPlanMutation, queryClient);
    const request = {
      harness: "codex" as const,
      scope: "user" as const,
      expectedContentHash: "sha256:reviewed",
    };

    await mutation.mutateAsync({ skillId: "managed/sites", request });

    expect(createBindPlan).toHaveBeenCalledWith("managed/sites", request);
    expectAllDataInvalidated(invalidateQueries);
    unmount();
  });

  it("creates a legacy REPO unbind Plan and invalidates affected data", async () => {
    vi.mocked(createUnbindPlan).mockResolvedValue({} as Awaited<ReturnType<typeof createUnbindPlan>>);
    const queryClient = new QueryClient();
    const invalidateQueries = vi.spyOn(queryClient, "invalidateQueries");
    const { result: mutation, unmount } = mountComposable(useCreateUnbindPlanMutation, queryClient);
    const request = {
      harness: "codex" as const,
      scope: "repo" as const,
      expectedContentHash: "sha256:reviewed",
    };

    await mutation.mutateAsync({ skillId: "managed/sites", request });

    expect(createUnbindPlan).toHaveBeenCalledWith("managed/sites", request);
    expectAllDataInvalidated(invalidateQueries);
    unmount();
  });

  it("creates a copy Plan and invalidates affected data", async () => {
    vi.mocked(createCopyPlan).mockResolvedValue({} as Awaited<ReturnType<typeof createCopyPlan>>);
    const queryClient = new QueryClient();
    const invalidateQueries = vi.spyOn(queryClient, "invalidateQueries");
    const { result: mutation, unmount } = mountComposable(useCreateCopyPlanMutation, queryClient);
    const request = { expectedContentHash: "sha256:reviewed" };

    await mutation.mutateAsync({ skillId: "managed/sites", request });

    expect(createCopyPlan).toHaveBeenCalledWith("managed/sites", request);
    expectAllDataInvalidated(invalidateQueries);
    unmount();
  });

  it("creates an edit Plan and invalidates affected data", async () => {
    vi.mocked(createEditPlan).mockResolvedValue({} as Awaited<ReturnType<typeof createEditPlan>>);
    const queryClient = new QueryClient();
    const invalidateQueries = vi.spyOn(queryClient, "invalidateQueries");
    const { result: mutation, unmount } = mountComposable(useCreateEditPlanMutation, queryClient);
    const request = { expectedContentHash: "sha256:reviewed", documentRaw: "---\nname: sites\n---\n" };

    await mutation.mutateAsync({ skillId: "managed/sites", request });

    expect(createEditPlan).toHaveBeenCalledWith("managed/sites", request);
    expectAllDataInvalidated(invalidateQueries);
    unmount();
  });

  it("creates a delete Plan and invalidates affected data", async () => {
    vi.mocked(createDeletePlan).mockResolvedValue({} as Awaited<ReturnType<typeof createDeletePlan>>);
    const queryClient = new QueryClient();
    const invalidateQueries = vi.spyOn(queryClient, "invalidateQueries");
    const { result: mutation, unmount } = mountComposable(useCreateDeletePlanMutation, queryClient);
    const request = { expectedContentHash: "sha256:reviewed" };

    await mutation.mutateAsync({ skillId: "managed/sites", request });

    expect(createDeletePlan).toHaveBeenCalledWith("managed/sites", request);
    expectAllDataInvalidated(invalidateQueries);
    unmount();
  });

  it("creates an update Plan and invalidates affected data", async () => {
    vi.mocked(createUpdatePlan).mockResolvedValue({} as Awaited<ReturnType<typeof createUpdatePlan>>);
    const queryClient = new QueryClient();
    const invalidateQueries = vi.spyOn(queryClient, "invalidateQueries");
    const { result: mutation, unmount } = mountComposable(useCreateUpdatePlanMutation, queryClient);
    const request = { expectedContentHash: "sha256:reviewed", strategy: "merge" as const };

    await mutation.mutateAsync({ skillId: "managed/sites", request });

    expect(createUpdatePlan).toHaveBeenCalledWith("managed/sites", request);
    expectAllDataInvalidated(invalidateQueries);
    unmount();
  });

  it("applies a Plan and invalidates affected data", async () => {
    vi.mocked(applyPlan).mockResolvedValue({} as Awaited<ReturnType<typeof applyPlan>>);
    const queryClient = new QueryClient();
    const invalidateQueries = vi.spyOn(queryClient, "invalidateQueries");
    const { result: mutation, unmount } = mountComposable(useApplyPlanMutation, queryClient);

    await mutation.mutateAsync("plan/review");

    expect(applyPlan).toHaveBeenCalledWith("plan/review");
    expectAllDataInvalidated(invalidateQueries);
    unmount();
  });
});
