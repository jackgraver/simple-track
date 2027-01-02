<script setup lang="ts">
// Pick a range of days: press the first, then the last. Days before `min` and after `max` are greyed
// out and say why on hover; the line under the grid names the limits for touch.
import { type CalendarDate, parseDate } from "@internationalized/date";
import { ChevronLeft, ChevronRight } from "lucide-vue-next";
import {
    type DateRange,
    type DateValue,
    RangeCalendarCell,
    RangeCalendarCellTrigger,
    RangeCalendarGrid,
    RangeCalendarGridBody,
    RangeCalendarGridHead,
    RangeCalendarGridRow,
    RangeCalendarHeadCell,
    RangeCalendarHeader,
    RangeCalendarHeading,
    RangeCalendarNext,
    RangeCalendarPrev,
    RangeCalendarRoot,
} from "reka-ui";
import { computed, shallowRef, watch } from "vue";
import { formatYmd, type Ymd } from "~/utils/day";
import IconButton from "./IconButton.vue";

type Days = { from: Ymd; to: Ymd };
const props = defineProps<{
    label: string;
    min: Ymd;
    max: Ymd;
    /** Why days before `min` can't be picked, e.g. "Before your first log". */
    minReason: string;
    maxReason: string;
}>();
/** Set once both ends are picked. */
const model = defineModel<Days | null>({ required: true });

const within = (day: Ymd): CalendarDate => parseDate(day < props.min ? props.min : day > props.max ? props.max : day);
const toRange = (days: Days | null): DateRange => ({
    start: days ? within(days.from) : undefined,
    end: days ? within(days.to) : undefined,
});
// Holds a half-picked range, which the model never sees.
const picked = shallowRef<DateRange>(toRange(model.value));
watch(model, (days) => (picked.value = toRange(days)));

const minDate = computed(() => parseDate(props.min));
const maxDate = computed(() => parseDate(props.max));

function onPick(range: DateRange | null) {
    picked.value = range ?? toRange(null);
    if (range?.start && range.end) model.value = { from: range.start.toString() as Ymd, to: range.end.toString() as Ymd };
}

function reason(day: DateValue): string | undefined {
    if (day.compare(minDate.value) < 0) return props.minReason;
    if (day.compare(maxDate.value) > 0) return props.maxReason;
    return undefined;
}

const fmt = (day: Ymd) => formatYmd(day, { month: "short", day: "numeric", year: "numeric" }, "en-US");
</script>

<template>
    <RangeCalendarRoot
        v-slot="{ grid, weekDays }"
        :model-value="picked"
        :default-placeholder="within(model?.to ?? max)"
        :min-value="minDate"
        :max-value="maxDate"
        :calendar-label="label"
        locale="en-US"
        weekday-format="short"
        fixed-weeks
        prevent-deselect
        @update:model-value="onPick"
    >
        <RangeCalendarHeader class="flex items-center justify-between">
            <RangeCalendarPrev as-child aria-label="Previous month">
                <IconButton label="Previous month"><ChevronLeft /></IconButton>
            </RangeCalendarPrev>
            <RangeCalendarHeading class="text-sm font-semibold text-fg" />
            <RangeCalendarNext as-child aria-label="Next month">
                <IconButton label="Next month"><ChevronRight /></IconButton>
            </RangeCalendarNext>
        </RangeCalendarHeader>
        <RangeCalendarGrid v-for="month in grid" :key="month.value.toString()" class="border-collapse select-none">
            <RangeCalendarGridHead>
                <RangeCalendarGridRow>
                    <RangeCalendarHeadCell v-for="d in weekDays" :key="d" class="pb-1 text-xs font-medium text-fg-muted">{{ d }}</RangeCalendarHeadCell>
                </RangeCalendarGridRow>
            </RangeCalendarGridHead>
            <RangeCalendarGridBody>
                <RangeCalendarGridRow v-for="(week, i) in month.rows" :key="i">
                    <RangeCalendarCell v-for="day in week" :key="day.toString()" :date="day" class="p-0">
                        <RangeCalendarCellTrigger
                            :day="day"
                            :month="month.value"
                            :title="reason(day)"
                            class="flex size-touch cursor-pointer items-center justify-center rounded-control text-sm text-fg tabular-nums hover:bg-surface-3 focus-visible:outline-2 focus-visible:-outline-offset-2 focus-visible:outline-accent data-disabled:cursor-not-allowed data-disabled:bg-transparent data-disabled:text-fg-subtle data-disabled:opacity-50 data-highlighted:bg-surface-3 data-outside-view:invisible data-selected:bg-surface-3 data-selection-end:bg-primary data-selection-end:text-on-primary data-selection-start:bg-primary data-selection-start:text-on-primary lg:size-row"
                        />
                    </RangeCalendarCell>
                </RangeCalendarGridRow>
            </RangeCalendarGridBody>
        </RangeCalendarGrid>
        <p class="m-0 pt-2 text-center text-xs text-fg-muted">{{ fmt(min) }} to {{ fmt(max) }}</p>
    </RangeCalendarRoot>
</template>
