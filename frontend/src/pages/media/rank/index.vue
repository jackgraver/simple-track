<script setup lang="ts">
import { computed } from "vue";
import { useRoute, useRouter } from "vue-router";
import { MEDIA_TYPES, type MediaType } from "~/api/media/types";
import { useMediaStats } from "~/api/media/queries";
import { Button, Page, SegmentedControl, Select } from "~/shared/ui";
import { MEDIA_TYPE_LABELS } from "../labels";
import CompareView from "./CompareView.vue";
import HistoryView from "./HistoryView.vue";
import PlaceView from "./PlaceView.vue";
import RankingView from "./RankingView.vue";

type View = "compare" | "ranking" | "history";
const VIEWS: { label: string; value: View }[] = [
    { label: "Compare", value: "compare" },
    { label: "Ranking", value: "ranking" },
    { label: "History", value: "history" },
];

const route = useRoute();
const router = useRouter();
const stats = useMediaStats();

const isType = (v: unknown): v is MediaType => MEDIA_TYPES.includes(v as MediaType);
const busiestType = computed<MediaType>(() => {
    const byType = stats.data.value?.by_type ?? {};
    return [...MEDIA_TYPES].sort((a, b) => (byType[b] ?? 0) - (byType[a] ?? 0))[0] ?? "movie";
});
const type = computed<MediaType>({
    get: () => (isType(route.query.type) ? route.query.type : busiestType.value),
    set: (t) => void router.replace({ query: { ...route.query, type: t } }),
});
const view = computed<View>({
    get: () => VIEWS.find((v) => v.value === route.query.view)?.value ?? "compare",
    set: (v) => void router.replace({ query: { ...route.query, view: v } }),
});
const placeId = computed(() => {
    const id = Number(route.query.place);
    return Number.isInteger(id) && id > 0 ? id : null;
});
function place(id: number) {
    void router.push({ query: { ...route.query, place: String(id) } });
}
function leavePlacing() {
    const { place: _, ...rest } = route.query;
    void router.replace({ query: { ...rest, view: "ranking" } });
}
const typeOptions = MEDIA_TYPES.map((t) => ({ label: MEDIA_TYPE_LABELS[t], value: t }));
</script>

<template>
    <Page v-if="placeId" title="Place in ranking" class="max-w-3xl">
        <template #meta>A few quick picks find where it fits among the ones you've already ranked.</template>
        <template #actions><Button variant="ghost" @click="leavePlacing">Done</Button></template>
        <PlaceView :key="placeId" :id="placeId" @place="place" @show-ranking="leavePlacing" />
    </Page>
    <Page v-else title="Rank" class="max-w-3xl">
        <template #meta>Pick between two things you've finished; your answers build the ranking.</template>

        <div class="flex flex-col gap-2 lg:flex-row lg:items-center lg:justify-between">
            <SegmentedControl v-model="view" :options="VIEWS" label="View" />
            <Select v-model="type" :options="typeOptions" aria-label="Type" class="lg:w-48" />
        </div>

        <CompareView v-if="view === 'compare'" :key="type" :type @show-ranking="view = 'ranking'" />
        <RankingView v-else-if="view === 'ranking'" :type @compare="view = 'compare'" @place="place" />
        <HistoryView v-else :type @compare="view = 'compare'" />
    </Page>
</template>
