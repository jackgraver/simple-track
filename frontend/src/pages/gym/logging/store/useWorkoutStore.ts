import type { BlockType, Exercise, LogBlock, LoggedExercise, WorkoutLogsPreviousResponse } from "~/api/workout/types";
import { useWorkoutLogsPrevious } from "~/api/workout/queries";
import {
    useAddExerciseToLogBlock,
    useAddLogBlock,
    useSetLogBlockMobilityItems,
    useRemoveExerciseFromLogBlock,
    useSetLogBlockDone,
    useSetLogBlockSkips,
    useSetLogBlockMobility,
    useUpsertLogBlockCardio,
} from "~/api/workout/mutations/logBlocks";
import { userKey } from "~/utils/userStorage";
import { useWebStorageJsonSync } from "~/composables/useWebStorageJsonSync";
import { sortExerciseGroupsByLogOrder } from "./sortExerciseGroupsByLogOrder";
import { computed, ref, toValue, watch, type MaybeRefOrGetter } from "vue";
import { offsetToDate } from "~/utils/today";
import type { SetRow } from "~/api/workout/cache/sets";
import { exerciseIdOf } from "~/pages/gym/blocks/lifts/rows";
import type { BlockSettle } from "../domain/blocks";

const HIDDEN_EXERCISES_STORAGE_PREFIX = "workout:hidden-block-exercises:";

type HiddenExercisesSnapshot = { keys: string[] };

const hiddenKey = (blockId: number, exerciseId: number) => `${blockId}:${exerciseId}`;

export type ExerciseGroup = {
    planned?: Exercise;
    logged?: LoggedExercise;
    previous?: LoggedExercise;
    max?: LoggedExercise;
    /** Just added: the server hasn't sent its previous/max yet, so "no history" isn't known. */
    historyLoading?: boolean;
};

/** A set row with its derived save state (cache + pending/failed mutations, see `deriveSetRows`). */
export type LoggedSetWithStatus = SetRow;

