import { FIRST_DAY, type Span } from "~/api/tracking/cache/weight";
import { addDays, type Ymd } from "~/utils/day";

export type WeightRange = "1m" | "3m" | "6m" | "1y" | "all" | "custom";

export const weightRangeOptions: { value: WeightRange; label: string }[] = [
    { value: "1m", label: "1 mo" },
    { value: "3m", label: "3 mo" },
    { value: "6m", label: "6 mo" },
    { value: "1y", label: "1 yr" },
    { value: "all", label: "All" },
    { value: "custom", label: "Custom" },
];

const DAYS = { "1m": 30, "3m": 91, "6m": 182, "1y": 365 } as const;

/** The range's days, ending on `to`. */
export const weightRangeSpan = (range: Exclude<WeightRange, "custom">, to: Ymd): Span => ({
    from: range === "all" ? FIRST_DAY : addDays(to, 1 - DAYS[range]),
    to,
});
