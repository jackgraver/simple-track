<script setup lang="ts">
import { computed, ref } from "vue";
import { ChevronDown, ChevronRight, ChevronUp, MoreVertical, Trash2 } from "lucide-vue-next";
import type { LogBlock } from "~/api/workout/api";
import type { Exercise } from "~/types/workout";
import { useExercisesPaginated } from "~/api/workout/queries";
import { Badge, Button, Card, Checkbox, Combobox, IconButton, List, ListRow, Menu } from "~/shared/ui";
import type { ComboboxOption, MenuItem } from "~/shared/ui";
import StepMarker from "~/pages/gym/components/StepMarker.vue";
import { formatWeightDelta } from "../exercise/domain/liveLogging";
import { blockDetail, blockName, blockTypeLabel, liftRows, mobilityProgress, type LiftRow } from "../domain/blocks";

const props = defineProps<{
    block: LogBlock;
    n: number;
    open: boolean;
    current: boolean;
}>();

const emit = defineEmits<{
    (e: "toggle"): void;
    (e: "open-exercise", exerciseId: number): void;
    (e: "open-cardio"): void;
    (e: "add-exercise", exerciseId: number, exercise?: Exercise): void;
    (e: "remove-exercise", exerciseId: number): void;
    (e: "set-done", done: boolean): void;
    (e: "set-mobility", checked: string[]): void;
}>();

const done = computed(() => props.block.done_at != null);
const name = computed(() => blockName(props.block));
const detail = computed(() => blockDetail(props.block));
const eyebrow = computed(() => {
    const type = blockTypeLabel[props.block.type];
    return name.value === type ? null : type;
});
const marker = computed(() => (done.value ? "done" : props.current ? "next" : "todo"));
const statusText = computed(() => (done.value ? ", done" : props.current ? ", up next" : ""));
const subtitle = computed(() => [eyebrow.value, detail.value].filter(Boolean).join(" · "));
const toggleIcon = computed(() => (props.open ? ChevronUp : ChevronDown));

const lifts = computed(() => (props.block.type === "lifts" ? liftRows(props.block) : []));
const nextLift = computed(() => lifts.value.find((l) => !l.logged)?.key ?? null);
const liftSubtitle = (l: LiftRow) => {
    if (l.logged) return l.detail;
    const settings = l.machineSettings
        .slice(0, 3)
        .map((s) => `${s.label} ${s.value.trim() || "—"}`)
        .join(" · ");
    return [l.weight != null ? `${l.weight} lb` : null, settings || l.detail].filter(Boolean).join(" · ");
};
const overloadBadge = (l: LiftRow) => {
    const o = l.overload;
    if (l.logged || o.kind !== "up") return null;
    return { text: `${o.earned ? "↑ " : ""}${formatWeightDelta(o.delta)}`, tone: o.earned ? "success" : "neutral" } as const;
};
const liftTextClass = (l: LiftRow) => (l.logged ? "text-fg-muted" : "text-fg");
const liftSubtitleClass = (l: LiftRow) => (l.logged ? "text-fg" : "");
const isNext = (l: LiftRow) => props.current && l.key === nextLift.value;
const cardClass = computed(() => (props.open && !done.value ? "border-fg" : ""));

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
const mobilityAllDone = computed(() => {
    const p = mobilityProgress(props.block);
    return p.total > 0 && p.checked === p.total;
});
const toggleItem = (item: string) => {
    const next = new Set(checked.value);
    if (next.has(item)) next.delete(item);
    else next.add(item);
    emit("set-mobility", mobilityItems.value.filter((i) => next.has(i)));
};

const cardioLogged = computed(() => (props.block.cardio?.minutes ?? 0) > 0);
const cardioAction = computed(() => (cardioLogged.value ? "Edit cardio" : "Log cardio"));
const doneLabel = computed(() => (props.block.type === "mobility" && !mobilityAllDone.value ? "Done, skip the rest" : "Done with this block"));
</script>

<template>
    <Card padding="none" :class="cardClass">
        <List>
            <ListRow :aria-expanded="open" @click="emit('toggle')">
                <template #leading><StepMarker :n="n" :state="marker" /></template>
                <span class="font-semibold">{{ name }}</span>
                <span class="sr-only">{{ statusText }}</span>
                <template v-if="subtitle" #subtitle>
                    <span class="tabular-nums">{{ subtitle }}</span>
                </template>
                <template #trailing>
                    <component :is="toggleIcon" class="size-4 text-fg-subtle" aria-hidden="true" />
                </template>
            </ListRow>

            <template v-if="open">
                <template v-if="block.type === 'lifts'">
                    <ListRow v-for="l in lifts" :key="l.key" @click="emit('open-exercise', l.exerciseId)">
                        <span :class="liftTextClass(l)">{{ l.name }}</span>
                        <span v-if="l.logged" class="sr-only">, logged</span>
                        <span v-else-if="isNext(l)" class="sr-only">, up next</span>
                        <template #subtitle>
                            <span class="tabular-nums" :class="liftSubtitleClass(l)">{{ liftSubtitle(l) }}</span>
                        </template>
                        <template #trailing>
                            <Badge v-if="l.logged" tone="success">Logged</Badge>
                            <Badge v-else-if="isNext(l)" tone="accent">Next</Badge>
                            <Badge v-else-if="overloadBadge(l)" :tone="overloadBadge(l)!.tone">{{ overloadBadge(l)!.text }}</Badge>
                        </template>
                        <template #end>
                            <Menu :items="rowMenu" @select="onRowMenu(l, $event)">
                                <IconButton :label="`More actions for ${l.name}`">
                                    <MoreVertical />
                                </IconButton>
                            </Menu>
                        </template>
                    </ListRow>
                    <li class="px-3 py-2 lg:px-4">
                        <Combobox
                            :options="exerciseOptions"
                            :has-more="hasNextPage ?? false"
                            :loading="isFetching"
                            placeholder="Add an exercise…"
                            @select="addExercise"
                            @load-more="() => hasNextPage && fetchNextPage()"
                            @search="(q: string) => (exerciseSearch = q)"
                        />
                    </li>
                </template>

                <template v-else-if="block.type === 'mobility'">
                    <li v-for="item in mobilityItems" :key="item" class="px-3 lg:px-4">
                        <Checkbox :model-value="checked.has(item)" :label="item" @update:model-value="toggleItem(item)" />
                    </li>
                </template>

                <ListRow v-else @click="emit('open-cardio')">
                    {{ cardioAction }}
                    <template v-if="block.planned_cardio && !cardioLogged" #subtitle>
                        <span class="tabular-nums">{{ block.planned_cardio.type }} · {{ block.planned_cardio.minutes }} min planned</span>
                    </template>
                    <template #trailing>
                        <ChevronRight class="size-4 text-fg-subtle" aria-hidden="true" />
                    </template>
                </ListRow>

                <li class="p-3 lg:px-4">
                    <Button v-if="!done" variant="primary" size="lg" block @click="emit('set-done', true)">{{ doneLabel }}</Button>
                    <Button v-else variant="ghost" block @click="emit('set-done', false)">Not done yet</Button>
                </li>
            </template>
        </List>
    </Card>
</template>
