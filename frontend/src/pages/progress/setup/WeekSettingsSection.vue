<script setup lang="ts">
import { computed, ref, watch } from "vue";
import { useProgressSettings } from "~/api/progress/queries";
import { useSaveProgressSettings } from "~/api/progress/mutations";
import { Button, Card, ErrorState, Field, Select, Skeleton, Section, useDelayedFlag, useSavedFlash } from "~/shared/ui";
import {
    WEEKDAY_OPTIONS,
    browserTimezone,
    suggestTimezone,
    timezoneOptions,
    validateTimezone,
    weekRangeLabel,
} from "./domain/setup";

const emit = defineEmits<{ saved: [] }>();

const settings = useProgressSettings();
const showSkeleton = useDelayedFlag(settings.isPending);
const save = useSaveProgressSettings();
const saved = useSavedFlash();

const weekStart = ref<number | "">(1);
const timezone = ref("UTC");
const fromBrowser = ref(false);

watch(
    () => settings.data.value,
    (s) => {
        if (!s) return;
        weekStart.value = s.week_starts_on;
        const suggestion = suggestTimezone(s.timezone, s.saved, browserTimezone());
        timezone.value = suggestion.timezone;
        fromBrowser.value = suggestion.fromBrowser;
    },
    { immediate: true },
);

const zones = computed(() => timezoneOptions(timezone.value));
const error = computed(() => validateTimezone(timezone.value));
const startNumber = computed(() => (weekStart.value === "" ? 1 : weekStart.value));

function submit() {
    if (error.value) return;
    save.mutate(
        { week_starts_on: startNumber.value, timezone: timezone.value },
        {
            onSuccess: () => {
                fromBrowser.value = false;
                saved.flash("Week settings saved");
                emit("saved");
            },
        },
    );
}
</script>

<template>
    <Section title="Week settings">
        <ErrorState v-if="settings.isError.value" title="Couldn't load settings" :error="settings.error.value" @retry="settings.refetch()" />
        <template v-else-if="settings.isPending.value">
            <Skeleton v-if="showSkeleton" shape="block" height="12rem" />
        </template>
        <Card v-else>
            <form class="flex flex-col gap-4" novalidate @submit.prevent="submit">
                <div class="grid grid-cols-1 gap-4 lg:grid-cols-2">
                    <Field label="Week starts on" :hint="`Your week runs ${weekRangeLabel(startNumber)}.`">
                        <Select v-model="weekStart" :options="WEEKDAY_OPTIONS" />
                    </Field>
                    <Field
                        label="Timezone"
                        :error="error"
                        :hint="fromBrowser ? 'Filled in from your browser. Save to keep it.' : 'A new day starts at 4 a.m. in this zone.'"
                    >
                        <Select v-model="timezone" :options="zones" />
                    </Field>
                </div>
                <div class="flex lg:justify-end">
                    <Button
                        type="submit"
                        variant="primary"
                        size="lg"
                        class="max-lg:w-full"
                        :loading="save.isPending.value"
                        :done="saved.isSaved()"
                        done-label="Settings saved"
                        :disabled="!!error"
                    >
                        Save settings
                    </Button>
                </div>
            </form>
        </Card>
    </Section>
</template>
