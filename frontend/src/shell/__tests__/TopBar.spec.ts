import { screen } from "@testing-library/vue";
import { defineComponent, nextTick } from "vue";
import { createMemoryHistory, createRouter } from "vue-router";
import { describe, expect, it } from "vitest";

import { createLocalePlugin } from "@/i18n";
import { render } from "@/test/render";

import TopBar from "../TopBar.vue";

describe("TopBar", () => {
  it("shows Skill import only on the Assets workspace", async () => {
    const router = createRouter({
      history: createMemoryHistory(),
      routes: [{ path: "/:pathMatch(.*)*", component: defineComponent({ template: "<div />" }) }],
    });
    await router.push("/plugins");
    await router.isReady();
    render(TopBar, { global: { plugins: [createLocalePlugin(), router] } });

    expect(screen.queryByRole("button", { name: "Import folder" })).not.toBeInTheDocument();

    await router.push("/assets?kind=skills&state=in-use");
    await nextTick();
    expect(screen.getByRole("button", { name: "Import folder" })).toBeInTheDocument();
  });
});
