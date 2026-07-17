import { describe, expect, it } from "vitest";

import assetControlsSource from "@/features/assets/components/SkillWorkspaceControls.vue?raw";
import skillSourceGroupSource from "@/features/assets/components/SkillSourceGroup.vue?raw";
import marketplaceControlsSource from "@/features/marketplace/components/MarketplaceControls.vue?raw";
import marketplaceViewSource from "@/features/marketplace/components/MarketplaceSkillsView.vue?raw";
import marketplacePluginsSource from "@/features/marketplace/components/MarketplacePluginsView.vue?raw";
import pluginDetailSource from "@/features/plugins/components/PluginDetailContent.vue?raw";
import pluginListSource from "@/features/plugins/components/PluginEntityList.vue?raw";
import sidebarSource from "@/shell/Sidebar.vue?raw";
import globalStyles from "@/styles/index.css?raw";

describe("interface icon policy", () => {
  it("uses Lucide instead of interface glyph characters or CSS-drawn chevrons", () => {
    const source = [sidebarSource, assetControlsSource, skillSourceGroupSource, marketplaceControlsSource, marketplaceViewSource, marketplacePluginsSource, pluginDetailSource, pluginListSource].join("\n");

    expect(source).not.toMatch(/[◩▣文✓⚙⌕☷▦›⌄]/u);
    expect(globalStyles).not.toContain(".group-chevron::before");
    expect(globalStyles).not.toContain(".language-chevron::before");
  });
});
