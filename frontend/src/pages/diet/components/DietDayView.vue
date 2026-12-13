<script setup lang="ts">
import { computed } from "vue";
import { ChevronLeft, ChevronRight, Plus, Zap } from "lucide-vue-next";
import { dialogManager } from "~/composables/dialog/useDialog";
import { LOG_TYPE } from "~/pages/diet/logmeal/logmealMode";
import { formatDateLong, withDietDayOffsetQuery, ymdForDayOffset } from "~/utils/dateUtil";
import { Button, ErrorState, IconButton, useIsDesktop } from "~/shared/ui";
import { useDayOffset } from "~/composables/useDayOffset";
import DayChecklist from "../home/DayChecklist.vue";
import DayTotalsCard from "../home/DayTotalsCard.vue";
import DietDaySwitcher from "../home/DietDaySwitcher.vue";
import DietWeekStrip from "../home/DietWeekStrip.vue";
import LogNextBar from "../home/LogNextBar.vue";
import { useDietToday } from "../home/useDietToday";
import QuickLogDialog from "./dialog/QuickLogDialog.vue";

const props = defineProps<{
    dateOffset: number;
}>();

const { query, rows, next, eaten, projections, toggle, logNext } = useDietToday(() => props.dateOffset);
const { data, error, isPending, refetch } = query;

const offset = useDayOffset();
const isDesktop = useIsDesktop();
const dayTitle = computed(() => {
    const long = formatDateLong(`${ymdForDayOffset(props.dateOffset)}T12:00:00`);
    return props.dateOffset === 0 ? `Today · ${long}` : long;
});

const logMealTo = computed(() => ({
    name: "diet-log",
    query: withDietDayOffsetQuery(props.dateOffset, { type: LOG_TYPE }),
}));

function openQuickLog() {
    void dialogManager.custom<boolean>({
        title: "Quick log",
        component: QuickLogDialog,
        componentProps: { dateOffset: props.dateOffset },
    });
}
</script>

<template>
    <div class="flex w-full flex-col gap-6 pb-above-tabbar lg:pb-10">
        <DietDaySwitcher class="lg:hidden" />
        <div class="hidden items-center gap-2 lg:flex">
            <IconButton label="Previous day" @click="offset = offset + 1"><ChevronLeft /></IconButton>
            <h2 class="m-0 min-w-0 truncate text-lg font-semibold text-fg">{{ dayTitle }}</h2>
            <IconButton label="Next day" @click="offset = offset - 1"><ChevronRight /></IconButton>
            <Button v-if="dateOffset !== 0" variant="ghost" size="sm" @click="offset = 0">Today</Button>
            <div class="ml-auto flex gap-2">
                <Button variant="secondary" @click="openQuickLog">
                    <template #icon-left><Zap class="size-4" /></template>
                    Quick log
                </Button>
                <Button variant="primary" :to="logMealTo">
                    <template #icon-left><Plus class="size-4" /></template>
                    Log meal
                </Button>
            </div>
        </div>

        <ErrorState v-if="error" title="Couldn't load this day" :error="error" @retry="refetch()" />
        <template v-else>
            <DayTotalsCard
                :date-offset="dateOffset"
                :projections="projections"
                :plan-name="data?.day.plan?.name"
                :is-pending="isPending"
            />
            <DayChecklist
                :date-offset="dateOffset"
                :day-id="data?.day.ID ?? 0"
                :rows="rows"
                :next-key="next?.key ?? null"
                :eaten-kcal="eaten.calories"
                :target-kcal="data?.day.plan?.calories ?? 0"
                :is-pending="isPending"
                @toggle="toggle"
            />
        </template>
        <DietWeekStrip v-if="isDesktop" :offset="dateOffset" />
        <LogNextBar v-if="!error && !isPending" :next="next" :log-meal-to="logMealTo" @log-next="logNext" @quick-log="openQuickLog" />
    </div>
</template>
