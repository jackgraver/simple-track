// Code generated from backend/internal/sharing. DO NOT EDIT.
// Regenerate: cd backend && go test ./internal/sharing -run TestFrontendParts -update

import type { FeatureKey } from "~/composables/auth/features";

export const SHARING_NODES = [
    "diet",
    "diet.plans",
    "gym",
    "gym.plans",
    "tracking",
    "finances",
    "media",
] as const;

export type SharingNode = (typeof SHARING_NODES)[number];

/** A module has a feature unless it is core; its parts never do. */
export interface SharingPart {
    node: SharingNode;
    label: string;
    feature?: FeatureKey;
}

/** sharing.All: each module before its parts, in display order. */
export const SHARING_PARTS: SharingPart[] = [
    { node: "diet", label: "Diet", feature: "diet" },
    { node: "diet.plans", label: "Plans and saved foods" },
    { node: "gym", label: "Gym" },
    { node: "gym.plans", label: "Programs and routines" },
    { node: "tracking", label: "Weight & steps" },
    { node: "finances", label: "Finances", feature: "finances" },
    { node: "media", label: "Media", feature: "media" },
];