/** `preview` is shown in place of the day while it is set. Its block ids may not exist, so don't write to them. */
export function useWorkoutStore(
    offset: MaybeRefOrGetter<number> = 0,
    preview?: () => WorkoutLogsPreviousResponse | undefined,
) {
    const workoutLogsQuery = useWorkoutLogsPrevious(offset);
    const data = computed(() => preview?.() ?? workoutLogsQuery.data.value);
    /** The day a write targets, fixed when the action starts (not when it settles). */
    const currentDate = () => offsetToDate(toValue(offset));

    const addExerciseMutation = useAddExerciseToLogBlock();
    const removeExerciseMutation = useRemoveExerciseFromLogBlock();
    const blockDoneMutation = useSetLogBlockDone();
    const blockSkipMutation = useSetLogBlockSkips();
    const blockMobilityMutation = useSetLogBlockMobility();
    const blockCardioMutation = useUpsertLogBlockCardio();
    const addBlockMutation = useAddLogBlock();
    const blockMobilityItemsMutation = useSetLogBlockMobilityItems();

    /** Planned exercises taken out of a block without logging anything (`block:exercise`), per workout log. */
    const hidden = ref<Set<string>>(new Set());

    const hiddenExercisesStorageKey = computed(() => {
        const id = workoutLogsQuery.data.value?.day?.ID;
        if (id == null) return "";
        return userKey(`${HIDDEN_EXERCISES_STORAGE_PREFIX}${id}`) ?? "";
    });

    const hiddenExercisesSync = useWebStorageJsonSync<HiddenExercisesSnapshot>({
        key: hiddenExercisesStorageKey,
        watchSources: [hidden],
        getSnapshot: () => ({ keys: [...hidden.value] }),
        canPersist: () => hiddenExercisesStorageKey.value !== "",
        tryRestore: (parsed, ctx) => {
            const keys = (parsed as { keys?: unknown } | null)?.keys;
            if (!Array.isArray(keys)) {
                ctx.remove();
                return false;
            }
            hidden.value = new Set(keys.filter((k): k is string => typeof k === "string"));
            return true;
        },
    });

    watch(
        () => workoutLogsQuery.data.value?.day?.ID,
        (workoutLogId) => {
            hiddenExercisesSync.setSaveEnabled(false);
            hidden.value = new Set();
            if (workoutLogId == null) {
                hiddenExercisesSync.setSaveEnabled(true);
                return;
            }
            hiddenExercisesSync.restore();
            hiddenExercisesSync.setSaveEnabled(true);
        },
        { immediate: true },
    );

    const setHidden = (blockId: number, exerciseId: number, on: boolean) => {
        const key = hiddenKey(blockId, exerciseId);
        if (hidden.value.has(key) === on) return;
        const next = new Set(hidden.value);
        if (on) next.add(key);
        else next.delete(key);
        hidden.value = next;
    };

    /** Exercises added since the day was last refetched (`block:exercise`): their history is still on its way. */
    const justAdded = ref<Set<string>>(new Set());
    watch(
        () => addExerciseMutation.isPending.value || workoutLogsQuery.isFetching.value,
        (busy) => {
            if (!busy && justAdded.value.size) justAdded.value = new Set();
        },
    );

    const blocks = computed<LogBlock[]>(() =>
        (data.value?.blocks ?? []).map((b) => {
            if (b.type !== "lifts") return b;
            const exercises = sortExerciseGroupsByLogOrder(b.exercises ?? [])
                .filter((g) => {
                    const id = exerciseIdOf(g);
                    return id == null || !hidden.value.has(hiddenKey(b.id, id));
                })
                .map((g) => {
                    const id = exerciseIdOf(g);
                    const loading = id != null && !g.previous && justAdded.value.has(hiddenKey(b.id, id));
                    return loading ? { ...g, historyLoading: true } : g;
                });
            return { ...b, exercises };
        }),
    );

    /** Every lift of the day, block by block. */
    const log = computed<ExerciseGroup[]>(() => blocks.value.flatMap((b) => b.exercises ?? []));

    const pending = computed(() => workoutLogsQuery.isPending.value);
    const error = computed(() => workoutLogsQuery.error.value);

    // All of these update the cache at once and report failures themselves (rollback + Retry toast).
    const addExerciseToBlock = (blockId: number, exerciseId: number, exercise?: Exercise): void => {
        setHidden(blockId, exerciseId, false);
        justAdded.value = new Set(justAdded.value).add(hiddenKey(blockId, exerciseId));
        addExerciseMutation.mutate({ date: currentDate(), blockId, exerciseId, exercise });
    };

    const removeExerciseFromBlock = (blockId: number, exerciseId: number): void => {
        const block = workoutLogsQuery.data.value?.blocks?.find((b) => b.id === blockId);
        const group = block?.exercises?.find((g) => exerciseIdOf(g) === exerciseId);
        // Nothing logged: the server has nothing to delete, so just hide it here.
        if (!group?.logged) {
            setHidden(blockId, exerciseId, true);
            return;
        }
        setHidden(blockId, exerciseId, false);
        removeExerciseMutation.mutate({ date: currentDate(), blockId, exerciseId });
    };

    const setBlockDone = (blockId: number, done: boolean): void => {
        blockDoneMutation.mutate({ date: currentDate(), blockId, done, at: new Date().toISOString() });
    };

    const setBlockSkipped = (blockId: number, skipped: boolean): void => {
        blockSkipMutation.mutate({ date: currentDate(), blockId, skipped, at: new Date().toISOString() });
    };

    const setExerciseSkipped = (blockId: number, exerciseId: number, skipped: boolean): void => {
        const current = workoutLogsQuery.data.value?.blocks?.find((b) => b.id === blockId)?.skipped_exercise_ids ?? [];
        const skippedExerciseIds = skipped ? [...new Set([...current, exerciseId])] : current.filter((id) => id !== exerciseId);
        blockSkipMutation.mutate({ date: currentDate(), blockId, skippedExerciseIds, at: new Date().toISOString() });
    };

    const settleBlocks = (settle: readonly BlockSettle[]): void => {
        const at = new Date().toISOString();
        for (const s of settle) {
            if (s.skipped || s.skipExerciseIds) {
                blockSkipMutation.mutate({
                    date: currentDate(),
                    blockId: s.blockId,
                    ...(s.skipped ? { skipped: true } : {}),
                    ...(s.skipExerciseIds ? { skippedExerciseIds: s.skipExerciseIds } : {}),
                    at,
                });
            }
            if (s.done) blockDoneMutation.mutate({ date: currentDate(), blockId: s.blockId, done: true, at });
        }
    };

    const setBlockMobility = (blockId: number, checked: string[]): void => {
        blockMobilityMutation.mutate({ date: currentDate(), blockId, checked });
    };

    const saveBlockCardio = (blockId: number, minutes: number, notes?: string): void => {
        blockCardioMutation.mutate({ date: currentDate(), blockId, minutes, notes });
    };

    const addBlock = async (type: BlockType): Promise<number | null> => {
        try {
            return (await addBlockMutation.mutateAsync({ date: currentDate(), type })).id;
        } catch {
            return null;
        }
    };

    const setBlockMobilityItems = (blockId: number, items: string[]): void => {
        blockMobilityItemsMutation.mutate({ date: currentDate(), blockId, items });
    };

    return {
        log,
        blocks,
        data,
        pending,
        error,
        refetch: () => workoutLogsQuery.refetch(),
        addExerciseToBlock,
        removeExerciseFromBlock,
        setBlockDone,
        setBlockSkipped,
        setExerciseSkipped,
        settleBlocks,
        setBlockMobility,
        saveBlockCardio,
        addBlock,
        addingBlock: computed(() => addBlockMutation.isPending.value),
        setBlockMobilityItems,
    };
}
