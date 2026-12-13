<script setup lang="ts">
import { computed } from "vue";
import { Plus, Zap } from "lucide-vue-next";
import { dialogManager } from "~/composables/dialog/useDialog";
import { LOG_TYPE } from "~/pages/diet/logmeal/logmealMode";
import { withDietDayOffsetQuery } from "~/utils/dateUtil";
import { Button, ErrorState } from "~/shared/ui";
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
        <DietWeekStrip class="hidden lg:block" :offset="dateOffset" />

        <ErrorState v-if="error" title="Couldn't load this day" :error="error" @retry="refetch()" />
        <div v-else class="grid grid-cols-1 gap-6 lg:grid-cols-[minmax(0,22rem)_minmax(0,1fr)] lg:items-start">
            <div class="flex flex-col gap-4">
                <DayTotalsCard
                    :date-offset="dateOffset"
                    :projections="projections"
                    :plan-name="data?.day.plan?.name"
                    :is-pending="isPending"
                />
                <div class="hidden gap-2 lg:flex">
                    <Button variant="primary" class="flex-1" :to="logMealTo">
                        <template #icon-left><Plus class="size-4" /></template>
                        Log meal
                    </Button>
                    <Button variant="secondary" @click="openQuickLog">
                        <template #icon-left><Zap class="size-4" /></template>
                        Quick log
                    </Button>
                </div>
            </div>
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
        </div>
        <LogNextBar v-if="!error && !isPending" :next="next" :log-meal-to="logMealTo" @log-next="logNext" @quick-log="openQuickLog" />
    </div>
</template>
