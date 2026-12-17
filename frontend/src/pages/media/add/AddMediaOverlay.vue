<script setup lang="ts">
import { computed } from "vue";
import { useRoute, useRouter } from "vue-router";
import { MEDIA_STATUSES, MEDIA_TYPES, type MediaItem, type MediaStatus, type MediaType } from "~/api/media/types";
import { Overlay } from "~/shared/ui";
import AddMediaFlow from "./AddMediaFlow.vue";
import { usePlacePrompt } from "../place/usePlacePrompt";
import { ADD_QUERY_KEYS, withoutAddQuery } from "./addQuery";

const emit = defineEmits<{ added: [item: MediaItem] }>();

const route = useRoute();
const router = useRouter();

const status = computed(() => {
    const v = route.query.add;
    return MEDIA_STATUSES.includes(v as MediaStatus) ? (v as MediaStatus) : undefined;
});
const type = computed(() => {
    const v = route.query.add_type;
    return MEDIA_TYPES.includes(v as MediaType) ? (v as MediaType) : undefined;
});
const q = computed(() => (typeof route.query.add_q === "string" ? route.query.add_q : undefined));

// Opening pushed `?add`, so going back closes it (and the iOS swipe-back does too). Opened from a
// link or a reload, there's no entry to go back to: drop the query instead.
function close() {
    const back = window.history.state?.back;
    const prev = typeof back === "string" ? router.resolve(back) : null;
    if (prev && prev.name === route.name && !ADD_QUERY_KEYS.some((k) => k in prev.query)) router.back();
    else void router.replace({ query: withoutAddQuery(route.query) });
}

const open = computed({
    get: () => "add" in route.query,
    set: (v) => !v && close(),
});

const place = usePlacePrompt();

// Something added as already completed goes straight on to where it ranks, in place of this overlay.
async function onAdded(item: MediaItem) {
    emit("added", item);
    if (item.status === "completed" && (await place.offer(item, { from: withoutAddQuery(route.query), replace: true }))) return;
    close();
}
</script>

<template>
    <Overlay v-model:open="open" title="Add media" size="md" tall>
        <AddMediaFlow :status :type :q @added="onAdded" />
    </Overlay>
</template>
