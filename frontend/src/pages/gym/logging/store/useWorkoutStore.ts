import type { Exercise, LoggedExercise } from "~/types/workout";
import { useWorkoutLogsPrevious } from "~/api/workout/queries";
import {
    useAddExerciseToLogBlock,
    useAddLogBlock,
    useDeleteLogBlock,
    useSetLogBlockMobilityItems,
    useRemoveExerciseFromLogBlock,
    useSetLogBlockDone,
    useSetLogBlockMobility,
    useUpsertLogBlockCardio,
} from "~/api/workout/blockQueries";
import type { BlockType, LogBlock } from "~/api/workout/api";
import { userKey } from "~/utils/userStorage";
import { useWebStorageJsonSync } from "~/composables/useWebStorageJsonSync";
import { sortExerciseGroupsByLogOrder } from "./sortExerciseGroupsByLogOrder";
import { computed, ref, toValue, watch, type MaybeRefOrGetter } from "vue";
import { offsetToDate } from "~/api/workout/dates";
import type { SetRow } from "~/api/workout/setsCache";
import { exerciseIdOf } from "../domain/blocks";

const HIDDEN_EXERCISES_STORAGE_PREFIX = "workout:hidden-block-exercises:";

type HiddenExercisesSnapshot = { keys: string[] };

const hiddenKey = (blockId: number, exerciseId: number) => `${blockId}:${exerciseId}`;

export type ExerciseGroup = {
    planned?: Exercise;
    logged?: LoggedExercise;
    previous?: LoggedExercise;
    max?: LoggedExercise;
};

/** A set row with its derived save state (cache + pending/failed mutations, see `deriveSetRows`). */
export type LoggedSetWithStatus = SetRow;

export function useWorkoutStore(offset: MaybeRefOrGetter<number> = 0) {
    const workoutLogsQuery = useWorkoutLogsPrevious(offset);
    /** The day a write targets, fixed when the action starts (not when it settles). */
    const currentDate = () => offsetToDate(toValue(offset));

    const addExerciseMutation = useAddExerciseToLogBlock();
    const removeExerciseMutation = useRemoveExerciseFromLogBlock();
    const blockDoneMutation = useSetLogBlockDone();
    const blockMobilityMutation = useSetLogBlockMobility();
    const blockCardioMutation = useUpsertLogBlockCardio();
    const addBlockMutation = useAddLogBlock();
    const deleteBlockMutation = useDeleteLogBlock();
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

    const blocks = computed<LogBlock[]>(() =>
        (workoutLogsQuery.data.value?.blocks ?? []).map((b) => {
            if (b.type !== "lifts") return b;
            const exercises = sortExerciseGroupsByLogOrder(b.exercises ?? []).filter((g) => {
                const id = exerciseIdOf(g);
                return id == null || !hidden.value.has(hiddenKey(b.id, id));
            });
            return { ...b, exercises };
        }),
    );

    /** Every lift of the day, block by block. */
    const log = computed<ExerciseGroup[]>(() => blocks.value.flatMap((b) => b.exercises ?? []));

    const data = computed(() => workoutLogsQuery.data.value);
    const pending = computed(() => workoutLogsQuery.isPending.value);
    const error = computed(() => workoutLogsQuery.error.value);

    // All of these update the cache at once and report failures themselves (rollback + Retry toast).
    const addExerciseToBlock = (blockId: number, exerciseId: number, exercise?: Exercise): void => {
        setHidden(blockId, exerciseId, false);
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

    const removeBlock = (blockId: number): void => {
        deleteBlockMutation.mutate({ date: currentDate(), blockId });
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
        setBlockMobility,
        saveBlockCardio,
        addBlock,
        addingBlock: computed(() => addBlockMutation.isPending.value),
        removeBlock,
        setBlockMobilityItems,
    };
}
