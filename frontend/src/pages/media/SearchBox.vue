<script setup lang="ts">
import { onBeforeUnmount, onMounted, useTemplateRef } from "vue";
import { Input } from "~/shared/ui";

const model = defineModel<string>({ required: true });

const root = useTemplateRef<HTMLElement>("root");
function onSlash(e: KeyboardEvent) {
    if (e.key !== "/" || e.metaKey || e.ctrlKey || e.altKey) return;
    const t = e.target as HTMLElement | null;
    if (t?.closest("input, textarea, select, [contenteditable='true']")) return;
    e.preventDefault();
    root.value?.querySelector("input")?.focus();
}
function onEscape(e: KeyboardEvent) {
    if (e.key !== "Escape" || !model.value) return;
    e.preventDefault();
    model.value = "";
}
onMounted(() => document.addEventListener("keydown", onSlash));
onBeforeUnmount(() => document.removeEventListener("keydown", onSlash));
</script>

<template>
    <div ref="root" class="w-full lg:w-96" @keydown="onEscape">
        <Input v-model="model" type="search" placeholder="Search your list" aria-label="Search your list" />
    </div>
</template>
