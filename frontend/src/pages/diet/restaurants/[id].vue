<script setup lang="ts">
import { computed, ref } from "vue";
import { useRoute, useRouter } from "vue-router";
import { httpStatus } from "~/api/httpError";
import { useAddDish, useDeleteDish, useDeleteRestaurant, useSetCover, useUpdateDish, useUpdateRestaurant } from "~/api/restaurants/mutations";
import { coverUrl } from "~/api/restaurants/cover";
import { useRestaurant } from "~/api/restaurants/queries";
import type { Dish } from "~/api/restaurants/types";
import { dialogManager } from "~/composables/dialog/useDialog";
import { ArrowLeft, Bookmark, Check, Ellipsis, Pencil, Trash2 } from "lucide-vue-next";
import {
    Button,
    Card,
    EmptyState,
    ErrorState,
    Field,
    IconButton,
    Input,
    List,
    ListRow,
    Menu,
    type MenuItem,
    Page,
    Reveal,
    Section,
    Skeleton,
    SkeletonList,
    Textarea,
    useDelayedFlag,
} from "~/shared/ui";
import RestaurantCover from "./RestaurantCover.vue";
import RatingRow from "./RatingRow.vue";
import StarRating from "./StarRating.vue";
import WebsiteCoverField from "./WebsiteCoverField.vue";
import { parsePrice, priceLabel } from "./domain/price";
import { placeLine, siteLabel } from "./domain/rating";

const route = useRoute();
const router = useRouter();
const id = computed(() => Number(route.params.id));
const { data: restaurant, isPending, isPlaceholderData, isError, error, refetch } = useRestaurant(id);
const showSkeleton = useDelayedFlag(isPending);
const dishesLoading = useDelayedFlag(isPlaceholderData);
const notFound = computed(() => isError.value && httpStatus(error.value) === 404);

const listTo = computed(() => ({ name: "diet-restaurants", query: restaurant.value?.status === "want_to_try" ? { tab: "want_to_try" } : {} }));

const update = useUpdateRestaurant();
const setCover = useSetCover();
const remove = useDeleteRestaurant();
const addDish = useAddDish();
const updateDish = useUpdateDish();
const deleteDish = useDeleteDish();

const override = computed<number | null>({
    get: () => restaurant.value?.rating_override ?? null,
    // Rating a place means you've been, like adding a dish does (the server handles that one).
    set: (v) => update.mutate({ id: id.value, payload: { rating_override: v, ...(v != null && { status: "tried" }) } }),
});

const editing = ref(false);
const form = ref({ name: "", cuisine: "", location: "", website: "", notes: "" });
/** The cover picked while editing: a URL, "" for none, null for no change. */
const coverPick = ref<string | null>(null);
const formTried = ref(false);

function startEdit() {
    const r = restaurant.value;
    if (!r) return;
    form.value = { name: r.name, cuisine: r.cuisine, location: r.location, website: r.website, notes: r.notes };
    coverPick.value = null;
    formTried.value = false;
    editing.value = true;
}

async function saveEdit() {
    formTried.value = true;
    if (!form.value.name.trim()) return;
    try {
        await update.mutateAsync({ id: id.value, payload: { ...form.value } });
        if (coverPick.value !== null) await setCover.mutateAsync({ id: id.value, url: coverPick.value || null });
        editing.value = false;
    } catch {
        // Toasted by the mutation; the form keeps its input.
    }
}

const menuItems = computed<MenuItem[]>(() => [
    { key: "edit", label: "Edit details", icon: Pencil },
    restaurant.value?.status === "tried"
        ? { key: "want_to_try", label: "Move to Want to try", icon: Bookmark }
        : { key: "tried", label: "Mark tried", icon: Check },
    { key: "delete", label: "Delete restaurant", icon: Trash2, tone: "danger" },
]);

async function onMenu(key: string) {
    if (key === "edit") return startEdit();
    if (key === "tried" || key === "want_to_try") return update.mutate({ id: id.value, payload: { status: key } });
    const ok = await dialogManager.confirm({
        title: "Delete restaurant?",
        tone: "danger",
        message: "Its dishes and ratings go with it.",
        confirmText: "Delete",
        cancelText: "Cancel",
    });
    if (!ok) return;
    try {
        await remove.mutateAsync(id.value);
        void router.replace(listTo.value);
    } catch {
        // Toasted by the mutation.
    }
}

