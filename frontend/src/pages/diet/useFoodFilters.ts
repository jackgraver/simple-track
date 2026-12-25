import { computed } from "vue";
import { useFoodTags } from "~/api/diet/queries";
import type { QueryFilter } from "~/shared/ui";

/** What can be typed in the food picker. The server decides what high and low mean (nutrient_filter.go). */
export function useFoodFilters() {
    const { data: tags } = useFoodTags();
    return computed<QueryFilter[]>(() => [
        { key: "high", label: "High in", values: ["protein", "fiber", "carbs"], tone: "accent", param: "nutrients", paramPrefix: "high-" },
        { key: "low", label: "Low in", values: ["carbs", "fat"], tone: "warn", param: "nutrients", paramPrefix: "low-" },
        { key: "tag", label: "Tag", values: tags.value ?? [], tone: "success", param: "tags" },
    ]);
}
