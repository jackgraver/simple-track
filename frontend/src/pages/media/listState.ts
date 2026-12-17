import type { MediaListParams, MediaType } from "~/api/media/types";
import { ARCHIVE_STATUSES } from "./domain/dashboard";

export const LIBRARY_VIEWS = ["in_progress", "planned", "completed", "favorites", "archive", "all"] as const;
export type LibraryView = (typeof LIBRARY_VIEWS)[number];

export type LibrarySort = NonNullable<MediaListParams["sort"]>;

/** The Library's filters, kept for the tab so leaving for an item (or any page) and coming back restores them. */
export type MediaListState = {
    view: LibraryView;
    type: MediaType | "";
    search: string;
    sort: LibrarySort;
};

const KEY = "media:list-state";
/** Forgotten after this long without a change or a visit, so a later visit starts on the default view. */
export const MEDIA_LIST_STATE_TTL_MS = 30 * 60 * 1000;

export const DEFAULT_MEDIA_LIST_STATE: MediaListState = { view: "all", type: "", search: "", sort: "updated" };

export function loadMediaListState(now = Date.now(), storage: Storage | undefined = globalThis.sessionStorage): MediaListState {
    try {
        const raw = storage?.getItem(KEY);
        if (!raw) return { ...DEFAULT_MEDIA_LIST_STATE };
        const saved = JSON.parse(raw) as { at: number; state: Partial<MediaListState> };
        if (typeof saved.at !== "number" || now - saved.at > MEDIA_LIST_STATE_TTL_MS) {
            storage?.removeItem(KEY);
            return { ...DEFAULT_MEDIA_LIST_STATE };
        }
        const state = { ...DEFAULT_MEDIA_LIST_STATE, ...saved.state };
        // Saved by the old page (status tabs): start over rather than show an unknown view.
        return LIBRARY_VIEWS.includes(state.view) ? state : { ...DEFAULT_MEDIA_LIST_STATE };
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

/** The list query behind a Library view. */
export function libraryParams(state: Pick<MediaListState, "view" | "type" | "sort">, q: string): MediaListParams {
    const byView: Record<LibraryView, MediaListParams> = {
        in_progress: { status: "in_progress" },
        planned: { status: "planned" },
        completed: { status: "completed" },
        favorites: { favorite: true },
        archive: { status: ARCHIVE_STATUSES.join(",") as MediaListParams["status"] },
        all: {},
    };
    return { ...byView[state.view], type: state.type || undefined, q: q.trim() || undefined, sort: state.sort };
}

/** Priority only exists on Want to, and is its default there; other sorts carry across views. */
export function sortForView(view: LibraryView, current: LibrarySort): LibrarySort {
    if (view === "planned" && current === "updated") return "priority";
    if (view !== "planned" && current === "priority") return "updated";
    return current;
}

const UP_NEXT_KEY = "media:up-next-type";

/** The Up next type chip, remembered on this device ("" = All). */
export function loadUpNextType(storage: Storage | undefined = globalThis.localStorage): MediaType | "" {
    try {
        return (storage?.getItem(UP_NEXT_KEY) as MediaType | null) ?? "";
    } catch {
        return "";
    }
}

export function saveUpNextType(type: MediaType | "", storage: Storage | undefined = globalThis.localStorage) {
    try {
        storage?.setItem(UP_NEXT_KEY, type);
    } catch {
        // Not remembered; the default chip is fine.
    }
}
