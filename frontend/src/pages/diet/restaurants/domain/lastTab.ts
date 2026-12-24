import type { RestaurantStatus } from "~/api/restaurants/types";
import { userKey } from "~/utils/userStorage";

/** How long the list reopens on the tab you left it on; after that it's back to Tried. */
export const TAB_MEMORY_MS = 10 * 60_000;

const key = () => userKey("restaurants:tab");

export function saveTab(tab: RestaurantStatus): void {
    const k = key();
    if (!k) return;
    try {
        window.sessionStorage.setItem(k, JSON.stringify({ tab, at: Date.now() }));
    } catch {
        // Not remembered; the list opens on Tried.
    }
}

export function loadTab(): RestaurantStatus {
    const k = key();
    try {
        const saved = JSON.parse((k && window.sessionStorage.getItem(k)) || "null") as { tab?: unknown; at?: unknown } | null;
        if (saved?.tab === "want_to_try" && Date.now() - Number(saved.at) < TAB_MEMORY_MS) return "want_to_try";
    } catch {
        // Unreadable: the default.
    }
    return "tried";
}
