import { describe, expect, it } from "vitest";
import { DEFAULT_MEDIA_LIST_STATE, loadMediaListState, MEDIA_LIST_STATE_TTL_MS, saveMediaListState } from "./listState";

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
        const state = { ...DEFAULT_MEDIA_LIST_STATE, status: "planned" as const, sort: "priority" as const, search: "dune" };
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
});
