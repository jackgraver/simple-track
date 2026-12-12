import { computed } from "vue";
import { activePhase, useLiftGoals, usePhases } from "~/api/progress/queries";

/** True once phases and goals have loaded and there is neither an active phase nor a goal lift. */
export function useSetupNeeded() {
    const phases = usePhases();
    const goals = useLiftGoals();
    const isPending = computed(() => phases.isPending.value || goals.isPending.value);
    const isError = computed(() => phases.isError.value || goals.isError.value);
    const needed = computed(
        () => !isPending.value && !isError.value && activePhase(phases.data.value) == null && (goals.data.value ?? []).length === 0,
    );
    return {
        isPending,
        isError,
        error: computed(() => phases.error.value ?? goals.error.value),
        needed,
        refetch: () => Promise.all([phases.refetch(), goals.refetch()]),
    };
}
