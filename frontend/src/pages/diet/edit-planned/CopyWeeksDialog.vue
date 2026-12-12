<script setup lang="ts">
import { computed, ref } from "vue";
import { useMonthPlannedSummaries } from "~/api/diet/queries";
import { useCopyPlannedPairs, useUndoPlannedCopy } from "~/api/diet/mutations";
import type { CopyMode } from "~/api/diet/types";
import { toast } from "~/composables/toast/useToast";
import { dateAtDietDayOffset } from "~/utils/dateUtil";
import { Button, Checkbox, ErrorState, NumberField, Overlay, SegmentedControl, Skeleton, useDelayedFlag } from "~/shared/ui";
import { classify, MAX_COPY_WEEKS, previewSundays, sourceSundays, type CopySource, type DayKind } from "./domain/copyWeeks";

const open = defineModel<boolean>("open", { required: true });
/** The shown week's Sunday (diet day offset). */
const props = defineProps<{ sunday: number }>();

const source = ref<CopySource>("this");
const weeks = ref<number | null>(4);
const weekdays = ref([true, true, true, true, true, true, true]);
const mode = ref<CopyMode>("skip");

const sourceOptions: { label: string; value: CopySource }[] = [
    { label: "This week", value: "this" },
    { label: "Last week", value: "last" },
    { label: "Rotation", value: "rotation" },
];
const modeOptions: { label: string; value: CopyMode }[] = [
    { label: "Keep them", value: "skip" },
    { label: "Replace them", value: "replace" },
];
const DAY_NAMES = ["Sun", "Mon", "Tue", "Wed", "Thu", "Fri", "Sat"];

const short = (d: Date) => d.toLocaleDateString(undefined, { month: "short", day: "numeric" });
const sourceText = computed(() => {
    const [a, b] = sourceSundays(source.value, props.sunday);
    const range = (s: number) => `${short(dateAtDietDayOffset(s))} – ${short(dateAtDietDayOffset(s - 6))}`;
    if (source.value === "rotation") return `${range(a!)} as week A, ${range(b!)} as week B, alternating.`;
    return `${range(a!)}, into the weeks after it.`;
});

const plan = computed(() => ({
    source: source.value,
    weeks: Math.min(MAX_COPY_WEEKS, Math.max(1, Math.round(weeks.value ?? 1))),
    weekdays: weekdays.value,
    mode: mode.value,
}));
const sundays = computed(() => previewSundays(plan.value, props.sunday));
const offsets = computed(() => sundays.value.flatMap((s) => Array.from({ length: 7 }, (_, d) => s - d)));

// Which days already have planned meals, from one summary per month the preview spans.
const now = new Date();
const monthOf = (d: Date) => (d.getFullYear() - now.getFullYear()) * 12 + d.getMonth() - now.getMonth();
const months = computed(() => [...new Set(offsets.value.map((o) => monthOf(dateAtDietDayOffset(o))))]);
const summaries = useMonthPlannedSummaries(months);
const loading = computed(() => summaries.value.some((q) => q.isPending));
const failed = computed(() => summaries.value.find((q) => q.isError));
const showSkeleton = useDelayedFlag(loading);
const planned = computed(() => {
    const byMonth = new Map(months.value.map((m, i) => [m, summaries.value[i]?.data ?? []]));
    const out = new Set<number>();
    for (const o of offsets.value) {
        const d = dateAtDietDayOffset(o);
        if ((byMonth.get(monthOf(d))?.[d.getDate() - 1] ?? 0) > 0) out.add(o);
    }
    return out;
});

const result = computed(() => classify(plan.value, props.sunday, planned.value));
const changed = computed(() => result.value.pairs.length);

const KIND_TEXT: Record<DayKind, string> = {
    source: "copied from",
    fill: "will be filled",
    replace: "will be replaced",
    keep: "keeps its meals",
    nothing: "nothing to copy",
    past: "past, left alone",
    idle: "",
};
const KIND_CLASS: Record<DayKind, string> = {
    source: "border-accent text-fg",
    fill: "border-transparent bg-accent-soft text-fg",
    replace: "border-transparent bg-warn-soft text-fg",
    keep: "border-transparent bg-surface-3 text-fg",
    nothing: "border-transparent text-fg-muted",
    past: "border-transparent text-fg-subtle",
    idle: "border-transparent text-fg-subtle",
};
const rows = computed(() =>
    sundays.value.map((s) => {
        const cells = Array.from({ length: 7 }, (_, d) => {
            const offset = s - d;
            const date = dateAtDietDayOffset(offset);
            const k = result.value.kinds.get(offset) ?? { kind: "idle" as DayKind, tag: null };
            return { offset, date, day: date.getDate(), ...k, text: KIND_TEXT[k.kind], cls: KIND_CLASS[k.kind] };
        });
        const first = cells.find((c) => c.day === 1) ?? (s === sundays.value[0] ? cells[0] : undefined);
        return { sunday: s, month: first ? first.date.toLocaleDateString(undefined, { month: "short" }) : "", cells };
    }),
);

const summary = computed(() => {
    const r = result.value;
    if (loading.value) return "";
    if (!changed.value) return "Nothing to copy: the source days have no planned meals, or every day is kept.";
    const targets = r.pairs.map((p) => p.to);
    const parts = [
        `${r.replace ? "Changes" : "Fills"} ${changed.value} ${changed.value === 1 ? "day" : "days"}, ${short(dateAtDietDayOffset(Math.max(...targets)))} – ${short(dateAtDietDayOffset(Math.min(...targets)))}`,
    ];
    if (r.keep) parts.push(`keeps ${r.keep} already planned`);
    if (r.replace) parts.push(`replaces ${r.replace}`);
    if (r.past) parts.push("past days are left alone");
    return parts.join(" · ");
});

