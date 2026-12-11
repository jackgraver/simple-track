// Code generated from backend/internal/core/auth/features. DO NOT EDIT.
// Regenerate: cd backend && go test ./internal/core/auth/features -run TestFrontendFeatureKeys -update

export const FEATURE_KEYS = [
    "diet",
    "grocery",
    "finances",
    "media",
] as const;

export type FeatureKey = (typeof FEATURE_KEYS)[number];
