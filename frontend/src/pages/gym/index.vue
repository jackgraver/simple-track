<script setup lang="ts">
import { computed } from "vue";
import { useRoute } from "vue-router";
import { useDayOffset } from "~/composables/useDayOffset";
import { gymDayOptions, useAdjacentDayPrefetch } from "~/api/prefetchDays";
import { useSwitcherShown } from "~/composables/sharing/owners";
import ModuleOwnerSwitcher from "~/shared/sharing/ModuleOwnerSwitcher.vue";
import { Page, type PageLink } from "~/shared/ui";
import GymHome from "./home/GymHome.vue";

const route = useRoute();
const isGymHome = computed(() => route.name === "gym");
const dayOffset = useDayOffset();

useAdjacentDayPrefetch(dayOffset, gymDayOptions, isGymHome);

const switcherShown = useSwitcherShown();

const gymLinks: PageLink[] = [
    { name: "Schedule", to: { name: "gym-plans" } },
    { name: "Progression", to: { name: "progression" } },
];
</script>

<template>
    <Page v-if="isGymHome" title="Gym" :links="gymLinks">
        <template v-if="switcherShown" #actions><ModuleOwnerSwitcher /></template>
        <GymHome :offset="dayOffset" />
    </Page>
    <div v-else class="flex w-full flex-col gap-6">
        <router-view />
    </div>
</template>
