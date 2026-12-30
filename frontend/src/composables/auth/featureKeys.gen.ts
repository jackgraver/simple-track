// Code generated from backend/internal/features. DO NOT EDIT.
// Regenerate: cd backend && go test ./internal/features -run TestFrontendFeatureKeys -update

export const FEATURE_KEYS = [
    "diet",
    "finances",
    "media",
    "progress",
    "time",
] as const;

export type FeatureKey = (typeof FEATURE_KEYS)[number];
