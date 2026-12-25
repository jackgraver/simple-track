<script setup lang="ts">
import { computed, ref, watch } from "vue";
import { ChevronDown, ChevronUp, CircleCheck, Plus, SkipForward, Trash2, Undo2 } from "lucide-vue-next";
import type { Exercise, LogBlock } from "~/api/workout/types";
import { useExerciseSearchPages } from "~/api/workout/queries";
import { Button, Card, Checkbox, Combobox, Input, List, ListRow } from "~/shared/ui";
import type { ComboboxOption, MenuItem } from "~/shared/ui";
import { addListItem } from "~/pages/gym/plans/domain/routine";
import { overloadBadge, upNextSubtitle } from "../exercise/domain/upNext";
import { blockDetail, blockDone, blockName, blockSkipped, blockStarted, blockTypeLabel, blockWorkDone, liftRows, type LiftRow } from "../domain/blocks";
import SessionStepRow from "./SessionStepRow.vue";

const props = defineProps<{
    block: LogBlock;
    open: boolean;
    current: boolean;
    routine?: string;
    single?: boolean;
}>();

const emit = defineEmits<{
    (e: "toggle"): void;
    (e: "open-exercise", exerciseId: number): void;
    (e: "open-cardio"): void;
    (e: "add-exercise", exerciseId: number, exercise?: Exercise): void;
    (e: "remove-exercise", exerciseId: number): void;
    (e: "set-done", done: boolean): void;
    (e: "set-skipped", skipped: boolean): void;
    (e: "set-exercise-skipped", exerciseId: number, skipped: boolean): void;
    (e: "set-mobility", checked: string[]): void;
    (e: "set-mobility-items", items: string[]): void;
}>();

const done = computed(() => blockDone(props.block));
const skipped = computed(() => blockSkipped(props.block));
const name = computed(() => blockName(props.block));
const subtitle = computed(() => {
    const type = blockTypeLabel[props.block.type];
    return [props.routine, name.value === type ? null : type, blockDetail(props.block)].filter(Boolean).join(" · ");
});
const statusText = computed(() => (done.value ? ", done" : skipped.value ? ", skipped" : props.current ? ", up next" : ""));
const toggleIcon = computed(() => (props.open ? ChevronUp : ChevronDown));

const lifts = computed(() => (props.block.type === "lifts" ? liftRows(props.block) : []));
const left = computed(() => lifts.value.filter((l) => !l.logged && !l.skipped));
const skippedLifts = computed(() => lifts.value.filter((l) => l.skipped));
const upNext = computed(() => (props.current ? (left.value[0] ?? null) : null));
const others = computed(() => (upNext.value ? left.value.slice(1) : left.value));
const othersHeading = computed(() => (upNext.value ? "Or pick another" : "Exercises"));
const logged = computed(() => lifts.value.filter((l) => l.logged));

const removeItem: MenuItem = { key: "remove", label: "Remove from this workout", icon: Trash2, tone: "danger" };
const rowMenu: MenuItem[] = [{ key: "skip", label: "Skip today", icon: SkipForward }, removeItem];
const skippedMenu: MenuItem[] = [{ key: "unskip", label: "Don't skip", icon: Undo2 }, removeItem];
const onRowMenu = (l: LiftRow, key: string) => {
    if (key === "remove") emit("remove-exercise", l.exerciseId);
    if (key === "skip" || key === "unskip") emit("set-exercise-skipped", l.exerciseId, key === "skip");
};

