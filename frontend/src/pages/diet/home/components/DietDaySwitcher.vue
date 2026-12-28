<script setup lang="ts">
import { computed } from "vue";
import { ChevronLeft, ChevronRight } from "lucide-vue-next";
import { useDayOffset } from "~/composables/useDayOffset";
import { weekLandingOffset, withDietDayOffsetQuery } from "~/utils/dateUtil";
import { IconButton, WeekCarousel } from "~/shared/ui";
import { dietWeek, type DietWeekDay } from "../domain/dietDay";
import { formatYmd, parseYmd } from "~/utils/day";

const offset = useDayOffset();

const days = computed(() => dietWeek(offset.value));
const unselect = (ds: DietWeekDay[]) => ds.map((d) => ({ ...d, isSelected: false }));
const prevDays = computed(() => unselect(dietWeek(offset.value + 7)));
const nextDays = computed(() => unselect(dietWeek(offset.value - 7)));

// The arrows (and swipes) land on the new week's Sunday, or today for the current week.
const goToWeek = (step: 1 | -1) => {
    offset.value = weekLandingOffset(days.value[0]!.offset, step);
};

const to = (d: DietWeekDay) => ({ name: "diet", query: withDietDayOffsetQuery(d.offset, {}) });
const fullDate = (d: DietWeekDay) => formatYmd(d.key, { weekday: "long", month: "long", day: "numeric" });
</script>

<template>
    <div class="flex items-center gap-1">
        <IconButton label="Previous week" @click="goToWeek(-1)"><ChevronLeft /></IconButton>
        <WeekCarousel
            class="min-w-0 flex-1"
            :days="days"
            :prev-days="prevDays"
            :next-days="nextDays"
            label="Days this week"
            @prev="goToWeek(-1)"
            @next="goToWeek(1)"
        >
            <template #day="{ day: d }">
                <router-link
                    :to="to(d)"
                    :aria-label="fullDate(d)"
                    :aria-current="d.isSelected ? 'date' : undefined"
                    class="flex min-h-touch flex-col items-center justify-center rounded-control border border-transparent py-1 no-underline transition-colors duration-100 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-accent"
                    :class="d.isFuture && !d.isSelected ? 'text-fg-subtle' : 'text-fg'"
                >
                    <span class="text-2xs font-medium tracking-wide uppercase" :class="d.isToday ? 'text-accent' : 'text-fg-muted'">
                        {{ formatYmd(d.key, { weekday: "short" }) }}
                    </span>
                    <span class="text-base font-semibold tabular-nums">{{ parseYmd(d.key).getDate() }}</span>
                </router-link>
            </template>
        </WeekCarousel>
        <IconButton label="Next week" @click="goToWeek(1)"><ChevronRight /></IconButton>
    </div>
</template>
