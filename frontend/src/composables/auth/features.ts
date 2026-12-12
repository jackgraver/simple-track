import type { FeatureKey } from "./featureKeys.gen";
import { enabledFeatures } from "./session";

export type { FeatureKey };

/**
 * Per-user feature toggles. The server owns them: the registry and defaults are in
 * backend/internal/core/auth/features, /auth/me sends the resolved list, and the API refuses
 * (403 `feature_disabled`) any route whose feature is off. The SPA only hides what the server
 * would refuse: routes set `meta.feature`, the router guard and the nav read it.
 *
 * Gym, weight, steps and the account pages are core (no feature).
 */
/** The `code` of the API's 403 for a disabled feature (auth.FeatureDisabledCode). */
export const FEATURE_DISABLED_CODE = "feature_disabled";

/** The header with the user's enabled features on every API response (auth.FeaturesHeader). */
export const FEATURES_HEADER = "x-features";

/**
 * Whether an `X-Features` value (keys joined with commas, `-` for none) lists different features
 * than `enabledFeatures`. False when either side is unknown.
 */
export function featuresHeaderDiffers(header: unknown): boolean {
    const list = enabledFeatures.value;
    if (typeof header !== "string" || header === "" || list === null) return false;
    const server = header === "-" ? [] : header.split(",");
    return [...server].sort().join(",") !== [...list].sort().join(",");
}

/**
 * Whether the signed-in user has `key` on. No key (core) is always on, and so is everything
 * while the server hasn't sent a list. Reactive: reads `enabledFeatures`.
 */
export function hasFeature(key: FeatureKey | undefined): boolean {
    if (key === undefined) return true;
    const list = enabledFeatures.value;
    return list === null || list.includes(key);
}
