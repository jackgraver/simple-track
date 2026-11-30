<script setup lang="ts">
import { toast } from "~/composables/toast/useToast";
import { Toaster } from "~/shared/ui";

function runAction(id: number) {
    toast.toasts.value.find((t) => t.id === id)?.action?.onClick();
    toast.dismiss(id);
}
</script>

<template>
    <Toaster :toasts="toast.toasts.value" @dismiss="toast.dismiss" @action="runAction" />
</template>
