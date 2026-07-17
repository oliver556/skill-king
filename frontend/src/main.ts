import { VueQueryPlugin } from "@tanstack/vue-query";
import { createPinia } from "pinia";
import { createApp } from "vue";

import App from "./App.vue";
import { createAppQueryClient } from "./api/queryClient";
import { createLocalePlugin } from "./i18n";
import { router } from "./router";
import "./styles/index.css";

createApp(App)
  .use(createLocalePlugin())
  .use(createPinia())
  .use(VueQueryPlugin, { queryClient: createAppQueryClient() })
  .use(router)
  .mount("#app");
