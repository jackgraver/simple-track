<script setup lang="ts">
import { computed } from "vue";
import { useRoute } from "vue-router";
import { parseDietDayOffsetQuery } from "~/utils/dateUtil";
import { gymDayOptions, useAdjacentDayPrefetch } from "~/api/prefetchDays";
import { Page, type PageLink } from "~/shared/ui";
import GymHome from "./home/GymHome.vue";

const route = useRoute();
const isGymHome = computed(() => route.name === "gym");
const dayOffset = computed(() => parseDietDayOffsetQuery(route.query.offset));

useAdjacentDayPrefetch(dayOffset, gymDayOptions, isGymHome);

const gymLinks: PageLink[] = [
    { name: "Schedule", to: { name: "gym-plans" } },
    { name: "Progression", to: { name: "progression" } },
];
</script>

<template>
    <Page v-if="isGymHome" title="Gym" :links="gymLinks">
        <GymHome :offset="dayOffset" />
    </Page>
    <div v-else class="flex w-full flex-col gap-6">
        <router-view />
    </div>
</template>
