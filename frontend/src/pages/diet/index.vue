<script setup lang="ts">
import { computed } from "vue";
import { useRoute } from "vue-router";
import DietDayView from "./components/DietDayView.vue";
import { CREATE_TYPE } from "~/pages/diet/logmeal/logmealMode";
import { parseDietDayOffsetQuery, withDietDayOffsetQuery } from "~/utils/dateUtil";
import { dietDayOptions, useAdjacentDayPrefetch } from "~/api/prefetchDays";
import { Page, type PageLink } from "~/shared/ui";

const route = useRoute();
const isDietHome = computed(() => route.name === "diet");

const dateOffset = computed(() => parseDietDayOffsetQuery(route.query.offset));
useAdjacentDayPrefetch(dateOffset, dietDayOptions, isDietHome);

// Logging (meal, quick log, water) lives on the page itself; the title bar is for planning.
const dietNavLinks = computed<PageLink[]>(() => [
    { name: "Plan meals", to: { name: "diet-edit-planned", query: { offset: String(dateOffset.value) } } },
    { name: "Targets", to: { name: "diet-targets" } },
    {
        name: "New saved meal",
        to: { name: "diet-log", query: withDietDayOffsetQuery(dateOffset.value, { type: CREATE_TYPE }) },
    },
]);
</script>

<template>
    <Page v-if="isDietHome" title="Diet" :links="dietNavLinks">
        <DietDayView :date-offset="dateOffset" />
    </Page>
    <router-view v-else />
</template>
