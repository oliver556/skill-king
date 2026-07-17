<script setup lang="ts">
import { AlertDialogAction as RekaAlertDialogAction, type AlertDialogActionProps } from "reka-ui";
const props = defineProps<AlertDialogActionProps>();
</script>

<template><RekaAlertDialogAction v-bind="props"><slot /></RekaAlertDialogAction></template>
