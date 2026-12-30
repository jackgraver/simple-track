<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, ref, watch } from "vue";
import { offsetToDate } from "~/utils/today";
import { useWorkoutSchedule } from "~/api/workout/queries";
import type { PlanSchedule, WorkoutPlan } from "~/api/workout/types";
import { Field, Input, NumberField, Reveal, Select } from "~/shared/ui";
import { formatYmd, toYmd } from "~/utils/day";
import { type CadenceChoice, CADENCE_OPTIONS, MAX_EVERY, ORDINALS, cadenceChoice, nextDue, scheduleForChoice, scheduleOf } from "../domain/cadence";

const props = defineProps<{ plan: WorkoutPlan; active: boolean }>();
const emit = defineEmits<{ save: [schedule: PlanSchedule] }>();

const draft = ref<PlanSchedule>(scheduleOf(props.plan));
watch(
    () => [props.plan.ID, props.plan.schedule_kind, props.plan.schedule_every, props.plan.schedule_anchor] as const,
    () => {
        draft.value = scheduleOf(props.plan);
    },
);

const choice = computed(() => cadenceChoice(draft.value));
const today = computed(() => offsetToDate(0));

const commit = (next: PlanSchedule) => {
    draft.value = next;
    const cur = scheduleOf(props.plan);
    if (next.kind !== cur.kind || next.every !== cur.every || next.anchor !== cur.anchor) emit("save", next);
};

const choiceModel = computed({
    get: () => choice.value,
    set: (c: CadenceChoice | "") => {
        if (c) commit(scheduleForChoice(c, draft.value, today.value));
    },
});
const ordinalOptions = ORDINALS.map((label, i) => ({ label, value: i + 1 }));
const ordinalModel = computed({
    get: () => draft.value.every,
    set: (n: number | "") => {
        if (n) commit({ ...draft.value, every: n });
    },
});

const every = ref<number | null>(draft.value.every);
const anchor = ref<string>(draft.value.anchor ?? "");
watch(draft, (d) => {
    every.value = d.every;
    anchor.value = d.anchor ?? "";
});
const minEvery = computed(() => (choice.value === "weeks" ? 2 : 1));
const maxEvery = computed(() => (choice.value === "weeks" ? 52 : MAX_EVERY));

const box = ref<HTMLElement | null>(null);
let pending: ReturnType<typeof setTimeout> | undefined;
const saveNumbers = () => {
    clearTimeout(pending);
    if (choice.value === "weekly" || choice.value === "monthly") return;
    const n = Math.min(maxEvery.value, Math.max(minEvery.value, Math.round(every.value ?? minEvery.value)));
    commit({ ...draft.value, every: n, anchor: toYmd(anchor.value) ?? today.value });
};
// The steppers don't take focus, so a focusout alone would miss their changes: save after a pause too.
watch([every, anchor], () => {
    clearTimeout(pending);
    pending = setTimeout(saveNumbers, 800);
});
onBeforeUnmount(saveNumbers);
// The number input commits its typed value on Enter without submitting the form, so save after it.
const onEnter = () => void nextTick(saveNumbers);
const onFocusOut = (e: FocusEvent) => {
    if (box.value?.contains(e.relatedTarget as Node | null)) return;
    saveNumbers();
};

// Loaded even for weekly routines, so the line is there as soon as the routine isn't weekly.
const range = computed(() => (props.active ? { from: today.value, to: offsetToDate(-61) } : null));
const schedule = useWorkoutSchedule(range);
const NEXT = { weekday: "short", day: "numeric", month: "short" } as const;
const nextText = computed(() => {
    if (choice.value === "weekly" || !range.value || !schedule.data.value) return "";
    const key = nextDue(schedule.data.value.days, props.plan.ID, today.value);
    if (!key) return "Not due in the next two months";
    if (key === today.value) return "Next: today";
    return `Next: ${formatYmd(key, NEXT)}`;
});
</script>

<template>
    <div class="flex flex-col gap-3">
        <Field label="Repeats">
            <Select v-model="choiceModel" :options="CADENCE_OPTIONS" />
        </Field>
        <Reveal swap>
            <Field v-if="choice === 'monthly'" key="monthly" label="Which one in the month" hint="Counts the routine's days below, from the 1st.">
                <Select v-model="ordinalModel" :options="ordinalOptions" />
            </Field>
            <form
                v-else-if="choice !== 'weekly'"
                key="every"
                ref="box"
                class="flex flex-col gap-3 lg:flex-row"
                @submit.prevent
                @keydown.enter="onEnter"
                @focusout="onFocusOut"
            >
                <Field :label="choice === 'weeks' ? 'Every how many weeks' : 'Every how many days'" class="lg:w-60">
                    <NumberField v-model="every" :min="minEvery" :max="maxEvery" :decimals="0" :unit="choice === 'weeks' ? 'weeks' : 'days'" />
                </Field>
                <Field :label="choice === 'weeks' ? 'Starting the week of' : 'Starting on'" class="min-w-0 flex-1">
                    <Input v-model="anchor" type="date" required />
                </Field>
            </form>
        </Reveal>
        <p v-if="nextText" class="m-0 text-xs text-fg-subtle" aria-live="polite">{{ nextText }}</p>
    </div>
</template>
