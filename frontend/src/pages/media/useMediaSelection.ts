import { computed, onBeforeUnmount, watch } from "vue";
import { type RouteLocationRaw, useRoute, useRouter } from "vue-router";
import type { MediaItem } from "~/api/media/types";
import { useIsDesktop } from "~/shared/ui";

/**
 * The item open in the side panel, kept in `?item=` so back and refresh work. Desktop only: on a
 * phone an item opens its own page, and a leftover `?item=` is ignored.
 */
export function useMediaSelection() {
    const route = useRoute();
    const router = useRouter();
    const isDesktop = useIsDesktop();

    const selectedId = computed(() => {
        if (!isDesktop.value) return null;
        const id = Number(route.query.item);
        return Number.isInteger(id) && id > 0 ? id : null;
    });

    function withoutItem() {
        const { item: _item, ...rest } = route.query;
        return rest;
    }

    /** Where clicking an item goes: open it in the panel (or close it if it's open), or its page on a phone. */
    function linkTo(item: Pick<MediaItem, "ID">): RouteLocationRaw {
        if (!isDesktop.value) return { name: "media-detail", params: { id: item.ID } };
        if (selectedId.value === item.ID) return { query: withoutItem() };
        return { query: { ...route.query, item: String(item.ID) } };
    }

    function close() {
        void router.replace({ query: withoutItem() });
    }

    function onKey(e: KeyboardEvent) {
        if (e.key === "Escape" && !e.defaultPrevented) close();
    }
    watch(
        selectedId,
        (id) => {
            document.removeEventListener("keydown", onKey);
            if (id !== null) document.addEventListener("keydown", onKey);
        },
        { immediate: true },
    );
    onBeforeUnmount(() => document.removeEventListener("keydown", onKey));

    return { selectedId, linkTo, close, isDesktop };
}