const copy = useCopyPlannedPairs();
const undo = useUndoPlannedCopy();

async function submit() {
    if (!changed.value) return;
    try {
        const res = await copy.mutateAsync({ pairs: result.value.pairs, mode: mode.value });
        open.value = false;
        toast.push({
            message: `Copied to ${res.filled_days} ${res.filled_days === 1 ? "day" : "days"}`,
            tone: "success",
            action: {
                label: "Undo",
                onClick: () =>
                    undo.mutate(res, {
                        onSuccess: () => toast.push("Copy undone"),
                        onError: () => toast.push("Couldn't undo the copy", "error"),
                    }),
            },
        });
    } catch {
        toast.push("Couldn't copy those weeks", "error");
    }
}
</script>

<template>
    <Overlay v-model:open="open" title="Copy weeks forward" description="Repeat a week, or two in rotation, over the weeks ahead." size="lg">
        <div class="flex flex-col gap-6 lg:flex-row">
            <div class="flex flex-col gap-5 lg:w-72 lg:shrink-0">
                <div class="flex flex-col gap-2">
                    <span class="text-xs font-semibold tracking-wide text-fg-muted uppercase">Copy</span>
                    <SegmentedControl v-model="source" :options="sourceOptions" label="Copy from" />
                    <p class="m-0 text-xs text-fg-muted">{{ sourceText }}</p>
                </div>
                <NumberField v-model="weeks" label="Weeks" :min="1" :max="MAX_COPY_WEEKS" :decimals="0" unit="weeks" />
                <fieldset class="m-0 flex flex-col gap-1 border-0 p-0">
                    <legend class="mb-1 text-xs font-semibold tracking-wide text-fg-muted uppercase">On</legend>
                    <div class="grid grid-cols-4 gap-x-2 lg:grid-cols-3">
                        <Checkbox v-for="(name, i) in DAY_NAMES" :key="name" v-model="weekdays[i]" :label="name" dense />
                    </div>
                </fieldset>
                <div class="flex flex-col gap-2">
                    <span class="text-xs font-semibold tracking-wide text-fg-muted uppercase">Days that already have meals</span>
                    <SegmentedControl v-model="mode" :options="modeOptions" label="Days that already have meals" />
                </div>
            </div>

            <div class="flex min-w-0 flex-1 flex-col gap-2">
                <ErrorState
                    v-if="failed"
                    compact
                    title="Couldn't load the planned days"
                    :error="failed.error"
                    @retry="summaries.forEach((q) => q.isError && q.refetch())"
                />
                <template v-else-if="loading">
                    <Skeleton v-if="showSkeleton" shape="block" height="16rem" />
                </template>
                <div v-else class="max-h-[50vh] overflow-y-auto">
                    <table class="w-full border-separate border-spacing-1 text-xs tabular-nums">
                        <caption class="sr-only">What the copy does to each day</caption>
                        <thead>
                            <tr>
                                <th scope="col" class="w-10"><span class="sr-only">Month</span></th>
                                <th v-for="name in DAY_NAMES" :key="name" scope="col" class="font-semibold text-fg-muted">{{ name }}</th>
                            </tr>
                        </thead>
                        <tbody>
                            <tr v-for="r in rows" :key="r.sunday">
                                <th scope="row" class="text-left font-normal text-fg-muted">{{ r.month }}</th>
                                <td
                                    v-for="c in r.cells"
                                    :key="c.offset"
                                    class="h-9 rounded-control border-2 px-1.5 align-top"
                                    :class="c.cls"
                                    :title="c.text || undefined"
                                >
                                    <span class="flex justify-between gap-1">
                                        <span>{{ c.day }}</span>
                                        <span v-if="c.tag" class="text-2xs text-fg-muted">{{ c.tag }}</span>
                                    </span>
                                    <span v-if="c.text" class="sr-only">{{ c.text }}</span>
                                </td>
                            </tr>
                        </tbody>
                    </table>
                </div>
                <ul class="m-0 flex list-none flex-wrap gap-x-4 gap-y-1 p-0 text-xs text-fg-muted">
                    <li class="flex items-center gap-1.5"><span class="size-3 rounded-sm border-2 border-accent"></span>Copied from</li>
                    <li class="flex items-center gap-1.5"><span class="size-3 rounded-sm bg-accent-soft"></span>Filled</li>
                    <li v-if="mode === 'replace'" class="flex items-center gap-1.5"><span class="size-3 rounded-sm bg-warn-soft"></span>Replaced</li>
                    <li v-else class="flex items-center gap-1.5"><span class="size-3 rounded-sm bg-surface-3"></span>Kept</li>
                </ul>
                <p class="m-0 text-sm text-fg" role="status">{{ summary }}</p>
            </div>
        </div>
        <template #footer>
            <Button variant="ghost" @click="open = false">Cancel</Button>
            <Button variant="primary" :disabled="!changed || loading" :loading="copy.isPending.value" @click="submit">
                {{ changed ? `Copy to ${changed} ${changed === 1 ? "day" : "days"}` : "Copy" }}
            </Button>
        </template>
    </Overlay>
</template>
