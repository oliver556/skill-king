<script setup lang="ts">
import { AlertDialogPortal as RekaAlertDialogPortal, type AlertDialogPortalProps } from "reka-ui";
const props = defineProps<AlertDialogPortalProps>();
</script>

<template><RekaAlertDialogPortal v-bind="props"><slot /></RekaAlertDialogPortal></template>
