<script setup lang="ts">
import { computed } from "vue";
import { useRoute, useRouter } from "vue-router";
import { MEDIA_TYPES, type MediaType } from "~/api/media/types";
import { useShareAccess } from "~/composables/sharing/owners";
import { useMediaStats } from "~/api/media/queries";
import { Page, SegmentedControl, Select } from "~/shared/ui";
import { MEDIA_TYPE_LABELS } from "../labels";
import CompareView from "./CompareView.vue";
import HistoryView from "./HistoryView.vue";
import PlaceOverlay from "../place/PlaceOverlay.vue";
import { usePlacePrompt } from "../place/usePlacePrompt";
import RankingView from "./RankingView.vue";

type View = "compare" | "ranking" | "history";
const VIEWS: { label: string; value: View }[] = [
    { label: "Ranking", value: "ranking" },
    { label: "Compare", value: "compare" },
    { label: "History", value: "history" },
];

const access = useShareAccess();
const canWrite = computed(() => access.can("media"));
const views = computed(() => VIEWS.filter((v) => canWrite.value || v.value !== "compare"));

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
    get: () => views.value.find((v) => v.value === route.query.view)?.value ?? "ranking",
    set: (v) => void router.replace({ query: { ...route.query, view: v } }),
});
const place = usePlacePrompt();
const typeOptions = MEDIA_TYPES.map((t) => ({ label: MEDIA_TYPE_LABELS[t], value: t }));
</script>

<template>
    <Page title="Ranking" class="max-w-3xl">
        <template #meta>What you've finished, ranked by which you preferred. {{ canWrite ? "Each new finish asks where it fits." : "" }}</template>

        <div class="flex flex-col gap-2 lg:flex-row lg:items-center lg:justify-between">
            <SegmentedControl v-model="view" :options="views" label="View" />
            <Select v-model="type" :options="typeOptions" aria-label="Type" class="lg:w-48" />
        </div>

        <CompareView v-if="view === 'compare'" :key="type" :type @show-ranking="view = 'ranking'" />
        <RankingView v-else-if="view === 'ranking'" :type :can-write @compare="view = 'compare'" @place="(id) => place.open(id)" />
        <HistoryView v-else :type :can-write @compare="view = 'compare'" />
        <PlaceOverlay v-if="canWrite" />
    </Page>
</template>
