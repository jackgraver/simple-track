import { apiClient, apiGET, apiPOST, apiPUT } from "~/api/client";
import type { AuthResponse } from "~/composables/auth/useAuth";

/** Saves the signed-in user's avatar colour (#rrggbb). */
export function updateProfileColor(color: string) {
    return apiClient.patch("/auth/me", { profile_color: color });
}

/** A row of the admin's user list (GET /admin/users). */
export interface AdminUser {
    id: number;
    username: string;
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

/** A feature in the server's registry (backend internal/core/auth/features). */
export interface FeatureInfo {
    key: string;
    label: string;
    default: boolean;
}

/** A user's setting for one feature: follow the default, or always on / off. */
export type FeatureSetting = "default" | "on" | "off";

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
    /** The feature registry, so the UI lists features without knowing them. */
    features: FeatureInfo[];
}

export async function fetchUsers(): Promise<AdminUsersResponse> {
    return apiGET<AdminUsersResponse>("/admin/users");
}

export async function setUserFeature(userId: number, feature: string, value: FeatureSetting): Promise<void> {
    await apiPUT(`/admin/users/${userId}/features/${encodeURIComponent(feature)}`, { value });
}

export async function createUser(username: string): Promise<{ link: SetupLink }> {
    return apiPOST<{ link: SetupLink }>("/admin/users", { username });
}

export async function createSetupLink(userId: number): Promise<SetupLink> {
    return (await apiPOST<{ link: SetupLink }>(`/admin/users/${userId}/setup-link`)).link;
}

export async function setUserDisabled(userId: number, disabled: boolean): Promise<void> {
    await apiPOST(`/admin/users/${userId}/${disabled ? "disable" : "enable"}`);
}

export async function fetchAuthEvents(before?: number): Promise<AuthEvent[]> {
    const params = before ? { before, limit: 50 } : { limit: 50 };
    return (await apiGET<{ events: AuthEvent[] }>("/admin/auth-events", { params })).events;
}

export async function changePassword(currentPassword: string, newPassword: string): Promise<void> {
    await apiPOST("/auth/password", { current_password: currentPassword, new_password: newPassword });
}

/** Tokens go in the body, never in an API URL, so they stay out of request logs. */
export async function inspectSetupLink(token: string): Promise<SetupInfo> {
    return apiPOST<SetupInfo>("/auth/setup/inspect", { token });
}

export async function completeSetup(token: string, password: string): Promise<AuthResponse> {
    return (await apiClient.post<AuthResponse>("/auth/setup", { token, password })).data;
}

/** The full link to text: the server only knows the path, the client knows its own origin. */
export function setupLinkURL(link: SetupLink): string {
    return new URL(link.path, window.location.origin).toString();
}

/** Same rules as the server (services.ValidatePassword): 10+ characters, at most 72 bytes. */
export function passwordProblem(password: string): string | null {
    if ([...password].length < 10) return "Use at least 10 characters.";
    if (new TextEncoder().encode(password).length > 72) return "Too long: at most 72 bytes (fewer with accents or emoji).";
    return null;
}
