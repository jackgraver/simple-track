<script setup lang="ts">
import { computed, ref, watch } from "vue";
import { useSaveMacroRanges } from "~/api/progress/mutations";
import { useProgressSettings } from "~/api/progress/queries";
import type { MacroRanges } from "~/api/progress/types";
import { Button, Card, ErrorState, Field, NumberField, Section, Skeleton, useDelayedFlag, useSavedFlash } from "~/shared/ui";
import { MAX_RANGE_GRAMS, hasErrors, macroRangesEqual, macroRangesOf, validateMacroRanges } from "./domain/setup";

const settings = useProgressSettings();
const showSkeleton = useDelayedFlag(settings.isPending);
const save = useSaveMacroRanges();

const saved = computed(() => macroRangesOf(settings.data.value));
const savedFlash = useSavedFlash();
const draft = ref<MacroRanges>({ ...saved.value });
watch(saved, (now, before) => {
    if (!macroRangesEqual(now, before)) draft.value = { ...now };
});

const errors = computed(() => validateMacroRanges(draft.value));
const dirty = computed(() => !macroRangesEqual(draft.value, saved.value));
const needsWeekSettings = computed(() => settings.data.value?.saved === false);
const canSave = computed(() => dirty.value && !hasErrors(errors.value) && !needsWeekSettings.value);

function submit() {
    if (!canSave.value) return;
    save.mutate({ ...draft.value }, { onSuccess: () => savedFlash.flash("Macro ranges saved") });
}
</script>

<template>
    <Section title="Macro ranges">
        <ErrorState v-if="settings.isError.value" title="Couldn't load your ranges" :error="settings.error.value" @retry="settings.refetch()" />
        <template v-else-if="settings.isPending.value">
            <Skeleton v-if="showSkeleton" shape="block" height="16rem" />
        </template>
        <Card v-else>
            <form class="flex flex-col gap-4" novalidate @submit.prevent="submit">
                <p class="m-0 text-sm text-fg-muted">
                    When you cut or add calories from the dashboard, carbs take the change. Once they reach 50 g, fat comes down to its
                    minimum, then protein to its own. Without a minimum, a macro isn't lowered. Leave all four empty to split changes
                    between carbs and fat.
                </p>
                <div class="grid grid-cols-1 gap-4 lg:grid-cols-2">
                    <Field label="Protein minimum" :error="errors.protein">
                        <NumberField v-model="draft.protein_min_g" label="protein minimum" :step="5" :step-snapping="false" :min="0" :max="MAX_RANGE_GRAMS" :decimals="0" unit="g" />
                    </Field>
                    <Field label="Protein maximum">
                        <NumberField v-model="draft.protein_max_g" label="protein maximum" :step="5" :step-snapping="false" :min="0" :max="MAX_RANGE_GRAMS" :decimals="0" unit="g" />
                    </Field>
                    <Field label="Fat minimum" :error="errors.fat">
                        <NumberField v-model="draft.fat_min_g" label="fat minimum" :step="5" :step-snapping="false" :min="0" :max="MAX_RANGE_GRAMS" :decimals="0" unit="g" />
                    </Field>
                    <Field label="Fat maximum">
                        <NumberField v-model="draft.fat_max_g" label="fat maximum" :step="5" :step-snapping="false" :min="0" :max="MAX_RANGE_GRAMS" :decimals="0" unit="g" />
                    </Field>
                </div>
                <p v-if="needsWeekSettings" class="m-0 text-sm text-fg-muted">Save your week settings below first.</p>
                <div class="flex lg:justify-end">
                    <Button type="submit" variant="primary" size="lg" class="max-lg:w-full" :loading="save.isPending.value" :done="savedFlash.isSaved()" done-label="Ranges saved" :disabled="!canSave && !savedFlash.isSaved()">
                        Save ranges
                    </Button>
                </div>
            </form>
        </Card>
    </Section>
</template>
