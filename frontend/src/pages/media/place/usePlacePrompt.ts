import { useQueryClient } from "@tanstack/vue-query";
import { type LocationQuery, useRoute, useRouter } from "vue-router";
import { fetchPlacement } from "~/api/media/queries";
import type { MediaItem } from "~/api/media/types";

/** `?place=<save id>` opens the placement overlay on the current page. */
export const PLACE_QUERY_KEY = "place";

export function withoutPlaceQuery(query: LocationQuery): LocationQuery {
    const { [PLACE_QUERY_KEY]: _, ...rest } = query;
    return rest;
}

/**
 * Opens the placement overlay for a save that was just finished, when it has something to be
 * compared with. Resolves false (nothing opened) otherwise, or if the check fails.
 * `from` is the query to open it on (default: the current one); `replace` swaps the history entry.
 */
export function usePlacePrompt() {
    const route = useRoute();
    const router = useRouter();
    const qc = useQueryClient();

    function open(id: number, opts: { from?: LocationQuery; replace?: boolean } = {}) {
        const query = { ...(opts.from ?? route.query), [PLACE_QUERY_KEY]: String(id) };
        return opts.replace ? router.replace({ query }) : router.push({ query });
    }

    async function offer(item: MediaItem, opts: { from?: LocationQuery; replace?: boolean } = {}) {
        const placement = await fetchPlacement(qc, item.ID).catch(() => null);
        if (!placement?.opponent) return false;
        await open(item.ID, opts);
        return true;
    }

    return { open, offer };
}
