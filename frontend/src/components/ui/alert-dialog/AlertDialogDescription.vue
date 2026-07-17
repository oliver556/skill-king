<script setup lang="ts">
import type { HTMLAttributes } from "vue";
import { AlertDialogDescription as RekaAlertDialogDescription, type AlertDialogDescriptionProps } from "reka-ui";
import { cn } from "@/lib/utils";
const props = withDefaults(defineProps<AlertDialogDescriptionProps & { class?: HTMLAttributes["class"] }>(), { class: undefined });
</script>

<template><RekaAlertDialogDescription v-bind="props" :class="cn(props.class)"><slot /></RekaAlertDialogDescription></template>
