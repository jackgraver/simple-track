<script setup lang="ts">
import { computed, ref, watch } from "vue";
import { useRouter } from "vue-router";
import { useAddDish, useCreateRestaurant, useSetCover } from "~/api/restaurants/mutations";
import { useRestaurants } from "~/api/restaurants/queries";
import type { RestaurantStatus, SiteCover } from "~/api/restaurants/types";
import { ChevronRight, Utensils } from "lucide-vue-next";
import { Button, Collapse, Field, Input, List, ListRow, Overlay, SegmentedControl, Spinner } from "~/shared/ui";
import DishesDialog from "./DishesDialog.vue";
import RestaurantCardFace from "./RestaurantCardFace.vue";
import WebsiteCoverField from "./WebsiteCoverField.vue";
import type { NewDish } from "./domain/dishDraft";
import { derivedRating } from "./domain/rating";

const props = defineProps<{ status: RestaurantStatus }>();
const open = defineModel<boolean>("open", { required: true });

const router = useRouter();
const create = useCreateRestaurant();
const setCover = useSetCover();
const addDish = useAddDish();
const { data: restaurants } = useRestaurants();
const website = ref("");
const cover = ref<string | null>(null);
const picked = ref<SiteCover>();
const looking = ref(false);
/** The name last filled in from a website: only that one may be replaced by the next. */
const foundName = ref("");
const name = ref("");
const cuisine = ref("");
const location = ref("");
const status = ref<RestaurantStatus>(props.status);
const submitted = ref(false);
const saving = ref(false);
const dishes = ref<NewDish[]>([]);
const addingDishes = ref(false);
/** Keys the dishes dialog, so a half-typed dish doesn't outlive the form it was for. */
const session = ref(0);
const dishSummary = computed(() => dishes.value.map((d) => d.name).join(", ") || "Add and rate what you tried");

/** A new one joins the want-to-try list last. */
const nextRank = computed(() => (restaurants.value ?? []).filter((r) => r.status === "want_to_try").length + 1);

const statusOptions = [
    { label: "Want to try", value: "want_to_try" as const },
    { label: "Tried", value: "tried" as const },
];

watch(open, (v) => {
    if (!v) return;
    session.value++;
    website.value = foundName.value = name.value = cuisine.value = location.value = "";
    status.value = props.status;
    cover.value = null;
    picked.value = undefined;
    looking.value = false;
    submitted.value = false;
    dishes.value = [];
});

/** A name you typed yourself is never replaced. */
const nameIsYours = computed(() => !!name.value.trim() && name.value !== foundName.value);
const findingName = computed(() => looking.value && !nameIsYours.value);

function onFound(siteName: string) {
    if (nameIsYours.value) return;
    name.value = foundName.value = siteName;
}

async function submit() {
    submitted.value = true;
    if (!name.value.trim() || saving.value) return;
    saving.value = true;
    try {
        const r = await create.mutateAsync({ name: name.value, cuisine: cuisine.value, location: location.value, website: website.value, status: status.value });
        // Added either way: a cover that fails to save toasts and can be picked again from Edit.
        if (cover.value) await setCover.mutateAsync({ id: r.ID, url: cover.value }).catch(() => {});
        // One at a time to keep their order. One that fails toasts and can be added on the restaurant's page.
        if (status.value === "tried") {
            for (const payload of dishes.value) await addDish.mutateAsync({ restaurantId: r.ID, payload }).catch(() => {});
        }
        open.value = false;
        if (r.status === "tried") void router.push({ name: "diet-restaurant", params: { id: r.ID } });
    } catch {
        // The mutation's toast reports it; the form keeps its input.
    } finally {
        saving.value = false;
    }
}
</script>

<template>
    <Overlay v-model:open="open" title="Add restaurant" size="lg">
        <form id="add-restaurant" class="grid grid-cols-1 gap-6 lg:grid-cols-[minmax(0,1fr)_13rem]" novalidate @submit.prevent="submit">
            <div class="flex min-w-0 flex-col gap-4">
                <WebsiteCoverField v-model:website="website" v-model:cover="cover" :cuisine @found="onFound" @picked="picked = $event" @looking="looking = $event" />
                <Field label="Name" required :error="submitted && !name.trim() ? 'Name is required' : undefined">
                    <Input v-model="name" autocomplete="off" autocapitalize="words" :placeholder="findingName ? 'Looking for the name…' : undefined">
                        <template v-if="findingName" #suffix><Spinner size="sm" label="Looking for the name" /></template>
                    </Input>
                </Field>
                <div class="grid grid-cols-1 gap-4 lg:grid-cols-2">
                    <Field label="Cuisine"><Input v-model="cuisine" autocomplete="off" /></Field>
                    <Field label="Location"><Input v-model="location" autocomplete="off" /></Field>
                </div>
                <div>
                    <SegmentedControl v-model="status" :options="statusOptions" label="Status" />
                    <Collapse :open="status === 'tried'" follow>
                        <div class="pt-2">
                            <List class="rounded-card border border-line">
                                <ListRow @click="addingDishes = true">
                                    <template #leading><Utensils aria-hidden="true" class="size-4" /></template>
                                    Dishes you had
                                    <template #subtitle>{{ dishSummary }}</template>
                                    <template #trailing>
                                        <span v-if="dishes.length">{{ dishes.length }}</span>
                                        <ChevronRight aria-hidden="true" class="size-4" />
                                    </template>
                                </ListRow>
                            </List>
                        </div>
                    </Collapse>
                </div>
            </div>
            <div class="flex flex-col gap-1.5" role="group" aria-label="Card preview">
                <span class="text-xs font-medium text-fg-muted">Preview</span>
                <RestaurantCardFace
                    class="w-full max-w-52"
                    :restaurant="{ name: name.trim() || 'Restaurant name', cuisine: cuisine.trim(), location: location.trim() }"
                    :cover="picked && { ...picked, src: picked.preview }"
                    :rank="status === 'want_to_try' ? nextRank : undefined"
                    :rating="derivedRating(dishes)"
                />
            </div>
        </form>
        <template #footer>
            <Button variant="ghost" @click="open = false">Cancel</Button>
            <Button variant="primary" type="submit" form="add-restaurant" :loading="saving">Add</Button>
        </template>
    </Overlay>
    <DishesDialog :key="session" v-model:open="addingDishes" v-model:dishes="dishes" :restaurant="name.trim()" />
</template>
