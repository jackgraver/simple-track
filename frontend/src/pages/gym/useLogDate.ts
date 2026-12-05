import { computed } from "vue";
import { useRoute, useRouter } from "vue-router";
import {
    dietDayOffsetFromLocalDate,
    parseDietDayOffsetQuery,
    withDietDayOffsetQuery,
    ymdForDayOffset,
} from "~/utils/dateUtil";

/** The day a tracking page logs to, as `YYYY-MM-DD`, kept in `?offset=` so links and reloads keep it. */
export function useLogDate() {
    const route = useRoute();
    const router = useRouter();
    return computed({
        get: () => ymdForDayOffset(parseDietDayOffsetQuery(route.query.offset)),
        set: (ymd: string) => {
            const [y, m, d] = ymd.split("-").map((s) => Number.parseInt(s, 10));
            if (!y || !m || !d) return;
            const { offset: _, ...rest } = route.query as Record<string, string>;
            void router.replace({ query: withDietDayOffsetQuery(dietDayOffsetFromLocalDate(y, m - 1, d), rest) });
        },
    });
}
