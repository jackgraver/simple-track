import { ref, watch, type Ref } from "vue";

/**
 * A text field prefilled with the selected day's saved value. Picking another day loads its value. When
 * the saved value changes under the same day (a late load, a refetch, a rollback), typed text stays.
 */
export function usePrefilledInput(day: Readonly<Ref<number>>, saved: Readonly<Ref<string>>): Ref<string> {
    const input = ref(saved.value);
    watch([day, saved], ([newDay, newSaved], [oldDay, oldSaved]) => {
        if (newDay !== oldDay || input.value === oldSaved) input.value = newSaved;
    });
    return input;
}
