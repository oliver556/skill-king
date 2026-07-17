<script setup lang="ts">
import { Search } from "lucide-vue-next";
import { Input } from "@/components/ui/input";
import { useToolsCopy } from "../i18n";

const model = defineModel<string>({ required: true });
const copy = useToolsCopy();
</script>

<template><label class="grid min-h-[42px] grid-cols-[auto_minmax(0,1fr)] items-center gap-2.5 rounded-[var(--radius-lg)] border border-[var(--border)] bg-[var(--panel)] px-3 focus-within:shadow-[var(--ring)]"><Search class="size-4 text-[var(--muted)]" aria-hidden="true" /><Input v-model="model" class="min-h-0 rounded-none border-0 bg-transparent p-0 shadow-none" :placeholder="copy.search" :aria-label="copy.search" /></label></template>
