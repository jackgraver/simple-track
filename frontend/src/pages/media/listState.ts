import type { MediaListParams, MediaStatus, MediaType } from "~/api/media/types";

/** The /media filters, kept for the tab so leaving for an item (or any page) and coming back restores them. */
export type MediaListState = {
    status: MediaStatus | "";
    type: MediaType | "";
    search: string;
    sort: NonNullable<MediaListParams["sort"]>;
    favoritesOnly: boolean;
};

const KEY = "media:list-state";
/** Forgotten after this long without a change or a visit, so a later visit starts on the default view. */
export const MEDIA_LIST_STATE_TTL_MS = 30 * 60 * 1000;

export const DEFAULT_MEDIA_LIST_STATE: MediaListState = { status: "", type: "", search: "", sort: "updated", favoritesOnly: false };

export function loadMediaListState(now = Date.now(), storage: Storage | undefined = globalThis.sessionStorage): MediaListState {
    try {
        const raw = storage?.getItem(KEY);
        if (!raw) return { ...DEFAULT_MEDIA_LIST_STATE };
        const saved = JSON.parse(raw) as { at: number; state: Partial<MediaListState> };
        if (typeof saved.at !== "number" || now - saved.at > MEDIA_LIST_STATE_TTL_MS) {
            storage?.removeItem(KEY);
            return { ...DEFAULT_MEDIA_LIST_STATE };
        }
        return { ...DEFAULT_MEDIA_LIST_STATE, ...saved.state };
    } catch {
        return { ...DEFAULT_MEDIA_LIST_STATE };
    }
}

export function saveMediaListState(state: MediaListState, now = Date.now(), storage: Storage | undefined = globalThis.sessionStorage) {
    try {
        storage?.setItem(KEY, JSON.stringify({ at: now, state }));
    } catch {
        // Storage full or blocked: the page still works, it just won't remember.
    }
}
