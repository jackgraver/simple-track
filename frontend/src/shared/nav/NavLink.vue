<script setup lang="ts">
import { useRouter, type RouteLocationRaw } from "vue-router";
import { queryClient } from "~/api/queryClient";
import { prefetchRoute } from "~/router/prefetch";
import { loadRouteComponents } from "~/router/preloadChunks";

/**
 * `<router-link>` that warms the target route's code and `meta.queries` on hover, touch and keyboard
 * focus, so the page usually renders from cache. Attributes and slots pass through to the link.
 */
const props = defineProps<{ to: RouteLocationRaw }>();
const router = useRouter();

function warm() {
    try {
        const target = router.resolve(props.to);
        loadRouteComponents(target);
        prefetchRoute(queryClient, target);
    } catch {
        // an unresolvable target is the link's problem, not prefetch's
    }
}
</script>

<template>
    <router-link :to="to" @pointerenter="warm" @touchstart.passive="warm" @focus="warm">
        <slot />
    </router-link>
</template>
