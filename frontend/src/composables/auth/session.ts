import { computed, ref } from "vue";
import { setDayZone } from "~/utils/today";
import { forgetUser, setUserStorageOwner } from "~/utils/userStorage";

export type AuthStatus = "unknown" | "authenticated" | "unauthenticated";

export const authStatus = ref<AuthStatus>("unknown");
export const username = ref<string | null>(null);
/** The signed-in user's avatar colour (#rrggbb), from the users row. Empty until /auth/me answers. */
export const profileColor = ref<string>("");
/** The signed-in user is the admin (from the users row via /auth/me; the server re-checks every request). */
export const isAdmin = ref(false);
export const environment = ref<string | null>(null);
/**
 * The signed-in user's enabled features (from /auth/me), or null when the server didn't say
 * (then nothing is hidden: the server enforces them either way). Read through `hasFeature`.
 */
export const enabledFeatures = ref<readonly string[] | null>(null);

export const isAuthenticated = computed(() => authStatus.value === "authenticated");
export const isDevEnvironment = computed(
    () => environment.value === "dev" || environment.value === "development",
);

let unauthorizedRedirect: (() => void) | null = null;

export function setUnauthorizedRedirect(fn: () => void) {
    unauthorizedRedirect = fn;
}

/**
 * `id` scopes per-user storage (a different user than the stored owner clears it first, so a
 * setup link or another sign-in on a shared device never sees the previous user's data).
 */
export function markAuthenticated(
    name: string,
    id?: number,
    admin = false,
    color = "",
    features: readonly string[] | null = null,
) {
    // Before the auth status flips, so nothing user-scoped reads storage under the wrong user.
    if (id !== undefined) setUserStorageOwner(id);
    else forgetUser();
    username.value = name;
    isAdmin.value = admin;
    profileColor.value = color;
    enabledFeatures.value = features;
    authStatus.value = "authenticated";
}

export function markUnauthorized() {
    forgetUser();
    setDayZone(null);
    username.value = null;
    isAdmin.value = false;
    profileColor.value = "";
    enabledFeatures.value = null;
    authStatus.value = "unauthenticated";
}

export function setEnvironment(value: string | undefined) {
    environment.value = value ?? null;
}

export function notifyUnauthorized() {
    unauthorizedRedirect?.();
}

let featuresChangedHandler: (() => void) | null = null;

/**
 * Called when the server says the user's features changed since /auth/me: a `feature_disabled`
 * 403, or an `X-Features` header that differs from `enabledFeatures` (see api/client.ts).
 */
export function setFeaturesChangedHandler(fn: () => void) {
    featuresChangedHandler = fn;
}

export function notifyFeaturesChanged() {
    featuresChangedHandler?.();
}
