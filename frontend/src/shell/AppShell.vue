<template>
  <div class="group grid h-dvh grid-cols-[var(--sidebar-width)_minmax(0,1fr)] max-[1080px]:grid-cols-[76px_minmax(0,1fr)] max-[680px]:block max-[680px]:h-auto max-[680px]:min-h-dvh" :class="{ 'mobile-drawer-open': mobileNavOpen }">
    <div
      class="fixed inset-0 z-[60] hidden bg-[rgba(6,10,16,.56)] opacity-0 invisible pointer-events-none backdrop-blur-[7px] transition-[opacity,visibility] duration-200 max-[680px]:block"
      :class="{ 'max-[680px]:visible max-[680px]:pointer-events-auto max-[680px]:opacity-100': mobileNavOpen }"
      @click="closeMobileNav"
    ></div>
    <Sidebar @close-mobile-nav="closeMobileNav" />
    <main id="main" class="grid min-h-0 min-w-0 grid-rows-[auto_minmax(0,1fr)]">
      <TopBar @open-mobile-nav="openMobileNav" />
      <section class="min-h-0 min-w-0 overflow-auto px-8 pt-7 pb-[88px] max-[680px]:overflow-visible max-[680px]:px-3.5 max-[680px]:pt-[18px] max-[680px]:pb-[92px]">
        <RouterView />
      </section>
    </main>
  </div>
</template>

<script setup lang="ts">
import { shallowRef } from "vue";
import { RouterView } from "vue-router";

import Sidebar from "./Sidebar.vue";
import TopBar from "./TopBar.vue";

const mobileNavOpen = shallowRef(false);

function openMobileNav() {
  mobileNavOpen.value = true;
}

function closeMobileNav() {
  mobileNavOpen.value = false;
}
</script>
