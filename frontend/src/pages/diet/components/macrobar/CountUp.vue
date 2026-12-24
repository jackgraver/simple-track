<script setup lang="ts">
import { formatInt } from "~/pages/diet/home/domain/dietDay";
import { useMacroBarAnimation } from "./useMacroBarAnimation";

const props = defineProps<{ value: number }>();
const { displayTotal } = useMacroBarAnimation(() => props.value);
</script>

<template>
    <span class="tabular-nums">{{ formatInt(displayTotal) }}</span>
</template>
