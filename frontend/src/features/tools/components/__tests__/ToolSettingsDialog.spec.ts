import { fireEvent, screen, waitFor } from "@testing-library/vue";
import { shallowRef } from "vue";
import { beforeEach, describe, expect, it, vi } from "vitest";

import { createLocalePlugin, LOCALE_STORAGE_KEY } from "@/i18n";
import { render } from "@/test/render";
import type { ToolSettingsResponse, ToolSettingsUpdateRequest } from "../../types";
import ToolSettingsDialog from "../ToolSettingsDialog.vue";

const mocks = vi.hoisted(() => ({
  isPending: undefined as ReturnType<typeof shallowRef<boolean>> | undefined,
  mutateAsync: vi.fn<(payload: ToolSettingsUpdateRequest) => Promise<ToolSettingsResponse>>(),
}));

vi.mock("../../mutations", () => ({
  useUpdateToolSettingsMutation: () => ({
    isPending: mocks.isPending!,
    mutateAsync: mocks.mutateAsync,
  }),
}));

const baseSettings: ToolSettingsResponse = {
  npmRegistryMode: "official",
  customNpmRegistry: "",
  fallbackToOfficial: true,
  effectiveNpmRegistry: "https://registry.npmjs.org/",
  systemNpmRegistry: "https://mirrors.corp.internal/npm/",
  officialNpmRegistry: "https://registry.npmjs.org/",
};

describe("ToolSettingsDialog", () => {
  beforeEach(() => {
    window.localStorage.removeItem(LOCALE_STORAGE_KEY);
    mocks.isPending = shallowRef(false);
    mocks.mutateAsync.mockReset().mockResolvedValue(baseSettings);
  });

  it("switches between official, system, and custom modes and updates effective preview and fallback toggle", async () => {
    render(ToolSettingsDialog, {
      props: { open: true, settings: baseSettings },
      global: { plugins: [createLocalePlugin()] },
    });

    const dialog = await screen.findByRole("dialog", { name: "CLI update source settings" });
    expect(dialog).toBeInTheDocument();

    const officialRadio = screen.getByRole("radio", { name: "Official npm registry (Recommended)" });
    const systemRadio = screen.getByRole("radio", { name: "Follow system npm config" });
    const customRadio = screen.getByRole("radio", { name: "Custom mirror registry" });
    const fallbackCheckbox = screen.getByRole("checkbox", {
      name: "Automatically retry with official npm registry if install or verification fails",
    });

    expect(officialRadio).toBeChecked();
    expect(fallbackCheckbox).toBeDisabled();
    expect(screen.getByText("https://registry.npmjs.org/")).toBeInTheDocument();
    expect(screen.queryByRole("button", { name: "Use npmmirror" })).not.toBeInTheDocument();

    // Switch to system mode
    await fireEvent.click(systemRadio);
    expect(systemRadio).toBeChecked();
    expect(fallbackCheckbox).toBeEnabled();
    expect(screen.getAllByText("https://mirrors.corp.internal/npm/")).toHaveLength(2);

    // Switch to custom mode
    await fireEvent.click(customRadio);
    expect(customRadio).toBeChecked();
    expect(fallbackCheckbox).toBeEnabled();
    expect(screen.getByRole("button", { name: "Use npmmirror" })).toBeInTheDocument();
    expect(screen.getByRole("button", { name: "Save settings" })).toBeDisabled();
  });

  it("fills npmmirror with one click, toggles fallbackToOfficial, and submits trimmed payload", async () => {
    const onSaved = vi.fn();
    const onUpdateOpen = vi.fn();

    render(ToolSettingsDialog, {
      props: {
        open: true,
        settings: baseSettings,
        onSaved,
        "onUpdate:open": onUpdateOpen,
      },
      global: { plugins: [createLocalePlugin()] },
    });

    await screen.findByRole("dialog", { name: "CLI update source settings" });
    await fireEvent.click(screen.getByRole("radio", { name: "Custom mirror registry" }));
    await fireEvent.click(screen.getByRole("button", { name: "Use npmmirror" }));

    const urlInput = screen.getByPlaceholderText("https://registry.npmmirror.com/");
    expect(urlInput).toHaveValue("https://registry.npmmirror.com/");

    const fallbackCheckbox = screen.getByRole("checkbox", {
      name: "Automatically retry with official npm registry if install or verification fails",
    });
    await fireEvent.click(fallbackCheckbox);
    expect(fallbackCheckbox).not.toBeChecked();

    const saveButton = screen.getByRole("button", { name: "Save settings" });
    expect(saveButton).toBeEnabled();
    await fireEvent.click(saveButton);

    await waitFor(() => {
      expect(mocks.mutateAsync).toHaveBeenCalledWith({
        npmRegistryMode: "custom",
        customNpmRegistry: "https://registry.npmmirror.com/",
        fallbackToOfficial: false,
      });
    });
    expect(onSaved).toHaveBeenCalledOnce();
    expect(onUpdateOpen).toHaveBeenCalledWith(false);
  });

  it("shows inline error message and stays open when saving fails", async () => {
    const onSaved = vi.fn();
    const onUpdateOpen = vi.fn();
    mocks.mutateAsync.mockRejectedValueOnce(new Error("Invalid registry URL"));

    render(ToolSettingsDialog, {
      props: {
        open: true,
        settings: { ...baseSettings, npmRegistryMode: "system" },
        onSaved,
        "onUpdate:open": onUpdateOpen,
      },
      global: { plugins: [createLocalePlugin()] },
    });

    await screen.findByRole("dialog", { name: "CLI update source settings" });
    await fireEvent.click(screen.getByRole("button", { name: "Save settings" }));

    expect(await screen.findByText("Invalid registry URL")).toBeInTheDocument();
    expect(onSaved).not.toHaveBeenCalled();
    expect(onUpdateOpen).not.toHaveBeenCalled();
  });

  it("shows saving state while pending and closes on cancel", async () => {
    const onUpdateOpen = vi.fn();
    mocks.isPending!.value = true;

    render(ToolSettingsDialog, {
      props: {
        open: true,
        settings: baseSettings,
        "onUpdate:open": onUpdateOpen,
      },
      global: { plugins: [createLocalePlugin()] },
    });

    await screen.findByRole("dialog", { name: "CLI update source settings" });
    expect(screen.getByRole("button", { name: "Saving..." })).toBeDisabled();

    await fireEvent.click(screen.getByRole("button", { name: "Cancel" }));
    expect(onUpdateOpen).toHaveBeenCalledWith(false);
  });
});
