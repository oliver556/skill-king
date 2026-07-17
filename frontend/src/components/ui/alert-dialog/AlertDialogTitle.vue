<script setup lang="ts">
import type { HTMLAttributes } from "vue";
import { AlertDialogTitle as RekaAlertDialogTitle, type AlertDialogTitleProps } from "reka-ui";
import { cn } from "@/lib/utils";
const props = withDefaults(defineProps<AlertDialogTitleProps & { class?: HTMLAttributes["class"] }>(), { class: undefined });
</script>

<template><RekaAlertDialogTitle v-bind="props" :class="cn(props.class)"><slot /></RekaAlertDialogTitle></template>
