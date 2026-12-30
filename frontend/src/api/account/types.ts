export interface AuthResponse {
    username?: string;
    environment?: string;
    /** Enabled features (FeatureKey); see composables/auth/features.ts. */
    features?: string[];
    /** Decides the user's day (utils/today.ts). Only /auth/me sends it. */
    timezone?: string;
    user?: {
        ID: number;
        username: string;
        email?: string;
        is_admin?: boolean;
        profile_color?: string;
    };
}

export interface AdminUser {
    id: number;
    username: string;
    profile_color: string;
    is_admin: boolean;
    has_password: boolean;
    created_at: string;
    disabled_at: string | null;
    /** Expiry of the user's live setup/reset link, if one is outstanding. */
    link_expires_at: string | null;
    link_purpose: SetupPurpose | null;
    last_login_at: string | null;
    /** Where this user differs from the feature defaults (feature key -> on/off). */
    feature_overrides: Record<string, boolean>;
}

export interface FeatureInfo {
    key: string;
    label: string;
    default: boolean;
}

export type FeatureSetting = "default" | "on" | "off";

export type SetupPurpose = "setup" | "reset";

/** A freshly generated one-time link. `path` is `/setup/<token>`; the token is never shown again. */
export interface SetupLink {
    path: string;
    purpose: SetupPurpose;
    expires_at: string;
}

export interface AuthEvent {
    id: number;
    created_at: string;
    event: string;
    user_id: number | null;
    username: string | null;
    actor_id: number | null;
    actor_username: string | null;
    client_ip: string;
    detail: string;
}

export interface SetupInfo {
    username: string;
    purpose: SetupPurpose;
    expires_at: string;
}

export interface AdminUsersResponse {
    users: AdminUser[];
    features: FeatureInfo[];
}
