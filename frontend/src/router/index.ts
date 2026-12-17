// REQ-004, REQ-017: Vue 3 Web 端路由映射（10 大工作区与全屏设置）
import { createRouter, createWebHistory } from "vue-router";

import AssetsPage from "@/features/assets/pages/AssetsPage.vue";
import HooksPage from "@/features/hooks/pages/HooksPage.vue";
import MarketplacePage from "@/features/marketplace/pages/MarketplacePage.vue";
import LogsPage from "@/features/logs/pages/LogsPage.vue";
import OverviewPage from "@/features/overview/pages/OverviewPage.vue";
import PluginDetailPage from "@/features/plugins/pages/PluginDetailPage.vue";
import PluginsPage from "@/features/plugins/pages/PluginsPage.vue";
import RulesPage from "@/features/rules/pages/RulesPage.vue";
import SettingsPage from "@/features/settings/pages/SettingsPage.vue";
import ToolsPage from "@/features/tools/pages/ToolsPage.vue";

export const router = createRouter({
  history: createWebHistory(),
  routes: [
    { path: "/", redirect: "/overview" },
    { path: "/overview", component: OverviewPage },
    { path: "/tools", component: ToolsPage },
    { path: "/logs", component: LogsPage },
    { path: "/assets", component: AssetsPage },
    { path: "/rules", component: RulesPage },
    { path: "/hooks", component: HooksPage },
    { path: "/plugins", component: PluginsPage },
    { path: "/plugins/:id", component: PluginDetailPage },
    { path: "/marketplace", component: MarketplacePage },
    { path: "/settings", component: SettingsPage },
    { path: "/:pathMatch(.*)*", redirect: "/overview" },
  ],
});
