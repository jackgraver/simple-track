<script setup lang="ts">
import { computed } from "vue";
import { ChevronLeft, ChevronRight } from "lucide-vue-next";
import { useDayOffset } from "~/composables/useDayOffset";
import { IconButton } from "~/shared/ui";
import { dateKey } from "./dietDay";

const offset = useDayOffset();

// Five days centred on the selected one; offsets count back from today (positive = past).
const days = computed(() => {
    const today = new Date();
    return [2, 1, 0, -1, -2].map((d) => {
        const o = offset.value + d;
        const date = new Date(today.getFullYear(), today.getMonth(), today.getDate() - o);
        return {
            offset: o,
            key: dateKey(date),
            weekday: o === 0 ? "Today" : date.toLocaleDateString(undefined, { weekday: "short" }),
            day: date.getDate(),
            full: date.toLocaleDateString(undefined, { weekday: "long", month: "long", day: "numeric" }),
        };
    });
});
</script>

<template>
    <div class="flex items-center gap-1">
        <IconButton label="Previous day" @click="offset = offset + 1"><ChevronLeft /></IconButton>
        <fieldset class="m-0 grid min-w-0 flex-1 grid-cols-5 gap-1 border-0 p-0">
            <legend class="sr-only">Day</legend>
            <label
                v-for="d in days"
                :key="d.key"
                class="flex min-h-touch cursor-pointer flex-col items-center justify-center rounded-control text-fg-muted transition-colors duration-100 hover:bg-surface-3 has-checked:bg-surface-2 has-checked:text-fg has-focus-visible:ring-2 has-focus-visible:ring-accent"
            >
                <!-- eslint-disable-next-line vue/no-restricted-html-elements -- sr-only native radio behind a styled label (day picker pattern, PRIMITIVES.md) -->
                <input v-model="offset" type="radio" name="diet-day" class="sr-only" :value="d.offset" :aria-label="d.full" />
                <span class="text-xs" :class="d.offset === 0 ? 'font-semibold' : ''" aria-hidden="true">{{ d.weekday }}</span>
                <span class="text-sm font-semibold tabular-nums" aria-hidden="true">{{ d.day }}</span>
            </label>
        </fieldset>
        <IconButton label="Next day" @click="offset = offset - 1"><ChevronRight /></IconButton>
    </div>
</template>
