import { describe, expect, it } from "vitest";
import type { CatalogEntry, LookupResult } from "~/api/media/types";
import {
    type AddDraft,
    addLabel,
    clearDraft,
    DRAFT_KEY,
    DRAFT_TTL_MS,
    failedLabel,
    groupCandidates,
    lengthLabel,
    loadDraft,
    saveDraft,
    subtitle,
    typeOrder,
} from "./addFlow";

function entry(over: Partial<CatalogEntry>): CatalogEntry {
    return {
        ID: 1, type: "movie", title: "Dune", creator: "", release_year: 2021, genres: "", cover_url: "", synopsis: "",
        length: null, source: "", external_id: "", created_by: 1, can_edit_catalog: false, CreatedAt: "", UpdatedAt: "",
        saved_id: null, ...over,
    } as CatalogEntry;
}

function online(over: Partial<LookupResult>): LookupResult {
    return { type: "movie", source: "tmdb", external_id: "movie/1", title: "Dune", creator: "", release_year: 2021, synopsis: "", genres: "", cover_url: "", length: null, ...over };
}

describe("groupCandidates", () => {
    it("puts your saves first, then one group per type, catalog before online", () => {
        const groups = groupCandidates(
            [entry({ ID: 1 }), entry({ ID: 2, saved_id: 9 }), entry({ ID: 3, type: "book" })],
            [online({ external_id: "movie/5" }), online({ type: "anime", source: "anilist", external_id: "7" })],
            ["anime", "movie", "book"],
        );
        expect(groups.map((g) => [g.id, g.items.map((c) => c.key)])).toEqual([
            ["saved", ["c2"]],
            ["anime", ["oanilist:7"]],
            ["movie", ["c1", "otmdb:movie/5"]],
            ["book", ["c3"]],
        ]);
        expect(groups.map((g) => g.label)).toEqual(["On your list", "Anime", "Movies", "Books"]);
    });

    it("drops online matches the catalog already holds, and repeats", () => {
        const groups = groupCandidates(
            [entry({ source: "tmdb", external_id: "movie/1" })],
            [online({}), online({ external_id: "movie/2" }), online({ external_id: "movie/2" })],
        );
        expect(groups[0].items.map((c) => c.key)).toEqual(["c1", "otmdb:movie/2"]);
    });

    it("leaves out empty groups and untyped results", () => {
        expect(groupCandidates([], [])).toEqual([]);
        expect(groupCandidates(undefined, [online({ type: undefined })])).toEqual([]);
    });
});

describe("typeOrder", () => {
    it("puts the types you add most first, ties in the usual order", () => {
        expect(typeOrder({ anime: 12, book: 3, tv: 3 }).slice(0, 4)).toEqual(["anime", "tv", "book", "movie"]);
        expect(typeOrder()[0]).toBe("movie");
    });
});

describe("labels", () => {
    it("formats the subtitle, length and button", () => {
        expect(subtitle({ year: 2024, creator: "Denis Villeneuve" })).toBe("2024 · Denis Villeneuve");
        expect(subtitle({ year: null, creator: "" })).toBe("");
        expect(lengthLabel("movie", 166)).toBe("166 minutes");
        expect(lengthLabel("book", null)).toBe("");
        expect(addLabel("planned")).toBe("Add to Want to");
        expect(addLabel("completed")).toBe("Add as Completed");
        expect(failedLabel(["anime"])).toBe("anime");
        expect(failedLabel(["anime", "comic", "book"])).toBe("anime, comics and books");
    });
});

describe("draft", () => {
    function memory(): Storage {
        const m = new Map<string, string>();
        return {
            getItem: (k) => m.get(k) ?? null,
            setItem: (k, v) => void m.set(k, v),
            removeItem: (k) => void m.delete(k),
            clear: () => m.clear(),
            key: () => null,
            get length() {
                return m.size;
            },
        };
    }
    const draft: AddDraft = {
        filter: "all",
        type: "movie",
        q: "dune",
        step: { kind: "picked", candidate: { kind: "online", key: "otmdb:movie/1", type: "movie", result: online({}) } },
        status: "completed",
        rating: 4.5,
        progress: "",
        finishedAt: "2026-12-16",
        manual: { title: "", creator: "", year: "" },
    };

    it("restores what was saved within ten minutes", () => {
        const s = memory();
        saveDraft(s, draft, 1_000);
        expect(loadDraft(s, 1_000 + DRAFT_TTL_MS - 1)).toEqual(draft);
    });

    it("drops an expired draft", () => {
        const s = memory();
        saveDraft(s, draft, 1_000);
        expect(loadDraft(s, 1_000 + DRAFT_TTL_MS)).toBeNull();
        expect(s.getItem(DRAFT_KEY)).toBeNull();
    });

    it("drops a draft it can't read", () => {
        const s = memory();
        s.setItem(DRAFT_KEY, "{not json");
        expect(loadDraft(s)).toBeNull();
        expect(s.getItem(DRAFT_KEY)).toBeNull();
    });

    it("doesn't keep a blank search, and clears on request", () => {
        const s = memory();
        saveDraft(s, draft, 1_000);
        saveDraft(s, { ...draft, q: " ", step: { kind: "search" } }, 2_000);
        expect(s.getItem(DRAFT_KEY)).toBeNull();
        saveDraft(s, draft, 1_000);
        clearDraft(s);
        expect(loadDraft(s, 1_000)).toBeNull();
    });
});
