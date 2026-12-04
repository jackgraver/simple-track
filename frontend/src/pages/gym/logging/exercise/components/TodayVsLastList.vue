<script setup lang="ts">
import { Pencil, RotateCcw, Trash2 } from "lucide-vue-next";
import { computed } from "vue";
import { IconButton, List, ListRow } from "~/shared/ui";
import type { SetSide } from "~/types/workout";
import type { LoggedSetWithStatus } from "../../store/useWorkoutStore";
import { setsTally } from "../domain/liveLogging";
import { useOnline } from "~/api/online";
import { dialogManager } from "~/composables/dialog/useDialog";
import { hasSides, pairSets, setsForProgression, sideSet, type SetPair } from "../domain/unilateral";
import UnilateralSetCard from "./UnilateralSetCard.vue";

// Below the fold: every set today next to the same set last session, and whether the weight goes up next time.
// Tap a saved set to edit it with the slider above; tap it again to go back to the current set.
const props = defineProps<{
    sets: LoggedSetWithStatus[];
    editingIndex: number | null;
    previous: { weight: number; reps: number; side?: SetSide | null }[];
    /** Planned number of sets, for the done/total count. */
    target: number;
    /** Sets done (complete pairs when unilateral); defaults to the number of rows. */
    done?: number;
}>();

const emit = defineEmits<{
    (e: "select", index: number, row: HTMLElement): void;
    (e: "delete", index: number): void;
    (e: "retry", index: number): void;
}>();

const online = useOnline();

function diff(index: number): { text: string; tone: string } {
    return diffOf(props.sets[index], previousFlat.value[index]);
}

// The plain list (no sides today) compares set N with last session's set N. Sided history counts one
// set per pair (its weaker side), so set 2 isn't compared with set 1's right side.
const previousFlat = computed(() => setsForProgression(props.previous));

function diffOf(
    set: { weight: number; reps: number } | undefined,
    prev: { weight: number; reps: number } | undefined,
): { text: string; tone: string } {
    if (!set || !prev) return { text: "new", tone: "text-fg-subtle" };
    if (set.weight !== prev.weight) {
        const d = set.weight - prev.weight;
        return { text: `${d > 0 ? "+" : "−"}${Math.abs(d)} lb`, tone: d > 0 ? "text-success" : "text-fg-muted" };
    }
    const d = set.reps - prev.reps;
    if (d === 0) return { text: "", tone: "text-fg-subtle" };
    return { text: `${d > 0 ? "+" : "−"}${Math.abs(d)} rep${Math.abs(d) === 1 ? "" : "s"}`, tone: d > 0 ? "text-success" : "text-warn" };
}

/* ---------- unilateral: one card per set number, split Left | Right ---------- */
// Each side is its own logged set. Tap a side to edit it; deleting a side is in edit mode.
type Row = LoggedSetWithStatus;
const paired = computed(() => hasSides(props.sets));
const pairs = computed(() => pairSets(props.sets));
const previousPairs = computed(() => pairSets(props.previous));

function pairKey(pair: SetPair<Row>): string {
    return [pair.left, pair.right, pair.both].map((e) => e?.set.key ?? "").join("+");
}
function lastFor(p: number) {
    const prev = previousPairs.value[p];
    return { left: sideSet(prev, "left"), right: sideSet(prev, "right") };
}

// Deleting a set is final, so the delete button asks first and only emits once confirmed.
async function confirmDelete(index: number) {
    const ok = await dialogManager.confirm({
        title: `Confirm Delete Set ${index + 1}`,
        confirmText: "Delete",
        cancelText: "Cancel",
        tone: "danger",
        buttonAlign: "center",
    });
    if (ok) emit("delete", index);
}
</script>

<template>
    <section v-if="sets.length" class="flex flex-col gap-2" aria-label="Sets">
        <div class="flex flex-wrap items-baseline justify-between gap-x-3 gap-y-1">
            <p class="m-0 text-xs font-semibold tracking-wide text-fg-muted uppercase">
                Sets <span class="tabular-nums">{{ setsTally(done ?? sets.length, target) }}</span>
            </p>
        </div>
        <div v-if="paired" class="flex flex-col gap-3">
            <UnilateralSetCard
                v-for="(pair, p) in pairs"
                :key="pairKey(pair)"
                :number="p + 1"
                :pair="pair"
                :last="lastFor(p)"
                :editing-index="editingIndex"
                @select="(index, el) => emit('select', index, el)"
                @retry="(index) => emit('retry', index)"
            />
        </div>
        <List v-else class="rounded-card border border-line bg-surface">
            <ListRow
                v-for="(set, index) in sets"
                :key="set.key"
                :pending="set.status === 'pending'"
                :error="set.status === 'error'"
                :selected="editingIndex === index"
                @click="(ev: MouseEvent) => emit('select', index, ev.currentTarget as HTMLElement)"
            >
                <span class="tabular-nums">Set {{ index + 1 }} · {{ set.weight }} × {{ set.reps }}</span>
                <template #subtitle>
                    <span class="tabular-nums">
                        Last {{ previousFlat[index] ? `${previousFlat[index].weight} × ${previousFlat[index].reps}` : "—" }}
                    </span>
                </template>
                <template #trailing>
                    <span v-if="set.status === 'error'" class="text-xs text-danger">Didn't save</span>
                    <span v-else-if="set.status === 'pending' && !online" class="text-xs text-fg-muted">Waiting for connection</span>
                    <span v-else-if="diff(index).text" class="text-sm font-medium tabular-nums" :class="diff(index).tone">{{ diff(index).text }}</span>
                    <span
                        aria-hidden="true"
                        class="ml-4 flex shrink-0 items-center transition-colors duration-100"
                        :class="editingIndex === index ? 'text-accent' : 'text-fg-muted hover:text-fg'"
                    >
                        <Pencil class="size-5" />
                    </span>
                </template>
                <template #end>
                    <div class="flex items-center gap-1">
                        <IconButton
                            v-if="set.status === 'error'"
                            :label="`Retry saving set ${index + 1}`"
                            variant="danger"
                            @click="emit('retry', index)"
                        >
                            <RotateCcw />
                        </IconButton>
                        <IconButton :label="`Delete set ${index + 1}`" variant="danger" @click="confirmDelete(index)"><Trash2 /></IconButton>
                    </div>
                </template>
            </ListRow>
        </List>
    </section>
</template>
