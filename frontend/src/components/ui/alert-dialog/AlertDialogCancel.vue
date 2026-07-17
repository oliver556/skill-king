<script setup lang="ts">
import { AlertDialogCancel as RekaAlertDialogCancel, type AlertDialogCancelProps } from "reka-ui";
const props = defineProps<AlertDialogCancelProps>();
</script>

<template><RekaAlertDialogCancel v-bind="props"><slot /></RekaAlertDialogCancel></template>
