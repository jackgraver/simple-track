<script setup lang="ts">
import { computed, ref } from "vue";
import { SkipForward, Trash2, Undo2 } from "lucide-vue-next";
import { useExerciseSearchPages } from "~/api/workout/queries";
import { Card, Combobox, List } from "~/shared/ui";
import type { ComboboxOption, MenuItem } from "~/shared/ui";
import SessionStepRow from "~/pages/gym/logging/components/SessionStepRow.vue";
import { overloadBadge, upNextSubtitle } from "~/pages/gym/logging/exercise/domain/upNext";
import type { LogBodyEmits, LogBodyProps } from "../logBody";
import { liftRows, type LiftRow } from "./rows";

const props = defineProps<LogBodyProps>();
const emit = defineEmits<LogBodyEmits>();

const lifts = computed(() => liftRows(props.block));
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
    if (key === "remove") emit("act", { type: "remove-exercise", exerciseId: l.exerciseId });
    if (key === "skip" || key === "unskip") {
        emit("act", { type: "set-exercise-skipped", exerciseId: l.exerciseId, skipped: key === "skip" });
    }
};

const openExercise = (exerciseId: number) => emit("act", { type: "open-exercise", exerciseId });

// Not the block's `draft`: the search box comes back empty when a collapsed block reopens.
const search = ref("");
const existingIds = computed(() => lifts.value.map((l) => l.exerciseId));
const {
    items: catalog,
    fetchNextPage,
    hasNextPage,
    isFetchingNextPage,
    isPending: catalogPending,
    isSlow: catalogSlow,
} = useExerciseSearchPages(search);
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
    const exerciseId = o.value as number;
    emit("act", { type: "add-exercise", exerciseId, exercise: catalog.value.find((ex) => ex.ID === exerciseId) });
};
</script>

<template>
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
                    @select="openExercise(upNext.exerciseId)"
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
                    @select="openExercise(l.exerciseId)"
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
        @search="(text: string) => (search = text)"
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
                    @select="openExercise(l.exerciseId)"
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
                    @select="openExercise(l.exerciseId)"
                    @menu="onRowMenu(l, $event)"
                />
            </List>
        </Card>
    </section>
</template>
