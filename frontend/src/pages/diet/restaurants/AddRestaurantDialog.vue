<script setup lang="ts">
import { ref, watch } from "vue";
import { useRouter } from "vue-router";
import { useCreateRestaurant, useSetCover } from "~/api/restaurants/mutations";
import type { RestaurantStatus } from "~/api/restaurants/types";
import { Button, Field, Input, Overlay, SegmentedControl } from "~/shared/ui";
import WebsiteCoverField from "./WebsiteCoverField.vue";

const props = defineProps<{ status: RestaurantStatus }>();
const open = defineModel<boolean>("open", { required: true });

const router = useRouter();
const create = useCreateRestaurant();
const setCover = useSetCover();
const website = ref("");
const cover = ref<string | null>(null);
/** The name last filled in from a website: only that one may be replaced by the next. */
const foundName = ref("");
const name = ref("");
const cuisine = ref("");
const location = ref("");
const status = ref<RestaurantStatus>(props.status);
const tried = ref(false);

const statusOptions = [
    { label: "Want to try", value: "want_to_try" as const },
    { label: "Tried", value: "tried" as const },
];

watch(open, (v) => {
    if (!v) return;
    website.value = foundName.value = name.value = cuisine.value = location.value = "";
    status.value = props.status;
    cover.value = null;
    tried.value = false;
});

function onFound(siteName: string) {
    if (name.value.trim() && name.value !== foundName.value) return;
    name.value = foundName.value = siteName;
}

async function submit() {
    tried.value = true;
    if (!name.value.trim()) return;
    try {
        const r = await create.mutateAsync({ name: name.value, cuisine: cuisine.value, location: location.value, website: website.value, status: status.value });
        // Added either way: a cover that fails to save toasts and can be picked again from Edit.
        if (cover.value) await setCover.mutateAsync({ id: r.ID, url: cover.value }).catch(() => {});
        open.value = false;
        if (r.status === "tried") void router.push({ name: "diet-restaurant", params: { id: r.ID } });
    } catch {
        // The mutation's toast reports it; the form keeps its input.
    }
}
</script>

<template>
    <Overlay v-model:open="open" title="Add restaurant" size="sm">
        <form id="add-restaurant" class="flex flex-col gap-4" novalidate @submit.prevent="submit">
            <WebsiteCoverField v-model:website="website" v-model:cover="cover" :cuisine @found="onFound" />
            <Field label="Name" :error="tried && !name.trim() ? 'Name is required' : undefined">
                <Input v-model="name" autocomplete="off" autocapitalize="words" placeholder="e.g. Sushi Taro" />
            </Field>
            <div class="grid grid-cols-1 gap-4 lg:grid-cols-2">
                <Field label="Cuisine"><Input v-model="cuisine" autocomplete="off" placeholder="e.g. Japanese" /></Field>
                <Field label="Location"><Input v-model="location" autocomplete="off" placeholder="e.g. Downtown" /></Field>
            </div>
            <SegmentedControl v-model="status" :options="statusOptions" label="Status" />
        </form>
        <template #footer>
            <Button variant="ghost" @click="open = false">Cancel</Button>
            <Button variant="primary" type="submit" form="add-restaurant" :loading="create.isPending.value || setCover.isPending.value">Add</Button>
        </template>
    </Overlay>
</template>
