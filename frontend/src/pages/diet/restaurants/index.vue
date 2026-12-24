<script setup lang="ts">
import { computed, ref, watch } from "vue";
import { onBeforeRouteLeave, useRoute, useRouter } from "vue-router";
import { useReorderWantToTry, useUpdateRestaurant } from "~/api/restaurants/mutations";
import { useRestaurants } from "~/api/restaurants/queries";
import type { Restaurant, RestaurantStatus } from "~/api/restaurants/types";
import { ArrowDown, ArrowDownToLine, ArrowUp, ArrowUpToLine, Check, Ellipsis, Plus, Utensils } from "lucide-vue-next";
import {
    Button,
    Card,
    EmptyState,
    ErrorState,
    IconButton,
    Menu,
    type MenuItem,
    Page,
    SegmentedControl,
    SkeletonList,
    Sortable,
    SortableItem,
    useDelayedFlag,
    useIsDesktop,
} from "~/shared/ui";
import AddRestaurantDialog from "./AddRestaurantDialog.vue";
import RestaurantCard from "./RestaurantCard.vue";
import { loadTab, saveTab } from "./domain/lastTab";

const isDesktop = useIsDesktop();
const { data, isPending, isError, error, refetch } = useRestaurants();
const showSkeleton = useDelayedFlag(isPending);
const reorder = useReorderWantToTry();
const update = useUpdateRestaurant();

const route = useRoute();
const router = useRouter();
const tab = computed<RestaurantStatus>({
    get: () => (route.query.tab === "want_to_try" || route.query.tab === "tried" ? route.query.tab : loadTab()),
    set: (v) => void router.replace({ query: { ...route.query, tab: v } }),
});
watch(tab, saveTab, { immediate: true });
// The time limit counts from leaving the list, not from picking the tab.
onBeforeRouteLeave(() => saveTab(tab.value));
const adding = ref(false);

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

// Dragging is pointer only, so the menu is the keyboard's way to reorder.
function cardMenu(index: number): MenuItem[] {
    const last = wantToTry.value.length - 1;
    return [
        { key: "tried", label: "Mark tried", icon: Check },
        { key: "top", label: "Move to top", icon: ArrowUpToLine, disabled: index === 0 },
        { key: "up", label: "Move up", icon: ArrowUp, disabled: index === 0 },
        { key: "down", label: "Move down", icon: ArrowDown, disabled: index === last },
        { key: "bottom", label: "Move to bottom", icon: ArrowDownToLine, disabled: index === last },
    ];
}

function onCardMenu(key: string, r: Restaurant, index: number) {
    if (key === "tried") return update.mutate({ id: r.ID, payload: { status: "tried" } });
    const to = { top: 0, up: index - 1, down: index + 1, bottom: wantToTry.value.length - 1 }[key];
    if (to !== undefined) move(index, to);
}

const GRID = "grid grid-cols-2 gap-4 sm:grid-cols-3 lg:grid-cols-4 lg:gap-5";
</script>

<template>
    <Page title="Restaurants" class="max-w-5xl pb-10">
        <template v-if="isDesktop" #actions>
            <Button variant="primary" @click="adding = true">
                <template #icon-left><Plus class="size-4" /></template>
                Add restaurant
            </Button>
        </template>

        <SegmentedControl v-model="tab" :options="tabOptions" label="Show" />

        <Card v-if="isError || showSkeleton || (!isPending && !shown.length)" padding="none">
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
        </Card>
        <div v-else-if="tab === 'tried'" :class="GRID">
            <RestaurantCard v-for="r in tried" :key="r.ID" :restaurant="r" />
        </div>
        <Sortable v-else @reorder="move">
            <div :class="GRID">
                <SortableItem v-for="(r, index) in wantToTry" v-slot="{ dragging }" :id="r.ID" :key="r.ID" :index variant="plain">
                    <RestaurantCard :restaurant="r" :rank="index + 1" :lifted="dragging">
                        <template #actions>
                            <Menu :items="cardMenu(index)" @select="onCardMenu($event, r, index)">
                                <IconButton :label="`Options for ${r.name}`" size="sm" variant="secondary"><Ellipsis /></IconButton>
                            </Menu>
                        </template>
                    </RestaurantCard>
                </SortableItem>
            </div>
        </Sortable>

        <Button v-if="!isDesktop" variant="primary" size="lg" block @click="adding = true">
            <template #icon-left><Plus class="size-4" /></template>
            Add restaurant
        </Button>

        <AddRestaurantDialog v-model:open="adding" :status="tab" />
    </Page>
</template>
