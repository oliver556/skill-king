<script setup lang="ts">
import type { HTMLAttributes } from "vue";
import { AlertDialogContent as RekaAlertDialogContent, type AlertDialogContentEmits, type AlertDialogContentProps, useForwardPropsEmits } from "reka-ui";
import { cn } from "@/lib/utils";
const props = withDefaults(defineProps<AlertDialogContentProps & { class?: HTMLAttributes["class"] }>(), { class: undefined });
const emits = defineEmits<AlertDialogContentEmits>();
const forwarded = useForwardPropsEmits(props, emits);
</script>

<template><RekaAlertDialogContent data-slot="alert-dialog-content" v-bind="forwarded" :class="cn('fixed top-1/2 left-1/2 z-[93] -translate-x-1/2 -translate-y-1/2 outline-none', props.class)"><slot /></RekaAlertDialogContent></template>
