import type { FatPart } from "~/utils/fatBreakdown";

export const fatShades: Record<FatPart["key"], string> = {
    saturated_fat: "opacity-100",
    trans_fat: "opacity-80",
    mono_fat: "opacity-65",
    poly_fat: "opacity-50",
    unspecified: "opacity-30",
};
