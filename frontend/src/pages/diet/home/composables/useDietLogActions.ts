import { computed } from "vue";
import { dialogManager } from "~/composables/dialog/useDialog";
import { LOG_TYPE } from "~/pages/diet/logmeal/logmealMode";
import { withDietDayOffsetQuery } from "~/utils/dateUtil";
import { offsetToDate } from "~/utils/today";
import QuickLogDialog from "../../components/dialog/QuickLogDialog.vue";

export function useDietLogActions(dateOffset: () => number) {
    const logMealTo = computed(() => ({
        name: "diet-log",
        query: withDietDayOffsetQuery(dateOffset(), { type: LOG_TYPE }),
    }));

    function openQuickLog() {
        void dialogManager.custom<boolean>({
            title: "Quick log",
            component: QuickLogDialog,
            componentProps: { date: offsetToDate(dateOffset()) },
        });
    }

    return { logMealTo, openQuickLog };
}
