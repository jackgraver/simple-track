<script setup lang="ts">
import { computed, ref } from "vue";
import { useRoute, useRouter } from "vue-router";
import { useReorderWantToTry, useUpdateRestaurant } from "~/api/restaurants/mutations";
import { useRestaurants } from "~/api/restaurants/queries";
import type { Restaurant, RestaurantStatus } from "~/api/restaurants/types";
import { Plus, Utensils } from "lucide-vue-next";
import {
    Button,
    Card,
    EmptyState,
    ErrorState,
    List,
    ListRow,
    Page,
    ReorderList,
    SegmentedControl,
    SkeletonList,
    useDelayedFlag,
    useIsDesktop,
} from "~/shared/ui";
import AddRestaurantDialog from "./AddRestaurantDialog.vue";
import StarRating from "./StarRating.vue";
import { halfStar, placeLine, ratingNumber, ratingSource } from "./domain/rating";

const isDesktop = useIsDesktop();
const { data, isPending, isError, error, refetch } = useRestaurants();
const showSkeleton = useDelayedFlag(isPending);
const reorder = useReorderWantToTry();
const update = useUpdateRestaurant();

const route = useRoute();
const router = useRouter();
const tab = computed<RestaurantStatus>({
    get: () => (route.query.tab === "want_to_try" ? "want_to_try" : "tried"),
    set: (v) => void router.replace({ query: { ...route.query, tab: v === "tried" ? undefined : v } }),
});
const adding = ref(false);
const openId = ref<number | null>(null);

const tried = computed(() =>
    (data.value ?? [])
        .filter((r) => r.status === "tried")
        .sort((a, b) => (b.rating ?? -1) - (a.rating ?? -1) || a.name.localeCompare(b.name)),
);
const wantToTry = computed(() =>
    (data.value ?? []).filter((r) => r.status === "want_to_try").sort((a, b) => (a.priority ?? Infinity) - (b.priority ?? Infinity) || a.ID - b.ID),
);
const tabOptions = computed(() => [
    { label: `Tried · ${tried.value.length}`, value: "tried" as const },
    { label: `Want to try · ${wantToTry.value.length}`, value: "want_to_try" as const },
]);
const shown = computed(() => (tab.value === "tried" ? tried.value : wantToTry.value));

function move(from: number, to: number) {
    const ids = wantToTry.value.map((r) => r.ID);
    const [moved] = ids.splice(from, 1);
    if (moved === undefined) return;
    ids.splice(to, 0, moved);
    reorder.mutate(ids);
}

function markTried(r: Restaurant) {
    update.mutate({ id: r.ID, payload: { status: "tried" } });
}

const detailTo = (r: Restaurant) => `/diet/restaurants/${r.ID}`;
</script>

<template>
    <Page title="Restaurants" class="max-w-3xl pb-10">
        <template v-if="isDesktop" #actions>
            <Button variant="primary" @click="adding = true">
                <template #icon-left><Plus class="size-4" /></template>
                Add restaurant
            </Button>
        </template>

        <SegmentedControl v-model="tab" :options="tabOptions" label="Show" />

        <Card padding="none">
            <ErrorState v-if="isError" :error="error" title="Couldn't load restaurants" @retry="refetch()" />
            <SkeletonList v-else-if="showSkeleton" :rows="4" :leading="false" />
            <EmptyState
                v-else-if="!isPending && !shown.length && tab === 'tried'"
                :icon="Utensils"
                title="No restaurants tried yet"
                description="Add a place you've been and rate what you had there."
            >
                <template #action><Button variant="secondary" @click="adding = true">Add restaurant</Button></template>
            </EmptyState>
            <EmptyState
                v-else-if="!isPending && !shown.length"
                :icon="Utensils"
                title="Nothing on the list"
                description="Keep places you want to try here, in the order you want to go."
            >
                <template #action><Button variant="secondary" @click="adding = true">Add restaurant</Button></template>
            </EmptyState>
            <List v-else-if="tab === 'tried'">
                <ListRow v-for="r in tried" :key="r.ID" :to="detailTo(r)">
                    {{ r.name }}
                    <template v-if="placeLine(r)" #subtitle>{{ placeLine(r) }}</template>
                    <template #trailing>
                        <span class="flex flex-col items-end gap-0.5">
                            <span v-if="r.rating != null" class="flex items-center gap-1.5">
                                <StarRating readonly size="sm" :model-value="halfStar(r.rating)" :label="`Rated ${ratingNumber(r.rating)} of 5`" />
                                <span class="text-sm text-fg tabular-nums">{{ ratingNumber(r.rating) }}</span>
                            </span>
                            <span class="text-xs text-fg-muted">{{ ratingSource(r) }}</span>
                        </span>
                    </template>
                </ListRow>
            </List>
            <ReorderList
                v-else
                v-model:open="openId"
                numbered
                :items="wantToTry"
                :item-key="(r) => r.ID"
                :item-label="(r) => r.name"
                :pending="(r) => update.isPending.value && update.variables.value?.id === r.ID"
                @reorder="move"
            >
                <template #default="{ item: r }">{{ r.name }}</template>
                <template #trailing="{ item: r }">
                    <span class="truncate text-sm text-fg-muted max-lg:hidden">{{ placeLine(r) }}</span>
                </template>
                <template #panel="{ item: r }">
                    <div class="flex flex-col gap-1 text-sm">
                        <p v-if="placeLine(r)" class="m-0 text-fg-muted">{{ placeLine(r) }}</p>
                        <p v-if="r.notes" class="m-0 whitespace-pre-line">{{ r.notes }}</p>
                    </div>
                </template>
                <template #actions="{ item: r }">
                    <Button variant="secondary" :to="detailTo(r)">Open</Button>
                    <Button variant="secondary" @click="markTried(r)">Mark tried</Button>
                </template>
            </ReorderList>
        </Card>

        <Button v-if="!isDesktop" variant="primary" size="lg" block @click="adding = true">
            <template #icon-left><Plus class="size-4" /></template>
            Add restaurant
        </Button>

        <AddRestaurantDialog v-model:open="adding" :status="tab" />
    </Page>
</template>
