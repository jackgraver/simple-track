<script setup lang="ts">
import { computed } from "vue";
import { Check, ChevronLeft, ChevronRight, CircleAlert } from "lucide-vue-next";
import { Card, ErrorState, IconButton, ProgressRing, Skeleton, useDelayedFlag, WeekCarousel } from "~/shared/ui";
import { weekLandingOffset, withDietDayOffsetQuery } from "~/utils/dateUtil";
import { isPlanSetUp } from "~/pages/gym/plans/domain/week";
import { useGymWeek, type WeekDay } from "./useGymWeek";

const props = defineProps<{ week: ReturnType<typeof useGymWeek>; offset: number }>();
const emit = defineEmits<{ "update:offset": [offset: number] }>();

const showSkeleton = useDelayedFlag(() => props.week.isPending.value);
const days = computed(() => props.week.days.value);

// The weeks either side, for the carousel to show while swiping and sliding. Built from the same
// cached programs + activity, so no extra requests. Their selection is the current week's job.
const unselect = (ds: WeekDay[]) => ds.map((d) => ({ ...d, isSelected: false }));
const prevWeek = useGymWeek(() => props.offset + 7);
const nextWeek = useGymWeek(() => props.offset - 7);
const prevDays = computed(() => unselect(prevWeek.days.value));
const nextDays = computed(() => unselect(nextWeek.days.value));

const sessions = computed(() => props.week.sessionsThisWeek.value);
const target = computed(() => props.week.weeklyTarget.value);
const extra = computed(() => Math.max(0, sessions.value - target.value));

const progressText = computed(() => {
    if (!props.week.weekDone.value) return `${sessions.value} of ${target.value} sessions`;
    return extra.value ? `Week done · ${extra.value} extra` : "Week done";
});

const status = (d: WeekDay): "done" | "missed" | "planned" | "unset" | "rest" => {
    if (d.trained) return "done";
    if (!d.routines.length) return "rest";
    if (!d.isFuture && !d.isToday) return "missed";
    return d.scheduled.every(isPlanSetUp) ? "planned" : "unset";
};

const dayLabel = (d: WeekDay) => {
    const words = { done: "trained", missed: "missed", planned: "planned", unset: "not set up", rest: "rest day" }[status(d)];
    const plan = d.routines.join(" + ") || (d.trained ? "workout" : "");
    return [d.date.toLocaleDateString(undefined, { weekday: "long", month: "long", day: "numeric" }), plan, words]
        .filter(Boolean)
        .join(", ");
};

const to = (d: WeekDay) => ({ name: "gym", query: withDietDayOffsetQuery(d.offset, {}) });

const rangeLabel = computed(() => {
    const first = days.value[0]?.date;
    const last = days.value[6]?.date;
    if (!first || !last) return "";
    const fmt = (d: Date) => d.toLocaleDateString(undefined, { month: "short", day: "numeric" });
    return `${fmt(first)} – ${fmt(last)}`;
});

// The arrows (and swipes) land on the new week's Sunday, or today for the current week.
const goToWeek = (step: 1 | -1) =>
    emit("update:offset", weekLandingOffset(days.value[0]?.offset ?? props.offset, step));

const tileClass = (d: WeekDay) => [
    d.isSelected ? "" : "hover:bg-surface-3",
    ["rest", "missed"].includes(status(d)) && !d.isSelected ? "text-fg-subtle" : "text-fg",
];
</script>

<template>
    <Card padding="sm">
        <div class="flex flex-col gap-3">
            <div class="flex items-center gap-2">
                <div class="flex min-w-0 flex-1 flex-col">
                    <h2 class="m-0 text-base font-semibold text-fg">
                        {{ week.isCurrentWeek.value ? "This week" : rangeLabel }}
                    </h2>
                    <p class="m-0 text-xs text-fg-muted tabular-nums">
                        <template v-if="week.activeProgram.value && target">
                            {{ progressText }} · {{ week.activeProgram.value.name }}
                        </template>
                        <template v-else>{{ sessions }} sessions · no active program</template>
                    </p>
                </div>
                <ProgressRing
                    v-if="week.activeProgram.value && target"
                    :value="sessions"
                    :max="target"
                    :tone="week.weekDone.value ? 'success' : 'accent'"
                    :label="`${sessions} of ${target} sessions this week`"
                >
                    <Check
                        v-if="week.weekDone.value"
                        aria-hidden="true"
                        class="size-4 text-success"
                        stroke-width="3"
                    />
                </ProgressRing>
                <IconButton label="Previous week" size="sm" @click="goToWeek(-1)">
                    <ChevronLeft />
                </IconButton>
                <IconButton label="Next week" size="sm" @click="goToWeek(1)">
                    <ChevronRight />
                </IconButton>
            </div>

            <ErrorState
                v-if="week.isError.value"
                compact
                :error="week.error.value"
                title="Couldn't load your week"
                @retry="week.refetch()"
            />
            <template v-else-if="week.isPending.value">
                <Skeleton v-if="showSkeleton" shape="block" height="4.75rem" />
            </template>
            <WeekCarousel
                v-else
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
                        :aria-label="dayLabel(d)"
                        :aria-current="d.isToday ? 'date' : undefined"
                        class="flex min-h-touch flex-col items-center gap-0.5 rounded-control border border-transparent px-0.5 py-2 no-underline transition-colors duration-100 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-accent"
                        :class="tileClass(d)"
                    >
                        <span
                            class="text-2xs font-medium uppercase tracking-wide"
                            :class="d.isToday ? 'text-accent' : 'text-fg-muted'"
                        >
                            {{ d.isToday ? "Today" : d.weekday }}
                        </span>
                        <span class="text-base font-semibold tabular-nums">{{ d.dayOfMonth }}</span>
                        <span class="w-full truncate text-center text-2xs">
                            {{ d.routines.join(" + ") || "Rest" }}
                        </span>
                        <span class="flex h-4 items-center" aria-hidden="true">
                            <Check v-if="status(d) === 'done'" class="size-3.5 text-success" stroke-width="3" />
                            <span v-else-if="status(d) === 'planned'" class="size-1.5 rounded-full bg-fg-muted" />
                            <CircleAlert v-else-if="status(d) === 'unset'" class="size-3.5 text-warn" />
                        </span>
                    </router-link>
                </template>
            </WeekCarousel>
        </div>
    </Card>
</template>
