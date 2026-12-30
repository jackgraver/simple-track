<script setup lang="ts">
import { computed, ref } from "vue";
import { X } from "lucide-vue-next";
import { Button, IconButton, List, ListRow, Overlay } from "~/shared/ui";
import DishForm from "./DishForm.vue";
import StarRating from "./StarRating.vue";
import { dishFromDraft, emptyDraft, hasDish, type NewDish } from "./domain/dishDraft";
import { priceLabel } from "./domain/price";

// Collects dishes for a restaurant that isn't saved yet; opens over the add dialog and returns to it.
const props = defineProps<{ restaurant: string }>();
const open = defineModel<boolean>("open", { required: true });
const dishes = defineModel<NewDish[]>("dishes", { required: true });

const draft = ref(emptyDraft());
const duplicate = computed(() => hasDish(dishes.value, draft.value.name));
const title = computed(() => (props.restaurant ? `What did you have at ${props.restaurant}?` : "What did you have?"));

function add(dish: NewDish) {
    if (duplicate.value) return;
    dishes.value = [...dishes.value, dish];
    draft.value = emptyDraft();
}

/** Keeps a dish that was typed but not added; one that can't be added stays on screen. */
function done() {
    const dish = dishFromDraft(draft.value);
    if (dish) add(dish);
    if (!draft.value.name.trim()) open.value = false;
}
</script>

<template>
    <Overlay v-model:open="open" :title size="lg">
        <div class="flex flex-col gap-4">
            <DishForm v-model:draft="draft" @add="add" />
            <p v-if="duplicate" role="alert" class="m-0 text-xs text-danger">That dish is already on the list</p>
            <List v-if="dishes.length" class="rounded-card border border-line">
                <ListRow v-for="d in dishes" :key="d.name">
                    {{ d.name }}
                    <template #trailing>
                        <span v-if="d.price != null">{{ priceLabel(d.price) }}</span>
                        <StarRating v-if="d.rating != null" readonly size="sm" :model-value="d.rating" />
                        <span v-else class="text-xs">Not rated</span>
                    </template>
                    <template #end>
                        <IconButton :label="`Remove ${d.name}`" size="sm" @click="dishes = dishes.filter((x) => x !== d)"><X /></IconButton>
                    </template>
                </ListRow>
            </List>
            <p v-else class="m-0 text-sm text-fg-muted">The restaurant's rating comes from the dishes you rate.</p>
        </div>
        <template #footer>
            <Button variant="primary" @click="done">Done</Button>
        </template>
    </Overlay>
</template>
