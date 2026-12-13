<script setup lang="ts">
import { computed } from "vue";
import { TriangleAlert } from "lucide-vue-next";
import { useWaterLogs } from "~/api/tracking/queries";
import { useWaterPrefs } from "~/composables/water/useWaterPrefs";
import { formatDateLong, ymdForDayOffset } from "~/utils/dateUtil";
import { Button, Card, ErrorState, Skeleton, useDelayedFlag } from "~/shared/ui";
import type { MacroKey } from "./dietDay";
import { formatInt } from "./dietDay";
import { type Projection, projection, projectionValue } from "./dietToday";
import ProjectionBar, { type BarColour } from "./ProjectionBar.vue";
import WaterQuickLog from "./WaterQuickLog.vue";

const props = defineProps<{
    dateOffset: number;
    projections: Record<MacroKey, Projection>;
    planName?: string;
    isPending: boolean;
}>();

const showSkeleton = useDelayedFlag(() => props.isPending);

const dateStr = computed(() => ymdForDayOffset(props.dateOffset));
const dayLabelLong = computed(() => formatDateLong(`${dateStr.value}T12:00:00`));
const dayShort = computed(() =>
    new Date(`${dateStr.value}T12:00:00`).toLocaleDateString(undefined, { weekday: "short", month: "short", day: "numeric" }),
);

const kcal = computed(() => props.projections.calories);
const kcalLeft = computed(() => kcal.value.target - kcal.value.eaten);
const overline = computed(() => {
    if (kcal.value.noTarget) return props.dateOffset === 0 ? "Today" : dayShort.value;
    if (kcal.value.over) return "Over target";
    return props.dateOffset === 0 ? "Left today" : `Left on ${dayShort.value}`;
});

type Bar = { key: string; label: string; colour: BarColour; p: Projection; unit: string };
const macroBars = computed<Bar[]>(() =>
    (
        [
            ["protein", "Protein"],
            ["carbs", "Carbs"],
            ["fat", "Fat"],
            ["fiber", "Fiber"],
        ] as const
    ).map(([k, label]) => ({ key: k, label, colour: k, p: props.projections[k], unit: "" })),
);

// Water lives in tracking, with its own goal in local prefs. It can't be planned yet, so its
// planned segment stays empty.
const { goalOz, formatVolumeFromOz } = useWaterPrefs();
const water = useWaterLogs(dateStr);
const waterOz = computed(() => (water.data.value ?? []).reduce((s, row) => s + row.amount_oz, 0));
const waterBar = computed<Bar>(() => ({
    key: "water",
    label: "Water",
    colour: "water",
    p: projection(waterOz.value, 0, goalOz.value),
    unit: formatVolumeFromOz(goalOz.value).unit,
}));
const waterValue = computed(
    () =>
        `${formatVolumeFromOz(waterOz.value).value} / ${formatVolumeFromOz(goalOz.value).value} ${waterBar.value.unit}`,
);

const barValue = (b: Bar) => projectionValue(b.p, b.unit);
</script>

<template>
    <Card>
        <div v-if="isPending" class="flex flex-col gap-4" aria-busy="true">
            <template v-if="showSkeleton">
                <Skeleton width="8rem" />
                <Skeleton shape="block" height="3rem" />
                <Skeleton v-for="n in 4" :key="n" shape="line" />
            </template>
        </div>
        <div v-else class="flex flex-col gap-4 lg:grid lg:grid-cols-[minmax(0,2fr)_minmax(0,3fr)] lg:items-start lg:gap-8">
            <div class="flex flex-col gap-2">
                <div class="flex items-baseline justify-between gap-3">
                    <p class="m-0 text-xs font-semibold tracking-wide text-fg-muted uppercase">{{ overline }}</p>
                    <p v-if="planName" class="m-0 truncate text-xs text-fg-muted">{{ planName }}</p>
                </div>
                <div class="flex items-baseline justify-between gap-3">
                    <p class="m-0 flex items-baseline gap-2" :class="kcal.over ? 'text-warn' : 'text-fg'">
                        <TriangleAlert v-if="kcal.over" class="size-5 self-center" aria-hidden="true" />
                        <span class="text-display font-semibold tracking-tight tabular-nums">
                            {{ formatInt(kcal.noTarget ? kcal.eaten : Math.abs(kcalLeft)) }}
                        </span>
                        <span class="text-sm text-fg-muted">
                            {{ kcal.noTarget ? "kcal eaten" : kcalLeft < 0 ? "kcal over" : "kcal left" }}
                        </span>
                    </p>
                    <p class="m-0 text-sm text-fg-muted tabular-nums">{{ projectionValue(kcal) }}</p>
                </div>
                <ProjectionBar
                    :projection="kcal"
                    colour="calories"
                    size="md"
                    label="Calories"
                    :value-text="`${projectionValue(kcal, 'kcal')}`"
                />
                <p v-if="kcal.noTarget" class="m-0 text-sm text-fg-muted">
                    No targets for this day.
                    <Button variant="ghost" size="sm" :to="{ name: 'diet-targets' }">Set targets</Button>
                </p>
            </div>

            <div class="flex flex-col gap-4">
            <ul class="m-0 grid list-none grid-cols-2 gap-x-4 gap-y-3 p-0 lg:grid-cols-3">
                <li v-for="b in macroBars" :key="b.key" class="flex min-w-0 flex-col gap-1">
                    <div class="flex items-baseline justify-between gap-2 text-sm">
                        <span class="text-fg">{{ b.label }}</span>
                        <span
                            class="truncate text-xs tabular-nums"
                            :class="b.p.over || b.p.projectedOver ? 'text-warn' : 'text-fg-muted'"
                        >
                            {{ barValue(b) }}
                        </span>
                    </div>
                    <ProjectionBar :projection="b.p" :colour="b.colour" :label="b.label" :value-text="barValue(b)" />
                </li>
                <li class="col-span-2 flex min-w-0 flex-col gap-1 lg:col-span-1">
                    <div class="flex items-baseline justify-between gap-2 text-sm">
                        <span class="text-fg">Water</span>
                        <span v-if="water.isError.value" class="text-xs text-danger">Couldn't load</span>
                        <span v-else-if="!water.isPending.value" class="text-xs text-fg-muted tabular-nums">
                            {{ waterValue }}
                        </span>
                    </div>
                    <ProjectionBar :projection="waterBar.p" colour="water" label="Water" :value-text="waterValue" />
                </li>
            </ul>

            <ErrorState
                v-if="water.isError.value"
                compact
                title="Couldn't load water"
                :error="water.error.value"
                @retry="water.refetch()"
            />
            <WaterQuickLog v-else :date-str="dateStr" :day-label="dayLabelLong" />
            </div>
        </div>
    </Card>
</template>
