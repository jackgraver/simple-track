import { describe, expect, it } from "vitest";
import {
    DEFAULT_MEDIA_LIST_STATE,
    libraryParams,
    loadMediaListState,
    loadUpNextType,
    MEDIA_LIST_STATE_TTL_MS,
    saveMediaListState,
    saveUpNextType,
    sortForView,
} from "./listState";

function memoryStorage(): Storage {
    const m = new Map<string, string>();
    return {
        get length() { return m.size; },
        clear: () => m.clear(),
        getItem: (k) => m.get(k) ?? null,
        key: (i) => [...m.keys()][i] ?? null,
        removeItem: (k) => void m.delete(k),
        setItem: (k, v) => void m.set(k, v),
    };
}

describe("media list state", () => {
    it("restores what was saved, until it goes stale", () => {
        const s = memoryStorage();
        const state = { ...DEFAULT_MEDIA_LIST_STATE, view: "planned" as const, sort: "priority" as const, search: "dune" };
        saveMediaListState(state, 1000, s);
        expect(loadMediaListState(1000 + MEDIA_LIST_STATE_TTL_MS, s)).toEqual(state);
        expect(loadMediaListState(1001 + MEDIA_LIST_STATE_TTL_MS, s)).toEqual(DEFAULT_MEDIA_LIST_STATE);
    });

    it("falls back to the default on nothing saved or junk", () => {
        const s = memoryStorage();
        expect(loadMediaListState(0, s)).toEqual(DEFAULT_MEDIA_LIST_STATE);
        s.setItem("media:list-state", "{not json");
        expect(loadMediaListState(0, s)).toEqual(DEFAULT_MEDIA_LIST_STATE);
    });

    it("starts over on state saved by the old status-tab page", () => {
        const s = memoryStorage();
        s.setItem("media:list-state", JSON.stringify({ at: 0, state: { status: "planned", view: "on_hold" } }));
        expect(loadMediaListState(0, s)).toEqual(DEFAULT_MEDIA_LIST_STATE);
    });
});

describe("library views", () => {
    it("maps each view to its list query", () => {
        expect(libraryParams({ view: "archive", type: "book", sort: "updated" }, " dune ")).toEqual({
            status: "on_hold,dropped",
            type: "book",
            q: "dune",
            sort: "updated",
        });
        expect(libraryParams({ view: "favorites", type: "", sort: "rating" }, "")).toEqual({
            favorite: true,
            type: undefined,
            q: undefined,
            sort: "rating",
        });
    });

    it("uses priority on Want to only", () => {
        expect(sortForView("planned", "updated")).toBe("priority");
        expect(sortForView("planned", "title")).toBe("title");
        expect(sortForView("all", "priority")).toBe("updated");
    });

    it("remembers the Up next chip", () => {
        const s = memoryStorage();
        expect(loadUpNextType(s)).toBe("");
        saveUpNextType("book", s);
        expect(loadUpNextType(s)).toBe("book");
    });
});
