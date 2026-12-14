<script setup lang="ts">
import { computed } from "vue";
import { dateAtDietDayOffset } from "~/utils/dateUtil";
import { ChevronRight } from "lucide-vue-next";
import { Button } from "~/shared/ui";
import { clickDay, toggleGroup, type CalendarPick } from "./domain/calendarPick";
import type { DayKind } from "./domain/copyWeeks";

const props = defineProps<{
    /** Sunday offsets of the weeks shown, earliest first. */
    sundays: number[];
    kinds: Map<number, { kind: DayKind; tag: "A" | "B" | null }>;
    /** Days that have planned meals, logged or not. */
    planned: ReadonlySet<number>;
    selectable: (offset: number) => boolean;
    canShowMore: boolean;
}>();
const pick = defineModel<CalendarPick>("pick", { required: true });
const emit = defineEmits<{ more: [] }>();

const DAY_NAMES = ["Sun", "Mon", "Tue", "Wed", "Thu", "Fri", "Sat"];
const KIND_TEXT: Record<DayKind, string> = {
    source: "copied from",
    fill: "will be filled",
    replace: "will be replaced",
    keep: "keeps its meals",
    nothing: "nothing to copy",
    past: "past",
    idle: "",
};
const KIND_CLASS: Record<DayKind, string> = {
    source: "border-accent text-fg",
    fill: "border-accent-soft bg-accent-soft text-fg",
    replace: "border-warn-soft bg-warn-soft text-fg",
    keep: "border-line-strong bg-surface-3 text-fg",
    nothing: "border-dashed border-line-strong text-fg-muted",
    past: "border-transparent text-fg-subtle",
    idle: "border-transparent text-fg hover:bg-surface-3",
};

const dateLabel = (d: Date) => d.toLocaleDateString(undefined, { weekday: "short", month: "short", day: "numeric" });

const rows = computed(() =>
    props.sundays.map((s, i) => {
        const cells = Array.from({ length: 7 }, (_, d) => {
            const offset = s - d;
            const date = dateAtDietDayOffset(offset);
            const k = props.kinds.get(offset) ?? { kind: (offset > 0 ? "past" : "idle") as DayKind, tag: null };
            const can = props.selectable(offset);
            const picked = pick.value.days.has(offset);
            const parts = [dateLabel(date), KIND_TEXT[k.kind], props.planned.has(offset) ? "has meals" : ""].filter(Boolean);
            return { offset, date, day: date.getDate(), ...k, can, picked, label: parts.join(", "), cls: KIND_CLASS[k.kind] };
        });
        const first = cells.find((c) => c.day === 1) ?? (i === 0 ? cells[0] : undefined);
        return {
            sunday: s,
            month: first ? first.date.toLocaleDateString(undefined, { month: "short" }) : "",
            label: `Week of ${dateAtDietDayOffset(s).toLocaleDateString(undefined, { month: "short", day: "numeric" })}`,
            cells,
        };
    }),
);

function onDay(offset: number, e: MouseEvent) {
    pick.value = clickDay(pick.value, offset, e.shiftKey, props.selectable);
}
function onWeek(sunday: number) {
    pick.value = toggleGroup(pick.value, Array.from({ length: 7 }, (_, d) => sunday - d), props.selectable);
}
function onWeekday(d: number) {
    pick.value = toggleGroup(
        pick.value,
        props.sundays.map((s) => s - d),
        props.selectable,
    );
}
</script>

<template>
    <div class="flex flex-col gap-2">
        <table class="w-full table-fixed border-separate border-spacing-1 text-xs tabular-nums">
            <caption class="sr-only">Pick days to copy to</caption>
            <thead>
                <tr>
                    <th scope="col" class="w-14"><span class="sr-only">Week</span></th>
                    <th v-for="(name, d) in DAY_NAMES" :key="name" scope="col" class="p-0">
                        <Button variant="ghost" size="sm" block class="px-0 text-xs" :aria-label="`Pick every ${name}`" @click="onWeekday(d)">
                            {{ name }}
                        </Button>
                    </th>
                </tr>
            </thead>
            <tbody>
                <tr v-for="r in rows" :key="r.sunday">
                    <th scope="row" class="p-0 text-left">
                        <Button variant="ghost" size="sm" block class="justify-start px-1.5 text-xs" :aria-label="r.label" @click="onWeek(r.sunday)">
                            <template v-if="r.month">{{ r.month }}</template>
                            <ChevronRight v-else class="size-3 text-fg-subtle" aria-hidden="true" />
                        </Button>
                    </th>
                    <td v-for="c in r.cells" :key="c.offset" class="p-0">
                        <!-- eslint-disable-next-line vue/no-restricted-html-elements -- calendar day cell: its state colour fills the cell, which Button's variants would override -->
                        <button
                            type="button"
                            class="relative flex h-10 w-full cursor-pointer flex-col items-start justify-between rounded-control border-2 px-1.5 py-1 transition-colors duration-100 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-accent disabled:cursor-default"
                            :class="[c.cls, c.picked && c.kind === 'idle' ? 'border-accent bg-accent-soft' : '']"
                            :disabled="!c.can"
                            :aria-pressed="c.can ? c.picked : undefined"
                            :aria-label="c.label"
                            @click="(e: MouseEvent) => onDay(c.offset, e)"
                        >
                            <span class="flex w-full justify-between gap-1 leading-none">
                                <span>{{ c.day }}</span>
                                <span v-if="c.tag" class="text-2xs text-fg-muted">{{ c.tag }}</span>
                            </span>
                            <span v-if="planned.has(c.offset)" class="size-1.5 rounded-full bg-macro-calories" aria-hidden="true"></span>
                        </button>
                    </td>
                </tr>
            </tbody>
        </table>
        <Button v-if="canShowMore" size="sm" variant="ghost" class="self-start" @click="emit('more')">Show 4 more weeks</Button>
    </div>
</template>
