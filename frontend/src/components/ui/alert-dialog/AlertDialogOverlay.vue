<script setup lang="ts">
import type { HTMLAttributes } from "vue";
import { AlertDialogOverlay as RekaAlertDialogOverlay, type AlertDialogOverlayProps } from "reka-ui";
import { cn } from "@/lib/utils";
const props = withDefaults(defineProps<AlertDialogOverlayProps & { class?: HTMLAttributes["class"] }>(), { class: undefined });
</script>

<template><RekaAlertDialogOverlay data-slot="alert-dialog-overlay" v-bind="props" :class="cn('fixed inset-0 z-[92] bg-[rgb(4_8_14/66%)] backdrop-blur-[8px]', props.class)" /></template>
