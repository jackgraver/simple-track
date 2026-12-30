<script setup lang="ts">
import { computed } from "vue";
import { ErrorState, useIsDesktop } from "~/shared/ui";
import { useShareAccess } from "~/composables/sharing/owners";
import DayChecklist from "./DayChecklist.vue";
import DayTotalsCard from "./DayTotalsCard.vue";
import DietDaySwitcher from "./DietDaySwitcher.vue";
import DietWeekStrip from "./DietWeekStrip.vue";
import LogNextBar from "./LogNextBar.vue";
import { offsetToDate } from "~/utils/today";
import { useDietLogActions } from "../composables/useDietLogActions";
import { useDietToday } from "../composables/useDietToday";

const props = defineProps<{
    dateOffset: number;
}>();

const { query, rows, next, eaten, fats, projections, toggle, toggleSkip, logNext } = useDietToday(() => props.dateOffset);
const { data, error, isPending, refetch } = query;

const isDesktop = useIsDesktop();
const { logMealTo, openQuickLog } = useDietLogActions(() => props.dateOffset);
const access = useShareAccess();
const showBar = computed(() => !error.value && !isPending.value && access.can("diet"));
</script>

<template>
    <div :class="showBar ? 'max-lg:pb-22' : 'pb-above-tabbar'" class="flex w-full flex-col gap-6 lg:-m-1 lg:min-h-0 lg:flex-1 lg:overflow-y-auto lg:p-1">
        <DietDaySwitcher v-if="!isDesktop" />

        <ErrorState v-if="error" title="Couldn't load this day" :error="error" @retry="refetch()" />
        <template v-else>
            <DayTotalsCard
                :date-offset="dateOffset"
                :projections="projections"
                :fats="fats"
                :plan-name="data?.day.plan?.name"
                :is-pending="isPending"
            />
            <DayChecklist
                :date-offset="dateOffset"
                :date="data?.day.date ?? offsetToDate(dateOffset)"
                :day-id="data?.day.ID ?? 0"
                :rows="rows"
                :next-key="next?.key ?? null"
                :eaten-kcal="eaten.calories"
                :target-kcal="data?.day.plan?.calories ?? 0"
                :is-pending="isPending"
                @toggle="toggle"
                @skip="toggleSkip"
            />
        </template>
        <DietWeekStrip v-if="isDesktop" :offset="dateOffset" />
        <LogNextBar v-if="showBar" :next="next" :log-meal-to="logMealTo" @log-next="logNext" @quick-log="openQuickLog" />
    </div>
</template>
