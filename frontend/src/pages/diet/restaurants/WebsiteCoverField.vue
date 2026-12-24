<script setup lang="ts">
import { computed, onBeforeUnmount, ref, watch } from "vue";
import type { SiteCover } from "~/api/restaurants/types";
import { httpStatus } from "~/api/httpError";
import { useSiteLookup } from "~/api/restaurants/queries";
import { Field, Input, TilePicker, Skeleton } from "~/shared/ui";
import RestaurantCover from "./RestaurantCover.vue";
import { siteUrl } from "./domain/rating";

const props = defineProps<{ cuisine?: string; hasCover?: boolean }>();
const website = defineModel<string>("website", { required: true });
/** The picked image's URL, "" for no image, or null to leave the cover as it is. */
const cover = defineModel<string | null>("cover", { required: true });
const emit = defineEmits<{ found: [name: string]; picked: [cover: SiteCover | undefined]; looking: [looking: boolean] }>();

const SETTLE_MS = 500;
const saved = siteUrl(website.value);
const asked = ref(saved);
let timer: ReturnType<typeof setTimeout> | undefined;
watch(website, (text) => {
    clearTimeout(timer);
    asked.value = "";
    cover.value = null;
    timer = setTimeout(() => (asked.value = siteUrl(text)), SETTLE_MS);
});
onBeforeUnmount(() => clearTimeout(timer));

const { data: site, isFetching, isError, error } = useSiteLookup(asked);
watch(
    site,
    (found) => {
        if (!found) return;
        // Only a new link picks for you: without a cover, the saved one may have had it removed.
        if (!props.hasCover && asked.value !== saved) cover.value = found.covers[0]?.url ?? null;
        if (found.name) emit("found", found.name);
    },
    { immediate: true },
);

watch(
    () => site.value?.covers.find((c) => c.url === cover.value),
    (c) => emit("picked", c),
    { immediate: true },
);

const options = computed(() => [
    ...(site.value?.covers ?? []).map((c, i) => ({ ...c, value: c.url, label: `Image ${i + 1}` })),
    { value: "", label: "No image", preview: undefined, fit: undefined, background: undefined },
]);
watch(isFetching, (looking) => emit("looking", looking), { immediate: true });

const hint = computed(() => {
    if (isFetching.value) return undefined;
    if (httpStatus(error.value) === 429) return "Too many lookups. Try again in a moment.";
    if (isError.value) return "Couldn't read that website. The link is still saved.";
    if (site.value && !site.value.covers.length) return "No pictures found there. The link is still saved.";
    return undefined;
});
</script>

<template>
    <Field label="Website" :hint="hint">
        <Input v-model="website" type="url" inputmode="url" autocomplete="off" autocapitalize="none" />
    </Field>
    <!-- One block for loading and loaded, so the tiles land where their skeletons were. -->
    <div v-if="isFetching || site?.covers.length" class="flex flex-col gap-1.5">
        <span role="status" class="text-xs font-medium text-fg-muted">{{ isFetching ? "Looking for pictures…" : "Cover" }}</span>
        <div v-if="isFetching" class="grid grid-cols-4 gap-2 lg:grid-cols-5" aria-hidden="true">
            <div v-for="n in 4" :key="n" class="aspect-square"><Skeleton shape="block" width="100%" height="100%" /></div>
        </div>
        <TilePicker v-else v-slot="{ option }" v-model="cover" :options label="Cover">
            <RestaurantCover :src="option.preview" :fit="option.fit" :background="option.background" :cuisine />
        </TilePicker>
    </div>
</template>
