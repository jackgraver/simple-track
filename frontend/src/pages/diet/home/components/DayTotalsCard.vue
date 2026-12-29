<script setup lang="ts">
import { useShareAccess } from "~/composables/sharing/owners";
import { computed } from "vue";
import { ChevronDown, TriangleAlert } from "lucide-vue-next";
import { useWaterLogs } from "~/api/tracking/queries";
import { useWaterPrefs } from "~/composables/water/useWaterPrefs";
import { formatDateLong } from "~/utils/dateUtil";
import { formatYmd } from "~/utils/day";
import { offsetToDate } from "~/utils/today";
import { Button, Card, ErrorState, Skeleton, useDelayedFlag, useIsDesktop } from "~/shared/ui";
import CountUp from "../../components/macrobar/CountUp.vue";
import type { MacroKey } from "../domain/dietDay";
import { type Projection, leftOf, projection, projectionValue } from "../domain/dietToday";
import type { FatPart } from "~/utils/fatBreakdown";
import FatPeek from "../../components/fat/FatPeek.vue";
import ProjectionBar, { type BarColour } from "./ProjectionBar.vue";
import WaterQuickLog from "./WaterQuickLog.vue";

const props = defineProps<{
    dateOffset: number;
    projections: Record<MacroKey, Projection>;
    fats: FatPart[] | null;
    planName?: string;
    isPending: boolean;
}>();

const showSkeleton = useDelayedFlag(() => props.isPending);
const isDesktop = useIsDesktop();

const date = computed(() => offsetToDate(props.dateOffset));
const dayLabelLong = computed(() => formatDateLong(date.value));
const dayShort = computed(() =>
    formatYmd(date.value, { weekday: "short", month: "short", day: "numeric" }),
);

const kcal = computed(() => props.projections.calories);
const kcalLeft = computed(() => leftOf(kcal.value));
const overline = computed(() => {
    if (kcal.value.noTarget) return props.dateOffset === 0 ? "Today" : dayShort.value;
    if (kcal.value.over) return "Over target";
    return props.dateOffset === 0 ? "Left today" : "Left";
});

type Bar = { key: string; label: string; colour: BarColour; p: Projection; unit: string; value: string; warn: boolean };
const bar = (key: string, label: string, colour: BarColour, p: Projection, unit: string): Bar => ({
    key,
    label,
    colour,
    p,
    unit,
    value: projectionValue(p, unit === "g" ? "" : unit),
    warn: p.over || p.projectedOver,
});

const macroBars = computed<Bar[]>(() =>
    (
        [
            ["protein", "Protein"],
            ["carbs", "Carbs"],
            ["fat", "Fat"],
            ["fiber", "Fiber"],
        ] as const
    ).map(([k, label]) => bar(k, label, k, props.projections[k], "g")),
);

// Water lives in tracking, with its own goal. It can't be planned yet, so its planned segment stays empty.
const waterPrefs = useWaterPrefs();
const { displayUnit, formatVolumeFromOz } = waterPrefs;
const water = useWaterLogs(date);
const waterOz = computed(() => (water.data.value ?? []).reduce((s, row) => s + row.amount_oz, 0));
const waterFailed = computed(() => water.isError.value || waterPrefs.isError.value);
const waterError = computed(() => water.error.value ?? waterPrefs.error.value);
const goalPending = waterPrefs.isPending;
const showGoalSkeleton = useDelayedFlag(goalPending);
function refetchWater() {
    if (water.isError.value) void water.refetch();
    if (waterPrefs.isError.value) waterPrefs.refetch();
}
const waterBar = computed<Bar>(() => {
    const drunk = formatVolumeFromOz(waterOz.value).value;
    const goal = formatVolumeFromOz(waterPrefs.goalOz.value ?? 0).value;
    const p = projection(drunk, 0, goal);
    return { ...bar("water", "Water", "water", p, displayUnit.value), value: `${drunk} / ${goal} ${displayUnit.value}`, warn: false };
});
const tiles = computed(() => [...macroBars.value, waterBar.value]);
const { isOwn } = useShareAccess();
</script>