const exerciseSearch = ref("");
// Collapsing unmounts the search box, which comes back empty.
watch(
    () => props.open,
    () => (exerciseSearch.value = ""),
);
const existingIds = computed(() => lifts.value.map((l) => l.exerciseId));
const {
    items: catalog,
    fetchNextPage,
    hasNextPage,
    isFetchingNextPage,
    isPending: catalogPending,
    isSlow: catalogSlow,
} = useExerciseSearchPages(exerciseSearch);
const exerciseOptions = computed<ComboboxOption[]>(() => {
    const existing = new Set(existingIds.value);
    const options = catalog.value.map((ex) =>
        existing.has(ex.ID)
            ? { label: ex.name, value: ex.ID, disabled: true, note: "Already in list" }
            : { label: ex.name, value: ex.ID },
    );
    return [...options.filter((o) => !o.disabled), ...options.filter((o) => o.disabled)];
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

const cardioLogged = computed(() => (props.block.cardio?.minutes ?? 0) > 0);
const doneVariant = computed(() => (blockWorkDone(props.block) ? "primary" : "secondary"));
const started = computed(() => blockStarted(props.block));
const bodyClass = computed(() => (props.open ? "pt-1 pb-4" : ""));
const cardioSubtitle = computed(() => blockDetail(props.block));
</script>

<template>
    <section class="mb-0.5 flex flex-col border-b border-line pb-0.5" :aria-label="name">
        <List class="overflow-hidden rounded-control">
            <ListRow flush :aria-expanded="open" @click="emit('toggle')">
                <span class="font-semibold" :class="current ? 'text-accent' : ''">{{ name }}</span>
                <span class="sr-only">{{ statusText }}</span>
                <template v-if="subtitle" #subtitle>
                    <span class="tabular-nums">{{ subtitle }}</span>
                </template>
                <template #trailing>
                    <CircleCheck v-if="done" class="size-5 text-success" aria-hidden="true" />
                    <SkipForward v-else-if="skipped" class="size-5 text-fg-muted" aria-hidden="true" />
                    <component :is="toggleIcon" class="size-5 text-fg-subtle" aria-hidden="true" />
                </template>
            </ListRow>
        </List>

        <div class="flex min-w-0 flex-col gap-4 px-2" :class="bodyClass">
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
                        :filter="false"
                        :has-more="hasNextPage ?? false"
                        :loading="isFetchingNextPage || (catalogPending && !exerciseOptions.length)"
                        :stale="catalogSlow"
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
                    <section v-if="skippedLifts.length" class="flex flex-col gap-2" aria-label="Skipped">
                        <h3 class="m-0 text-xs font-semibold uppercase tracking-wide text-fg-muted">Skipped</h3>
                        <Card padding="none" class="overflow-hidden">
                            <List>
                                <SessionStepRow
                                    v-for="l in skippedLifts"
                                    :key="l.key"
                                    :name="l.name"
                                    :subtitle="upNextSubtitle(l)"
                                    :menu="skippedMenu"
                                    skipped
                                    @select="emit('open-exercise', l.exerciseId)"
                                    @menu="onRowMenu(l, $event)"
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

                <template v-else>
                    <section v-if="cardioLogged" class="flex flex-col gap-2" aria-label="Done">
                        <h3 class="m-0 text-xs font-semibold uppercase tracking-wide text-fg-muted">Done</h3>
                        <Card padding="none" class="overflow-hidden">
                            <List>
                                <SessionStepRow :name="name" :subtitle="cardioSubtitle" done @select="emit('open-cardio')" />
                            </List>
                        </Card>
                    </section>
                    <Card v-else-if="skipped" padding="none" class="overflow-hidden">
                        <List>
                            <SessionStepRow :name="name" :subtitle="cardioSubtitle" skipped @select="emit('open-cardio')" />
                        </List>
                    </Card>
                    <section v-else-if="current" class="flex flex-col gap-2" aria-label="Up next">
                        <h3 class="m-0 text-xs font-semibold uppercase tracking-wide text-accent">Up next</h3>
                        <Card padding="none" class="overflow-hidden ring-2 ring-accent">
                            <List>
                                <SessionStepRow :name="name" :subtitle="cardioSubtitle" featured @select="emit('open-cardio')" />
                            </List>
                        </Card>
                    </section>
                    <Card v-else padding="none" class="overflow-hidden">
                        <List>
                            <SessionStepRow :name="name" :subtitle="cardioSubtitle" @select="emit('open-cardio')" />
                        </List>
                    </Card>
                </template>

                <Button v-if="done" variant="ghost" size="sm" class="self-start" @click="emit('set-done', false)">Not done yet</Button>
                <Button v-else-if="skipped" variant="ghost" size="sm" class="self-start" @click="emit('set-skipped', false)">
                    Don't skip this block
                </Button>
                <div v-else-if="!single" class="flex flex-col gap-2">
                    <Button :variant="doneVariant" block @click="emit('set-done', true)">Done with this block</Button>
                    <Button v-if="!started" variant="ghost" block @click="emit('set-skipped', true)">Skip this block</Button>
                </div>
            </template>
        </div>
    </section>
</template>
