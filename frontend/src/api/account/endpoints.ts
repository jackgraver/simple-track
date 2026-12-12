import { apiGET, apiPATCH, apiPOST, apiPUT } from "~/api/client";
import type {
    AdminUsersResponse,
    AuthEvent,
    AuthResponse,
    FeatureSetting,
    SetupInfo,
    SetupLink,
} from "./types";

export async function fetchMe(): Promise<AuthResponse> {
    return apiGET<AuthResponse>("/auth/me");
}

export async function login(username: string, password: string): Promise<AuthResponse> {
    return apiPOST<AuthResponse>("/auth/login", { username, password });
}

export async function register(username: string, password: string, email?: string): Promise<AuthResponse> {
    return apiPOST<AuthResponse>("/auth/register", { username, password, email });
}

export async function logout(): Promise<void> {
    await apiPOST("/auth/logout");
}

/** Saves the signed-in user's avatar colour (#rrggbb). */
export async function updateProfileColor(color: string): Promise<void> {
    await apiPATCH("/auth/me", { profile_color: color });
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
    return apiPOST<AuthResponse>("/auth/setup", { token, password });
}
