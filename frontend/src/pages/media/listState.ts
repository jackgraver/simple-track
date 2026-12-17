import type { LocationQuery } from "vue-router";
import { MEDIA_TYPES, type MediaListParams, type MediaType } from "~/api/media/types";
import { ARCHIVE_STATUSES } from "./domain/dashboard";
import { MEDIA_STATUS_LABELS } from "./labels";

export const LIBRARY_VIEWS = ["in_progress", "planned", "completed", "favorites", "archive", "all"] as const;
export type LibraryView = (typeof LIBRARY_VIEWS)[number];

export const VIEW_LABELS: Record<LibraryView, string> = {
    in_progress: MEDIA_STATUS_LABELS.in_progress,
    planned: MEDIA_STATUS_LABELS.planned,
    completed: MEDIA_STATUS_LABELS.completed,
    favorites: "Favourites",
    archive: "Archive",
    all: "All",
};

/** Where a view's items are, for sentences: "on your list", "in Completed". */
export function viewPlace(view: LibraryView): string {
    return view === "all" ? "on your list" : `in ${VIEW_LABELS[view]}`;
}

/** The browse count shown in the page header: "3 matches on your list", "1 match in Completed", "12 items". */
export function browseCount(n: number, view: LibraryView, searching: boolean): string {
    if (searching) return `${n === 1 ? "1 match" : `${n} matches`} ${viewPlace(view)}`;
    return n === 1 ? "1 item" : `${n} items`;
}

export type LibrarySort = NonNullable<MediaListParams["sort"]>;

export const LIBRARY_SORTS = ["priority", "updated", "created", "finished", "rating", "title", "release"] as const satisfies LibrarySort[];

/** Browse mode's filters. No view means the dashboard (a search alone browses All). */
export type BrowseState = { view: LibraryView | null; type: MediaType | ""; sort: LibrarySort };

function defaultSort(view: LibraryView | null): LibrarySort {
    return view === "planned" ? "priority" : "updated";
}

/** Browse state from the URL (`?view=&type=&sort=`), ignoring values it doesn't know. */
export function readBrowse(query: LocationQuery): BrowseState {
    const one = (key: string) => (typeof query[key] === "string" ? query[key] : undefined);
    const view = LIBRARY_VIEWS.find((v) => v === one("view")) ?? null;
    const type = MEDIA_TYPES.find((t) => t === one("type")) ?? "";
    const sort = LIBRARY_SORTS.find((s) => s === one("sort"));
    return { view, type, sort: sort ? sortForView(view ?? "all", sort, false) : defaultSort(view) };
}

/** The URL query for a browse state, leaving out what's the default. */
export function browseQuery(state: BrowseState): Record<string, string> {
    if (!state.view) return {};
    return {
        view: state.view,
        ...(state.type ? { type: state.type } : {}),
        ...(state.sort !== defaultSort(state.view) ? { sort: state.sort } : {}),
    };
}

/** The list query behind a Library view. */
export function libraryParams(state: { view: LibraryView; type: MediaType | ""; sort: LibrarySort }, q: string): MediaListParams {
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

/**
 * Priority only exists on Want to, and is its default there; other sorts carry across views.
 * `switching`: moving to Want to from another view swaps the plain default for priority.
 */
export function sortForView(view: LibraryView, current: LibrarySort, switching = true): LibrarySort {
    if (switching && view === "planned" && current === "updated") return "priority";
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
