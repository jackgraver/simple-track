import { useRouter } from "vue-router";
import * as authApi from "~/api/account/endpoints";
import type { AuthResponse } from "~/api/account/types";
import { clearAllCaches } from "~/api/queryClient";
import { getApiErrorMessage } from "~/api/httpError";
import {
    authStatus,
    isAdmin,
    isAuthenticated,
    markAuthenticated,
    markUnauthorized,
    setEnvironment,
    username,
} from "~/composables/auth/session";
import { clearOutbox } from "~/api/outbox";
import { clearUserStorage, currentUserId } from "~/utils/userStorage";
import { setDayZone } from "~/utils/today";

/** Applies a successful /auth/me, /auth/login or /auth/setup response to the session. */
export function applyAuthResponse(data: AuthResponse): boolean {
    const name = data.username ?? data.user?.username;
    if (!name) return false;
    setEnvironment(data.environment);
    if (data.timezone) setDayZone(data.timezone);
    markAuthenticated(
        name,
        data.user?.ID,
        data.user?.is_admin === true,
        data.user?.profile_color ?? "",
        data.features ?? null,
    );
    return true;
}

let resolveInFlight: Promise<void> | null = null;

export async function resolveAuthSession(): Promise<void> {
    if (authStatus.value !== "unknown") {
        return;
    }
    if (!resolveInFlight) {
        resolveInFlight = (async () => {
            try {
                const data = await authApi.fetchMe();
                if (!applyAuthResponse(data)) markUnauthorized();
            } catch {
                markUnauthorized();
            }
        })();
    }
    await resolveInFlight;
}

let refreshInFlight: Promise<void> | null = null;

/**
 * Re-reads /auth/me for a signed-in session (an admin changed this user's features meanwhile).
 * Concurrent calls share one request. A 401 signs out through the client's interceptor; other
 * errors leave the session as it was.
 */
export function refreshAuthSession(): Promise<void> {
    refreshInFlight ??= (async () => {
        try {
            const data = await authApi.fetchMe();
            applyAuthResponse(data);
        } catch {
            // keep the current session
        } finally {
            refreshInFlight = null;
        }
    })();
    return refreshInFlight;
}

export function useAuth() {
    const router = useRouter();

    async function login(usernameInput: string, password: string): Promise<void> {
        try {
            const data = await authApi.login(usernameInput, password);
            if (!applyAuthResponse(data)) throw new Error("No user in login response");
            await refreshAuthSession(); // only /auth/me sends the time zone
        } catch (error) {
            throw new Error(getApiErrorMessage(error, "Login failed"));
        }
    }

    async function register(usernameInput: string, password: string, email?: string): Promise<void> {
        try {
            const data = await authApi.register(usernameInput, password, email);
            if (!applyAuthResponse(data)) throw new Error("No user in registration response");
            await refreshAuthSession();
        } catch (error) {
            throw new Error(getApiErrorMessage(error, "Registration failed"));
        }
    }

    /** Resolves false when the server didn't confirm; the session is cleared locally either way. */
    async function logout(): Promise<boolean> {
        try {
            await authApi.logout();
            return true;
        } catch (error) {
            console.error("Logout error:", error);
            return false;
        } finally {
            const user = currentUserId.value;
            if (user !== null) void clearOutbox(user);
            clearAllCaches();
            clearUserStorage();
            markUnauthorized();
            void router.push({ name: "signin" });
        }
    }

    function getUsername(): string | null {
        return username.value;
    }

    return {
        username,
        isAdmin,
        isAuthenticated,
        login,
        register,
        logout,
        getUsername,
    };
}
