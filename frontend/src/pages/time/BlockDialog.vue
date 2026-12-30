<script setup lang="ts">
import { computed, ref, useId, watch } from "vue";
import { useDeleteTimeBlock, useSaveTimeBlock } from "~/api/time/mutations";
import type { TimeBlock, TimeCategory } from "~/api/time/types";
import { announce } from "~/shared/ui/announce";
import { toast } from "~/composables/toast/useToast";
import { addDays, formatYmd, type Ymd } from "~/utils/day";
import { Button, Field, Input, Overlay, Select } from "~/shared/ui";
import { draftOf, overlapOf, payloadOf, type BlockDraft } from "./domain/draft";
import { DAY_TO, formatClock, formatDuration, formatRange, STEP } from "./domain/timeDay";
import { toneOf } from "./domain/tones";

const props = defineProps<{ day: Ymd; /** The days it can go on; just `day` without it. */ days?: Ymd[]; initial: BlockDraft; blocks: TimeBlock[]; categories: TimeCategory[] }>();
const open = defineModel<boolean>("open", { required: true });
const emit = defineEmits<{ editCategories: [] }>();

const DAY_MINUTES = 24 * 60;
/** Last night's sleep starts on the evening before. */
const EARLIEST = -12 * 60;

const save = useSaveTimeBlock();
const remove = useDeleteTimeBlock();
const draft = ref<BlockDraft>({ ...props.initial });
const day = ref(props.day);
const submitted = ref(false);
const radioName = useId();

watch(open, (v) => {
    if (!v) return;
    draft.value = { ...props.initial };
    day.value = props.day;
    submitted.value = false;
});

const title = computed(() => `${draft.value.id ? "Edit" : "Add"} ${draft.value.kind === "planned" ? "planned time" : "logged time"}`);
const choices = computed(() => props.categories.filter((c) => !c.archived || c.id === props.initial.categoryId));
const needsCategory = computed(() => submitted.value && draft.value.categoryId === null);
const overlap = computed(() => overlapOf(draft.value, props.blocks, day.value));
const overlapText = computed(() => {
    if (!overlap.value) return undefined;
    const other = draftOf(overlap.value, day.value);
    const name = props.categories.find((c) => c.id === other.categoryId)?.name ?? "another block";
    return `Overlaps ${name}, ${formatRange(other.from, other.to)}`;
});

function steps(from: number, to: number, current: number): number[] {
    const out: number[] = [];
    for (let at = from; at <= to; at += STEP) out.push(at);
    return out.includes(current) ? out : [...out, current].sort((a, b) => a - b);
}
const dayName = (minutes: number) => formatYmd(addDays(day.value, Math.floor(minutes / DAY_MINUTES)), { weekday: "long" });

const dayOptions = computed(() => props.days?.map((value) => ({ value, label: formatYmd(value, { weekday: "long", month: "short", day: "numeric" }) })));
const pickedDay = computed({
    get: () => day.value,
    set: (d: Ymd | "") => {
        if (d) day.value = d;
    },
});

const startOptions = computed(() =>
    steps(EARLIEST, DAY_TO - STEP, draft.value.from).map((value) => ({ value, label: formatClock(value), group: dayName(value) })),
);
const endOptions = computed(() =>
    steps(draft.value.from + STEP, draft.value.from + DAY_MINUTES, draft.value.to).map((value) => ({
        value,
        label: `${formatClock(value)} (${formatDuration(value - draft.value.from)})`,
    })),
);
/** Moving the start keeps the length. */
const start = computed({
    get: () => draft.value.from,
    set: (from: number | "") => {
        if (from !== "") draft.value = { ...draft.value, from, to: from + draft.value.to - draft.value.from };
    },
});
const end = computed({
    get: () => draft.value.to,
    set: (to: number | "") => {
        if (to !== "") draft.value.to = to;
    },
});

async function submit() {
    submitted.value = true;
    const { id, categoryId } = draft.value;
    if (categoryId === null || overlap.value || save.isPending.value) return;
    try {
        await save.mutateAsync({ id, payload: payloadOf(draft.value, categoryId, day.value) });
        announce(draft.value.kind === "planned" ? "Planned" : "Logged");
        open.value = false;
    } catch {
        // The mutation's toast reports it; the form keeps its input.
    }
}

async function onDelete() {
    const block = props.blocks.find((b) => b.id === draft.value.id);
    if (!block) return;
    // Deleting a plan unlinks what was logged from it, which adding it back can't restore.
    const linked = props.blocks.some((b) => b.planned_block_id === block.id);
    try {
        await remove.mutateAsync(block.id);
        open.value = false;
        const { id: _id, ...payload } = block;
        toast.push({ message: "Deleted", tone: "success", action: linked ? undefined : { label: "Undo", onClick: () => save.mutate({ payload }) } });
    } catch {
        // The mutation's toast reports it.
    }
}
</script>

<template>
    <Overlay v-model:open="open" :title="title">
        <form id="time-block" class="flex flex-col gap-4" novalidate @submit.prevent="submit">
            <fieldset class="m-0 flex min-w-0 flex-col gap-1.5 border-0 p-0">
                <legend class="mb-1.5 p-0 text-xs font-medium text-fg-muted">Category</legend>
                <div class="flex flex-wrap gap-2">
                    <label
                        v-for="c in choices"
                        :key="c.id"
                        class="flex min-h-touch cursor-pointer items-center gap-2 rounded-full border border-line bg-surface-2 px-3 text-sm text-fg transition-colors duration-100 hover:bg-surface-3 has-checked:border-accent has-checked:bg-accent-soft has-checked:text-accent has-focus-visible:ring-2 has-focus-visible:ring-accent lg:min-h-row"
                    >
                        <!-- eslint-disable-next-line vue/no-restricted-html-elements -- sr-only native radio behind a styled chip (radio-card pattern, PRIMITIVES.md) -->
                        <input v-model="draft.categoryId" type="radio" :name="radioName" class="sr-only" :value="c.id" />
                        <span aria-hidden="true" class="size-2.5 rounded-full" :class="toneOf(c.color).dot"></span>
                        {{ c.name }}
                    </label>
                    <Button variant="ghost" @click="emit('editCategories')">Edit…</Button>
                </div>
                <p v-if="needsCategory" role="alert" class="m-0 text-xs text-danger">Pick a category</p>
            </fieldset>
            <Field v-if="dayOptions" label="Day"><Select v-model="pickedDay" :options="dayOptions" /></Field>
            <div class="grid grid-cols-2 gap-4">
                <Field label="From" :error="overlapText"><Select v-model="start" :options="startOptions" /></Field>
                <Field label="To"><Select v-model="end" :options="endOptions" /></Field>
            </div>
            <Field label="What (optional)"><Input v-model="draft.label" autocomplete="off" maxlength="200" /></Field>
        </form>
        <template #footer>
            <Button v-if="draft.id" variant="danger" class="mr-auto" :loading="remove.isPending.value" @click="onDelete">Delete</Button>
            <Button variant="ghost" @click="open = false">Cancel</Button>
            <Button variant="primary" type="submit" form="time-block" :loading="save.isPending.value">Save</Button>
        </template>
    </Overlay>
</template>
