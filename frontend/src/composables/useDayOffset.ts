import { computed } from "vue";
import { useRoute, useRouter } from "vue-router";
import { parseDietDayOffsetQuery, withDietDayOffsetQuery } from "~/utils/dateUtil";

/** The selected day as `?offset=` (0 = today, positive = past). Setting it replaces the URL, keeping other params. */
export function useDayOffset() {
    const route = useRoute();
    const router = useRouter();
    return computed({
        get: () => parseDietDayOffsetQuery(route.query.offset),
        set: (offset: number) => {
            const { offset: _, ...rest } = route.query as Record<string, string>;
            void router.replace({ query: withDietDayOffsetQuery(offset, rest) });
        },
    });
}
