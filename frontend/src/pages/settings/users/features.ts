import type { AdminUser, FeatureInfo, FeatureSetting } from "~/api/account/types";

export function featureSetting(user: AdminUser, key: string): FeatureSetting {
    const v = user.feature_overrides?.[key];
    return v === undefined ? "default" : v ? "on" : "off";
}

/** Whether the feature is on for the user once the default applies. Admins have every feature. */
export function featureOn(user: AdminUser, feature: FeatureInfo): boolean {
    if (user.is_admin) return true;
    const setting = featureSetting(user, feature.key);
    return setting === "default" ? feature.default : setting === "on";
}
