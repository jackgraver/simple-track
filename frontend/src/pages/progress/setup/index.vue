<script setup lang="ts">
import { ref, watch } from "vue";
import { ErrorState, Page, Skeleton, useDelayedFlag } from "~/shared/ui";
import GoalsSection from "./GoalsSection.vue";
import HabitTargetsSection from "./HabitTargetsSection.vue";
import MacroRangesSection from "./MacroRangesSection.vue";
import PhaseSection from "./PhaseSection.vue";
import SetupFlow from "./SetupFlow.vue";
import WeekSettingsSection from "./WeekSettingsSection.vue";
import { useSetupNeeded } from "./useSetupNeeded";

const setup = useSetupNeeded();
const showSkeleton = useDelayedFlag(setup.isPending);

// The flow creates the data that made it show, so latch it open until the user finishes it.
const inFlow = ref(false);
const decided = ref(false);
watch(
    () => [setup.isPending.value, setup.isError.value],
    () => {
        if (decided.value || setup.isPending.value || setup.isError.value) return;
        decided.value = true;
        inFlow.value = setup.needed.value;
    },
    { immediate: true },
);
</script>

<template>
    <Page title="Progress setup" :links="[{ name: 'History', to: '/progress/history' }]" class="max-w-3xl pb-above-tabbar lg:pb-10">
        <ErrorState v-if="setup.isError.value" title="Couldn't load your setup" :error="setup.error.value" @retry="setup.refetch()" />
        <template v-else-if="!decided">
            <Skeleton v-if="showSkeleton" shape="block" height="20rem" />
        </template>
        <SetupFlow v-else-if="inFlow" @done="inFlow = false" />
        <template v-else>
            <PhaseSection />
            <GoalsSection />
            <HabitTargetsSection />
            <MacroRangesSection />
            <WeekSettingsSection />
        </template>
    </Page>
</template>
