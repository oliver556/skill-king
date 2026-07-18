<script setup lang="ts">
import { computed, shallowRef, watch } from "vue";
import { Blocks, Folder, GitFork, Github } from "lucide-vue-next";

import type { SkillSource } from "../types";

const props = defineProps<{
  source: SkillSource;
}>();

const avatarFailed = shallowRef(false);
const avatarLoaded = shallowRef(false);

const githubOwner = computed(() => {
  if (!props.source.repositoryUrl) return null;
  try {
    const url = new URL(props.source.repositoryUrl);
    if (url.hostname !== "github.com" && url.hostname !== "www.github.com") return null;
    return url.pathname.split("/").filter(Boolean)[0] ?? null;
  } catch {
    return null;
  }
});

const githubAvatarUrl = computed(() => githubOwner.value
  ? `https://github.com/${encodeURIComponent(githubOwner.value)}.png?size=80`
  : null);

watch(githubAvatarUrl, () => {
  avatarFailed.value = false;
  avatarLoaded.value = false;
});

function handleAvatarError() {
  avatarFailed.value = true;
  avatarLoaded.value = false;
}
</script>

<template>
  <div class="relative grid size-[42px] shrink-0 place-items-center overflow-hidden rounded-[10px] border border-[var(--border)] bg-[color-mix(in_srgb,var(--panel-3)_82%,var(--accent-soft))] text-[var(--accent-2)] max-[680px]:size-[38px]" aria-hidden="true">
    <img v-if="source.kind === 'canonical'" data-source-logo="canonical" class="size-full object-cover" src="/favicon.svg" alt="" />
    <Blocks v-else-if="source.kind === 'plugin'" data-source-logo="plugin" class="size-5" />
    <template v-else-if="githubOwner">
      <Github v-if="!avatarLoaded || avatarFailed" data-source-logo="github-fallback" class="size-5" />
      <img v-if="githubAvatarUrl && !avatarFailed" data-source-logo="github-avatar" class="absolute inset-0 size-full object-cover transition-opacity duration-150" :class="avatarLoaded ? 'opacity-100' : 'opacity-0'" :src="githubAvatarUrl" alt="" loading="lazy" referrerpolicy="no-referrer" @load="avatarLoaded = true" @error="handleAvatarError" />
    </template>
    <GitFork v-else-if="source.repositoryUrl || source.repositoryLabel" data-source-logo="git" class="size-5" />
    <Folder v-else data-source-logo="local" class="size-5" />
  </div>
</template>
