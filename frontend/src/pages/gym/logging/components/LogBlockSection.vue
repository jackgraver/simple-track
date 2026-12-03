<script setup lang="ts">
import { computed, ref } from "vue";
import { ChevronDown, ChevronUp, Plus, Trash2 } from "lucide-vue-next";
import type { LogBlock } from "~/api/workout/api";
import type { Exercise } from "~/types/workout";
import { useExercisesPaginated } from "~/api/workout/queries";
import { Button, Card, Checkbox, Combobox, Input, List, ListRow } from "~/shared/ui";
import type { ComboboxOption, MenuItem } from "~/shared/ui";
import StepMarker from "~/pages/gym/components/StepMarker.vue";
import { addListItem } from "~/pages/gym/plans/domain/routine";
import { overloadBadge, upNextSubtitle } from "../exercise/domain/upNext";
import { blockDetail, blockName, blockTypeLabel, liftRows, type LiftRow } from "../domain/blocks";
import SessionStepRow from "./SessionStepRow.vue";

const props = defineProps<{
    block: LogBlock;
    n: number;
    open: boolean;
    current: boolean;
    last: boolean;
}>();

const emit = defineEmits<{
    (e: "toggle"): void;
    (e: "open-exercise", exerciseId: number): void;
    (e: "open-cardio"): void;
    (e: "add-exercise", exerciseId: number, exercise?: Exercise): void;
    (e: "remove-exercise", exerciseId: number): void;
    (e: "set-done", done: boolean): void;
    (e: "set-mobility", checked: string[]): void;
    (e: "set-mobility-items", items: string[]): void;
    (e: "remove"): void;
}>();

const done = computed(() => props.block.done_at != null);
const name = computed(() => blockName(props.block));
const subtitle = computed(() => {
    const type = blockTypeLabel[props.block.type];
    return [name.value === type ? null : type, blockDetail(props.block)].filter(Boolean).join(" · ");
});
const marker = computed(() => (done.value ? "done" : props.current ? "next" : "todo"));
const statusText = computed(() => (done.value ? ", done" : props.current ? ", up next" : ""));
const toggleIcon = computed(() => (props.open ? ChevronUp : ChevronDown));

const lifts = computed(() => (props.block.type === "lifts" ? liftRows(props.block) : []));
const left = computed(() => lifts.value.filter((l) => !l.logged));
const upNext = computed(() => (props.current ? (left.value[0] ?? null) : null));
const others = computed(() => (upNext.value ? left.value.slice(1) : left.value));
const othersHeading = computed(() => (upNext.value ? "Or pick another" : "Exercises"));
const logged = computed(() => lifts.value.filter((l) => l.logged));

const rowMenu: MenuItem[] = [{ key: "remove", label: "Remove from this workout", icon: Trash2, tone: "danger" }];
const onRowMenu = (l: LiftRow, key: string) => {
    if (key === "remove") emit("remove-exercise", l.exerciseId);
};

const exerciseSearch = ref("");
const { data: pages, fetchNextPage, hasNextPage, isFetching } = useExercisesPaginated(exerciseSearch);
const catalog = computed(() => pages.value?.pages.flatMap((p) => p.exercises) ?? []);
const exerciseOptions = computed<ComboboxOption[]>(() => {
    const existing = new Set(lifts.value.map((l) => l.exerciseId));
    return catalog.value.filter((ex) => !existing.has(ex.ID)).map((ex) => ({ label: ex.name, value: ex.ID }));
});
const addExercise = (o: ComboboxOption) => {
    const id = o.value as number;
    emit("add-exercise", id, catalog.value.find((ex) => ex.ID === id));
};

const mobilityItems = computed(() => props.block.mobility_items ?? []);
const checked = computed(() => new Set(props.block.mobility_checked ?? []));
const toggleItem = (item: string) => {
    const next = new Set(checked.value);
    if (next.has(item)) next.delete(item);
    else next.add(item);
    emit("set-mobility", mobilityItems.value.filter((i) => next.has(i)));
};

const moveDraft = ref("");
const addMove = () => {
    const next = addListItem(mobilityItems.value, moveDraft.value);
    moveDraft.value = "";
    if (next !== mobilityItems.value) emit("set-mobility-items", next);
};

const addedToday = computed(() => props.block.plan_block_id == null);

const cardioLogged = computed(() => (props.block.cardio?.minutes ?? 0) > 0);
const workDone = computed(() => {
    if (props.block.type === "lifts") return lifts.value.length > 0 && left.value.length === 0;
    if (props.block.type === "mobility") return mobilityItems.value.length > 0 && mobilityItems.value.every((i) => checked.value.has(i));
    return cardioLogged.value;
});
const doneVariant = computed(() => (workDone.value ? "primary" : "secondary"));
const railClass = computed(() => (done.value ? "bg-success/40" : "bg-line-strong"));
const bodyClass = computed(() => {
    if (props.last) return props.open ? "pt-1" : "";
    return props.open ? "pt-1 pb-4" : "pb-3";
});
const cardioSubtitle = computed(() => blockDetail(props.block));
</script>

