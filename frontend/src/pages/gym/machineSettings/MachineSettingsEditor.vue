<script setup lang="ts">
import type { MachineSetting } from "~/api/workout/types";

const settings = defineModel<MachineSetting[]>("settings", { required: true });
const notes = defineModel<string>("notes", { required: true });
</script>

<template>
    <section aria-label="Machine settings">{{ settings.length }} {{ notes }}</section>
</template>
