<script setup lang="ts">
import { FileClock } from "lucide-vue-next";

import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs";

import ApplicationLogsPanel from "../components/ApplicationLogsPanel.vue";
import OperationLogsPanel from "../components/OperationLogsPanel.vue";
import { useLogsCopy } from "../i18n";

const copy = useLogsCopy();
</script>

<template>
  <div class="mx-auto grid gap-[18px]">
    <header class="flex items-center gap-3 border-b border-[var(--border)] pb-4">
      <span class="grid size-10 place-items-center rounded-[var(--radius-sm)] border border-[var(--accent-line)] bg-[var(--accent-soft)] text-[var(--accent)]"><FileClock class="size-5" aria-hidden="true" /></span>
      <h1 class="text-xl font-[780]">{{ copy.title }}</h1>
    </header>
    <Tabs default-value="application" class="min-w-0">
      <TabsList class="border-b border-[var(--border)] pb-2">
        <TabsTrigger value="application">{{ copy.application }}</TabsTrigger>
        <TabsTrigger value="operations">{{ copy.operations }}</TabsTrigger>
      </TabsList>
      <TabsContent value="application"><ApplicationLogsPanel /></TabsContent>
      <TabsContent value="operations"><OperationLogsPanel /></TabsContent>
    </Tabs>
  </div>
</template>