<template>
    <section class="grid grid-cols-[2.75rem_1fr]" :aria-label="name">
        <List class="col-span-2 overflow-hidden rounded-control">
            <ListRow flush :aria-expanded="open" @click="emit('toggle')">
                <template #leading><StepMarker :n="n" :state="marker" /></template>
                <span class="font-semibold">{{ name }}</span>
                <span class="sr-only">{{ statusText }}</span>
                <template v-if="subtitle" #subtitle>
                    <span class="tabular-nums">{{ subtitle }}</span>
                </template>
                <template #trailing>
                    <component :is="toggleIcon" class="size-5 text-fg-subtle" aria-hidden="true" />
                </template>
            </ListRow>
        </List>

        <div class="flex flex-col items-center" aria-hidden="true">
            <span v-if="!last" class="w-px flex-1" :class="railClass" />
        </div>
        <div class="flex min-w-0 flex-col gap-4" :class="bodyClass">
            <template v-if="open">
                <template v-if="block.type === 'lifts'">
                    <section v-if="upNext" class="flex flex-col gap-2" aria-label="Up next">
                        <h3 class="m-0 text-xs font-semibold uppercase tracking-wide text-accent">Up next</h3>
                        <Card padding="none" class="overflow-hidden ring-2 ring-accent">
                            <List>
                                <SessionStepRow
                                    :name="upNext.name"
                                    :subtitle="upNextSubtitle(upNext)"
                                    :badge="overloadBadge(upNext)"
                                    :menu="rowMenu"
                                    featured
                                    @select="emit('open-exercise', upNext.exerciseId)"
                                    @menu="onRowMenu(upNext, $event)"
                                />
                            </List>
                        </Card>
                    </section>
                    <section v-if="others.length" class="flex flex-col gap-2" aria-label="Also left">
                        <h3 class="m-0 text-xs font-semibold uppercase tracking-wide text-fg-muted">{{ othersHeading }}</h3>
                        <Card padding="none" class="overflow-hidden">
                            <List>
                                <SessionStepRow
                                    v-for="l in others"
                                    :key="l.key"
                                    :name="l.name"
                                    :subtitle="upNextSubtitle(l)"
                                    :menu="rowMenu"
                                    @select="emit('open-exercise', l.exerciseId)"
                                    @menu="onRowMenu(l, $event)"
                                />
                            </List>
                        </Card>
                    </section>
                    <Combobox
                        :options="exerciseOptions"
                        :has-more="hasNextPage ?? false"
                        :loading="isFetching"
                        placeholder="Add an exercise…"
                        @select="addExercise"
                        @load-more="() => hasNextPage && fetchNextPage()"
                        @search="(q: string) => (exerciseSearch = q)"
                    />
                    <section v-if="logged.length" class="flex flex-col gap-2" aria-label="Done">
                        <h3 class="m-0 text-xs font-semibold uppercase tracking-wide text-fg-muted">Done</h3>
                        <Card padding="none" class="overflow-hidden">
                            <List>
                                <SessionStepRow
                                    v-for="l in logged"
                                    :key="l.key"
                                    :name="l.name"
                                    :subtitle="l.detail"
                                    done
                                    @select="emit('open-exercise', l.exerciseId)"
                                />
                            </List>
                        </Card>
                    </section>
                </template>

                <Card v-else-if="block.type === 'mobility'" padding="none" class="overflow-hidden">
                    <List>
                        <li v-for="item in mobilityItems" :key="item" class="px-3 lg:px-4">
                            <Checkbox :model-value="checked.has(item)" :label="item" @update:model-value="toggleItem(item)" />
                        </li>
                        <li>
                            <form
                                class="flex min-h-touch items-center gap-3 px-3 py-2 lg:min-h-row lg:px-4"
                                @submit.prevent="addMove"
                                @focusout="moveDraft.trim() && addMove()"
                            >
                                <Plus class="size-4 shrink-0 text-fg-muted" aria-hidden="true" />
                                <div class="min-w-0 flex-1">
                                    <Input
                                        v-model="moveDraft"
                                        variant="plain"
                                        :aria-label="`Add a move to ${name}`"
                                        placeholder="Add a move…"
                                        autocomplete="off"
                                        enterkeyhint="done"
                                    />
                                </div>
                            </form>
                        </li>
                    </List>
                </Card>

                <Card v-else padding="none" class="overflow-hidden">
                    <List>
                        <SessionStepRow :name="name" :subtitle="cardioSubtitle" :done="cardioLogged" @select="emit('open-cardio')" />
                    </List>
                </Card>

                <Button v-if="!done" :variant="doneVariant" block @click="emit('set-done', true)">Done with this block</Button>
                <div v-if="done || addedToday" class="flex flex-wrap gap-2">
                    <Button v-if="done" variant="ghost" size="sm" @click="emit('set-done', false)">Not done yet</Button>
                    <Button v-if="addedToday" variant="ghost" size="sm" @click="emit('remove')">
                        <template #icon-left><Trash2 class="size-4" /></template>
                        Remove block
                    </Button>
                </div>
            </template>
        </div>
    </section>
</template>