const newDish = ref("");
const DEFAULT_DISH_RATING = 2.5;
const newPrice = ref("");
const newPriceValue = computed(() => parsePrice(newPrice.value));
const newRating = ref<number | null>(DEFAULT_DISH_RATING);

async function submitDish() {
    const name = newDish.value.trim();
    const price = newPriceValue.value;
    if (!name || price === undefined) return;
    try {
        await addDish.mutateAsync({ restaurantId: id.value, payload: { name, price, rating: newRating.value } });
        newDish.value = "";
        newPrice.value = "";
        newRating.value = DEFAULT_DISH_RATING;
    } catch {
        // Toasted by the mutation; the input keeps the dish.
    }
}

const editingDish = ref<number | null>(null);
const dishForm = ref<{ name: string; rating: number | null; price: string; notes: string }>({ name: "", rating: null, price: "", notes: "" });
const dishPrice = computed(() => parsePrice(dishForm.value.price));

function openDish(d: Dish) {
    dishForm.value = { name: d.name, rating: d.rating, price: d.price == null ? "" : String(d.price), notes: d.notes };
    editingDish.value = d.ID;
}

async function saveDish(d: Dish) {
    const price = dishPrice.value;
    if (!dishForm.value.name.trim() || price === undefined) return;
    try {
        await updateDish.mutateAsync({ restaurantId: id.value, dishId: d.ID, payload: { ...dishForm.value, price } });
        editingDish.value = null;
    } catch {
        // Toasted by the mutation.
    }
}

async function removeDish(d: Dish) {
    try {
        await deleteDish.mutateAsync({ restaurantId: id.value, dishId: d.ID });
        editingDish.value = null;
    } catch {
        // Toasted by the mutation.
    }
}
</script>

