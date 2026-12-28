<script setup lang="ts">
import { announcement } from "./announce";
</script>

<template>
    <!-- An explicit aria-live, not just the role: open dialogs hide everything outside them except [aria-live]. -->
    <p class="sr-only" role="status" aria-live="polite" data-announcer>{{ announcement }}</p>
</template>
