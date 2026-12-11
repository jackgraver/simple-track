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

/**
 * Whether the signed-in user has `key` on. No key (core) is always on, and so is everything
 * while the server hasn't sent a list. Reactive: reads `enabledFeatures`.
 */
export function hasFeature(key: FeatureKey | undefined): boolean {
    if (key === undefined) return true;
    const list = enabledFeatures.value;
    return list === null || list.includes(key);
}
