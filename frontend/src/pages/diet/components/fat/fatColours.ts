import type { FatPart } from "~/utils/fatBreakdown";

export const fatColours: Record<FatPart["key"], string> = {
    saturated_fat: "bg-fat-saturated",
    trans_fat: "bg-fat-trans",
    mono_fat: "bg-fat-mono",
    poly_fat: "bg-fat-poly",
    unspecified: "bg-fat-unspecified",
};
