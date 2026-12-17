<script setup lang="ts">
import { computed } from "vue";
import { useRoute, useRouter } from "vue-router";
import { Overlay } from "~/shared/ui";
import PlaceView from "./PlaceView.vue";
import { PLACE_QUERY_KEY, usePlacePrompt, withoutPlaceQuery } from "./usePlacePrompt";

const props = defineProps<{ rankingLink?: boolean }>();

const route = useRoute();
const router = useRouter();
const prompt = usePlacePrompt();

const id = computed(() => {
    const v = Number(route.query[PLACE_QUERY_KEY]);
    return Number.isInteger(v) && v > 0 ? v : null;
});

// Like the add overlay: opening pushed `?place`, so going back closes it. Opened from a link, a
// reload or in place of another overlay, there's no such entry: drop the query instead.
function close() {
    const back = window.history.state?.back;
    const prev = typeof back === "string" ? router.resolve(back) : null;
    if (prev && prev.name === route.name && !(PLACE_QUERY_KEY in prev.query)) router.back();
    else void router.replace({ query: withoutPlaceQuery(route.query) });
}

const open = computed({
    get: () => id.value != null,
    set: (v) => !v && close(),
});
</script>

<template>
    <Overlay v-model:open="open" title="Where does it rank?" size="md" tall>
        <PlaceView
            v-if="id"
            :key="id"
            :id
            :ranking-link="props.rankingLink"
            @place="(next) => prompt.open(next, { replace: true })"
            @close="close"
        />
    </Overlay>
</template>