<template>
    <Page :title="restaurant?.name ?? 'Restaurant'" borderless class="max-w-3xl pb-10">
        <template #heading="{ titleClass }">
            <!-- Below lg the page header already has a back button. -->
            <IconButton label="Back to restaurants" size="sm" class="max-lg:hidden" @click="router.push(listTo)"><ArrowLeft /></IconButton>
            <h1 :class="titleClass">{{ restaurant?.name ?? "Restaurant" }}</h1>
        </template>
        <template v-if="restaurant && placeLine(restaurant)" #meta>{{ placeLine(restaurant) }}</template>
        <template v-if="restaurant" #actions>
            <Menu :items="menuItems" align="end" @select="onMenu">
                <IconButton label="Restaurant options" variant="secondary"><Ellipsis /></IconButton>
            </Menu>
        </template>

        <EmptyState v-if="notFound" title="Restaurant not found" description="It may have been deleted.">
            <template #action><Button variant="secondary" :to="{ name: 'diet-restaurants' }">All restaurants</Button></template>
        </EmptyState>
        <ErrorState v-else-if="isError" :error="error" title="Couldn't load the restaurant" @retry="refetch()" />
        <Skeleton v-else-if="showSkeleton" class="h-40 w-full" />

        <template v-else-if="restaurant">
            <div v-if="restaurant.cover" class="h-48 overflow-hidden rounded-card border border-line lg:h-72">
                <RestaurantCover v-bind="restaurant.cover" :src="coverUrl(restaurant.ID, restaurant.cover)" :cuisine="restaurant.cuisine" />
            </div>
            <Card>
                <Reveal swap>
                    <form v-if="editing" key="form" class="flex flex-col gap-4" novalidate @submit.prevent="saveEdit">
                        <Field label="Name" :error="formTried && !form.name.trim() ? 'Name is required' : undefined">
                            <Input v-model="form.name" autocomplete="off" autocapitalize="words" />
                        </Field>
                        <div class="grid grid-cols-1 gap-4 lg:grid-cols-2">
                            <Field label="Cuisine"><Input v-model="form.cuisine" autocomplete="off" /></Field>
                            <Field label="Location"><Input v-model="form.location" autocomplete="off" /></Field>
                        </div>
                        <WebsiteCoverField v-model:website="form.website" v-model:cover="coverPick" :cuisine="form.cuisine" :has-cover="!!restaurant.cover" />
                        <Field label="Notes"><Textarea v-model="form.notes" :rows="3" /></Field>
                        <div class="flex justify-end gap-2">
                            <Button variant="ghost" @click="editing = false">Cancel</Button>
                            <Button variant="primary" type="submit" :loading="update.isPending.value || setCover.isPending.value">Save</Button>
                        </div>
                    </form>
                    <div v-else key="summary" class="flex flex-col gap-6">
                        <RatingRow v-model="override" :restaurant />
                        <a v-if="restaurant.website" :href="restaurant.website" target="_blank" rel="noopener noreferrer" class="w-fit text-sm">
                            {{ siteLabel(restaurant.website) }}
                        </a>
                        <p v-if="restaurant.notes" class="m-0 text-sm whitespace-pre-line text-fg-muted">{{ restaurant.notes }}</p>
                    </div>
                </Reveal>
            </Card>

            <Section title="Dishes">
                <Card padding="none">
                    <form class="flex flex-col gap-3 border-b border-line p-3 lg:flex-row lg:items-center lg:px-4" novalidate @submit.prevent="submitDish">
                        <Input v-model="newDish" class="flex-1" aria-label="Dish name" placeholder="Add a dish you had" autocomplete="off" enterkeyhint="done" />
                        <div class="flex items-center justify-between gap-3">
                            <StarRating v-model="newRating" size="md" label="New dish rating" />
                            <Input
                                v-model="newPrice"
                                class="w-20 min-w-0"
                                aria-label="Dish price"
                                placeholder="$"
                                inputmode="decimal"
                                autocomplete="off"
                                :aria-invalid="newPriceValue === undefined"
                            />
                            <Button type="submit" :disabled="!newDish.trim() || newPriceValue === undefined" :loading="addDish.isPending.value">Add</Button>
                        </div>
                    </form>
                    <SkeletonList v-if="dishesLoading && restaurant.dish_count > 0" :rows="Math.min(restaurant.dish_count, 4)" :leading="false" />
                    <EmptyState
                        v-else-if="!isPlaceholderData && !restaurant.dishes.length"
                        title="No dishes yet"
                        description="Add what you had and rate it. The restaurant's rating comes from these."
                    />
                    <List v-else-if="restaurant.dishes.length">
                        <template v-for="d in restaurant.dishes" :key="d.ID">
                            <li v-if="editingDish === d.ID" class="flex flex-col gap-3 px-3 py-3 lg:px-4">
                                <Field label="Dish"><Input v-model="dishForm.name" autocomplete="off" /></Field>
                                <Field label="Rating"><StarRating v-model="dishForm.rating" size="md" :label="`${dishForm.name || 'Dish'} rating`" /></Field>
                                <Field label="Price" :error="dishPrice === undefined ? 'Enter an amount like 14.50' : undefined">
                                    <Input v-model="dishForm.price" placeholder="$" inputmode="decimal" autocomplete="off" />
                                </Field>
                                <Field label="Notes"><Textarea v-model="dishForm.notes" :rows="2" /></Field>
                                <div class="flex flex-wrap justify-between gap-2">
                                    <Button variant="danger" :loading="deleteDish.isPending.value" @click="removeDish(d)">
                                        <template #icon-left><Trash2 class="size-4" /></template>
                                        Delete
                                    </Button>
                                    <div class="flex gap-2">
                                        <Button variant="ghost" @click="editingDish = null">Cancel</Button>
                                        <Button variant="primary" :loading="updateDish.isPending.value" @click="saveDish(d)">Save</Button>
                                    </div>
                                </div>
                            </li>
                            <ListRow v-else @click="openDish(d)">
                                {{ d.name }}
                                <template v-if="d.notes" #subtitle>{{ d.notes }}</template>
                                <template #trailing>
                                    <span v-if="d.price != null" class="text-sm text-fg-muted tabular-nums">{{ priceLabel(d.price) }}</span>
                                    <StarRating v-if="d.rating != null" readonly size="sm" :model-value="d.rating" />
                                    <span v-else class="text-xs text-fg-muted">Not rated</span>
                                </template>
                            </ListRow>
                        </template>
                    </List>
                </Card>
            </Section>
        </template>
    </Page>
</template>
