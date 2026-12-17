import { describe, expect, it } from "vitest";
import { browseCount, browseQuery, libraryParams, loadUpNextType, readBrowse, saveUpNextType, sortForView } from "./listState";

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

describe("browse state in the URL", () => {
    it("reads the view, type and sort, defaulting the sort per view", () => {
        expect(readBrowse({})).toEqual({ view: null, type: "", sort: "updated" });
        expect(readBrowse({ view: "planned" })).toEqual({ view: "planned", type: "", sort: "priority" });
        expect(readBrowse({ view: "planned", sort: "updated" })).toEqual({ view: "planned", type: "", sort: "updated" });
        expect(readBrowse({ view: "completed", type: "book", sort: "rating", q: "x" })).toEqual({ view: "completed", type: "book", sort: "rating" });
    });

    it("ignores values it doesn't know, and priority off Want to", () => {
        expect(readBrowse({ view: "on_hold", type: "vinyl", sort: "random" })).toEqual({ view: null, type: "", sort: "updated" });
        expect(readBrowse({ view: "all", sort: "priority" })).toEqual({ view: "all", type: "", sort: "updated" });
    });

    it("writes only what differs from the default, and nothing for the dashboard", () => {
        expect(browseQuery({ view: null, type: "book", sort: "title" })).toEqual({});
        expect(browseQuery({ view: "planned", type: "", sort: "priority" })).toEqual({ view: "planned" });
        expect(browseQuery({ view: "all", type: "movie", sort: "rating" })).toEqual({ view: "all", type: "movie", sort: "rating" });
        for (const q of [{ view: "planned" }, { view: "completed", type: "anime", sort: "title" }] as Record<string, string>[]) expect(browseQuery(readBrowse(q))).toEqual(q);
    });
});

describe("browse count", () => {
    it("counts matches where you're searching, or items when not", () => {
        expect(browseCount(3, "all", true)).toBe("3 matches on your list");
        expect(browseCount(1, "completed", true)).toBe("1 match in Completed");
        expect(browseCount(1, "planned", false)).toBe("1 item");
        expect(browseCount(0, "archive", false)).toBe("0 items");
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
        expect(sortForView("planned", "updated", false)).toBe("updated");
    });

    it("remembers the Up next chip", () => {
        const s = memoryStorage();
        expect(loadUpNextType(s)).toBe("");
        saveUpNextType("book", s);
        expect(loadUpNextType(s)).toBe("book");
    });
});