<template>
    <Card :padding="isDesktop ? 'none' : 'md'">
        <div v-if="isPending" class="flex flex-col gap-4 lg:p-4" aria-busy="true">
            <template v-if="showSkeleton">
                <Skeleton width="8rem" />
                <Skeleton shape="block" height="3rem" />
                <Skeleton v-for="n in isDesktop ? 1 : 4" :key="n" shape="line" />
            </template>
        </div>

        <div v-else-if="isDesktop" class="grid grid-cols-5 xl:grid-cols-[minmax(0,1.5fr)_repeat(4,minmax(0,1fr))_minmax(0,1.6fr)]">
            <div class="col-span-5 flex flex-col gap-2 border-b border-line p-4 xl:col-span-1 xl:border-r xl:border-b-0">
                <div class="flex items-baseline justify-between gap-3">
                    <p class="m-0 text-xs font-semibold tracking-wide text-fg-muted uppercase">{{ overline }}</p>
                    <p v-if="planName" class="m-0 truncate text-xs text-fg-muted">{{ planName }}</p>
                </div>
                <p class="m-0 flex items-baseline gap-2" :class="kcal.over ? 'text-warn' : 'text-fg'">
                    <TriangleAlert v-if="kcal.over" class="size-5 self-center" aria-hidden="true" />
                    <CountUp :value="kcalLeft.value" class="text-display leading-none font-semibold tracking-tight" />
                    <span class="text-sm whitespace-nowrap text-fg-muted">kcal {{ kcalLeft.word }}</span>
                </p>
                <ProjectionBar :projection="kcal" colour="calories" size="md" label="Calories" :value-text="projectionValue(kcal, 'kcal')" />
                <span class="truncate text-xs tabular-nums" :class="kcal.projectedOver ? 'text-warn' : 'text-fg-muted'">{{ projectionValue(kcal) }}</span>
                <p v-if="kcal.noTarget" class="m-0 text-sm text-fg-muted">
                    No targets for this day.
                    <Button v-if="isOwn" variant="ghost" size="sm" :to="{ name: 'diet-targets' }">Set targets</Button>
                </p>
            </div>
            <div v-for="b in tiles" :key="b.key" class="flex min-w-0 flex-col gap-1.5 p-4">
                <span class="text-xs text-fg-muted">{{ b.label }}</span>
                <span v-if="b.key === 'water' && waterFailed" class="flex items-center gap-2 text-sm text-danger">
                    Couldn't load
                    <Button variant="ghost" size="sm" aria-label="Retry loading water" @click="refetchWater">Retry</Button>
                </span>
                <div v-else-if="b.key === 'water' && goalPending" class="flex h-7 items-center" aria-busy="true">
                    <Skeleton v-if="showGoalSkeleton" width="5rem" />
                </div>
                <span v-else class="truncate text-lg font-semibold text-fg tabular-nums">
                    <CountUp :value="leftOf(b.p).value" /> {{ b.unit }}
                    <span class="text-xs font-medium text-fg-muted">{{ leftOf(b.p).word }}</span>
                </span>
                <FatPeek v-if="b.key !== 'water' || waterPrefs.goalOz.value !== null" v-slot="{ open }" :split="b.key === 'fat' ? fats : null">
                    <ProjectionBar
                        :projection="b.p"
                        :colour="b.colour"
                        :label="b.label"
                        :value-text="b.value"
                        :split="b.key === 'fat' ? fats : null"
                        :show-split="open"
                    />
                </FatPeek>
                <span v-if="b.key !== 'water' || waterPrefs.goalOz.value !== null" class="truncate text-xs tabular-nums" :class="b.warn ? 'text-warn' : 'text-fg-muted'">{{ b.value }}</span>
                <WaterQuickLog v-if="b.key === 'water'" compact :date="date" :day-label="dayLabelLong" />
            </div>
        </div>

        <div v-else class="flex flex-col gap-4">
            <div class="flex flex-col gap-2">
                <div class="flex items-baseline justify-between gap-3">
                    <p class="m-0 text-xs font-semibold tracking-wide text-fg-muted uppercase">{{ overline }}</p>
                    <p v-if="planName" class="m-0 truncate text-xs text-fg-muted">{{ planName }}</p>
                </div>
                <div class="flex items-baseline justify-between gap-3">
                    <p class="m-0 flex items-baseline gap-2" :class="kcal.over ? 'text-warn' : 'text-fg'">
                        <TriangleAlert v-if="kcal.over" class="size-5 self-center" aria-hidden="true" />
                        <CountUp :value="kcalLeft.value" class="text-display font-semibold tracking-tight" />
                        <span class="text-sm text-fg-muted">kcal {{ kcalLeft.word }}</span>
                    </p>
                    <p class="m-0 text-sm text-fg-muted tabular-nums">{{ projectionValue(kcal) }}</p>
                </div>
                <ProjectionBar :projection="kcal" colour="calories" size="md" label="Calories" :value-text="projectionValue(kcal, 'kcal')" />
                <p v-if="kcal.noTarget" class="m-0 text-sm text-fg-muted">
                    No targets for this day.
                    <Button v-if="isOwn" variant="ghost" size="sm" :to="{ name: 'diet-targets' }">Set targets</Button>
                </p>
            </div>

            <ul class="m-0 grid list-none grid-cols-2 gap-x-4 gap-y-3 p-0">
                <li v-for="b in tiles" :key="b.key" class="flex min-w-0 flex-col gap-1" :class="b.key === 'water' ? 'col-span-2' : ''">
                    <div class="flex items-baseline justify-between gap-2 text-sm">
                        <span class="text-fg">{{ b.label }}</span>
                        <span v-if="b.key === 'water' && waterFailed" class="text-xs text-danger">Couldn't load</span>
                        <Skeleton v-else-if="b.key === 'water' && goalPending" :class="{ invisible: !showGoalSkeleton }" width="5rem" />
                        <span v-else class="flex min-w-0 items-center gap-0.5 text-xs tabular-nums" :class="b.warn ? 'text-warn' : 'text-fg-muted'">
                            <span class="truncate">{{ b.value }}</span>
                            <ChevronDown v-if="b.key === 'fat' && fats" aria-hidden="true" class="size-3.5 shrink-0" />
                        </span>
                    </div>
                    <FatPeek v-if="b.key !== 'water' || waterPrefs.goalOz.value !== null" v-slot="{ open }" :split="b.key === 'fat' ? fats : null">
                        <ProjectionBar
                            :projection="b.p"
                            :colour="b.colour"
                            :label="b.label"
                            :value-text="b.value"
                            :split="b.key === 'fat' ? fats : null"
                            :show-split="open"
                        />
                    </FatPeek>
                </li>
            </ul>

            <ErrorState
                v-if="waterFailed"
                compact
                title="Couldn't load water"
                :error="waterError"
                @retry="refetchWater"
            />
            <WaterQuickLog v-else :date="date" :day-label="dayLabelLong" />
        </div>
    </Card>
</template>
