import { QueryClient, VueQueryPlugin } from "@tanstack/vue-query";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { createApp, effectScope, nextTick, ref, type EffectScope } from "vue";

import {
    SEARCH_DEBOUNCE_MS,
    SEARCH_SLOW_MS,
    normalizeSearchText,
    searchParams,
    useDebouncedSearchText,
    useServerSearch,
    useServerSearchPages,
} from "./useServerSearch";

let qc: QueryClient;
let scope: EffectScope;
let app: ReturnType<typeof createApp>;

/** Run a composable inside an app that provides the query client (vue-query injects it). */
function setup<T>(fn: () => T): T {
    return app.runWithContext(() => scope.run(fn)!);
}

const flush = () => vi.advanceTimersByTimeAsync(0);

beforeEach(() => {
    vi.useFakeTimers();
    qc = new QueryClient({ defaultOptions: { queries: { retry: false } } });
    app = createApp({});
    app.use(VueQueryPlugin, { queryClient: qc });
    scope = effectScope();
});
afterEach(() => {
    scope.stop();
    qc.clear();
    vi.useRealTimers();
});

describe("normalizeSearchText / searchParams", () => {
    it("trims, collapses spaces and lowercases", () => {
        expect(normalizeSearchText("  Bench   PRESS ")).toBe("bench press");
    });
    it("omits empty values, caps the limit and joins exclude", () => {
        expect(searchParams({ q: "" })).toEqual({});
        expect(searchParams({ q: "row", limit: 500, offset: 40, exclude: [3, 1] })).toEqual({
            q: "row",
            limit: 50,
            offset: 40,
            exclude: "3,1",
        });
    });
});

describe("useDebouncedSearchText", () => {
    it("settles after the pause, ignores whitespace-only changes, clears at once", async () => {
        const text = ref("");
        const q = effectScope().run(() => useDebouncedSearchText(text))!;
        text.value = "ben";
        await nextTick();
        vi.advanceTimersByTime(SEARCH_DEBOUNCE_MS - 1);
        text.value = "Bench";
        await nextTick();
        vi.advanceTimersByTime(SEARCH_DEBOUNCE_MS - 1);
        expect(q.value).toBe("");
        vi.advanceTimersByTime(1);
        expect(q.value).toBe("bench");
        text.value = "";
        await nextTick();
        expect(q.value).toBe("");
    });
    it("waits as long as the text it just got calls for", async () => {
        const text = ref("");
        const q = effectScope().run(() => useDebouncedSearchText(text, () => (text.value === "hi" ? 700 : SEARCH_DEBOUNCE_MS)))!;
        text.value = "hi";
        await nextTick();
        vi.advanceTimersByTime(699);
        expect(q.value).toBe("");
        vi.advanceTimersByTime(1);
        expect(q.value).toBe("hi");
        text.value = "hip";
        await nextTick();
        vi.advanceTimersByTime(SEARCH_DEBOUNCE_MS);
        expect(q.value).toBe("hip");
    });
});

describe("useServerSearch", () => {
    it("fetches the empty query at once, then only the settled text", async () => {
        const fetch = vi.fn(async (q: string) => [q]);
        const text = ref("");
        const s = setup(() => useServerSearch({ key: ["t"], text, fetch }));
        await flush();
        expect(fetch).toHaveBeenCalledTimes(1);
        expect(fetch.mock.calls[0]![0]).toBe("");
        expect(s.data.value).toEqual([""]);

        text.value = "c";
        await nextTick();
        text.value = "ch";
        await nextTick();
        text.value = "chiken";
        await vi.advanceTimersByTimeAsync(SEARCH_DEBOUNCE_MS);
        expect(fetch.mock.calls.map((c) => c[0])).toEqual(["", "chiken"]);
        expect(s.data.value).toEqual(["chiken"]);
        expect(qc.getQueryData(["t", "chiken"])).toEqual(["chiken"]);
    });

    it("keeps the previous results, dims after 300ms and aborts a superseded request", async () => {
        const signals: AbortSignal[] = [];
        const pending: Array<(v: string[]) => void> = [];
        const fetch = vi.fn((q: string, signal: AbortSignal) => {
            signals.push(signal);
            if (!q) return Promise.resolve(["recent"]);
            return new Promise<string[]>((resolve) => pending.push(resolve));
        });
        const text = ref("");
        const s = setup(() => useServerSearch({ key: ["t"], text, fetch }));
        await flush();
        expect(s.data.value).toEqual(["recent"]);

        text.value = "ap";
        await vi.advanceTimersByTimeAsync(SEARCH_DEBOUNCE_MS);
        expect(s.data.value).toEqual(["recent"]); // never blanks
        expect(s.isSearching.value).toBe(true);
        expect(s.isSlow.value).toBe(false);
        await vi.advanceTimersByTimeAsync(SEARCH_SLOW_MS);
        expect(s.isSlow.value).toBe(true);

        text.value = "apple";
        await vi.advanceTimersByTimeAsync(SEARCH_DEBOUNCE_MS);
        expect(signals[1]!.aborted).toBe(true);
        pending[1]!(["apple"]);
        await flush();
        expect(s.data.value).toEqual(["apple"]);
        expect(s.isSlow.value).toBe(false);
        expect(s.isSearching.value).toBe(false);
    });

    it("stays off below minLength and returns no data there", async () => {
        const fetch = vi.fn(async (q: string) => [q]);
        const text = ref("a");
        const s = setup(() => useServerSearch({ key: ["t"], text, fetch, minLength: 2, debounceMs: 0 }));
        await vi.advanceTimersByTimeAsync(10);
        expect(fetch).not.toHaveBeenCalled();
        text.value = "ab";
        await vi.advanceTimersByTimeAsync(10);
        expect(s.data.value).toEqual(["ab"]);
        text.value = "a";
        await vi.advanceTimersByTimeAsync(10);
        expect(s.data.value).toBeUndefined();
    });
});

describe("useServerSearchPages", () => {
    it("pages by offset until a short page or the total", async () => {
        const all = Array.from({ length: 5 }, (_, i) => i);
        const fetch = vi.fn(async (_q: string, offset: number, limit: number) => ({
            rows: all.slice(offset, offset + limit),
            total: all.length,
        }));
        const s = setup(() =>
            useServerSearchPages({
                key: ["p"],
                text: "",
                limit: 2,
                fetch,
                items: (p: { rows: number[] }) => p.rows,
                total: (p) => p.total,
            }),
        );
        await flush();
        expect(s.items.value).toEqual([0, 1]);
        await s.fetchNextPage();
        await s.fetchNextPage();
        await flush();
        expect(s.items.value).toEqual([0, 1, 2, 3, 4]);
        expect(fetch.mock.calls.map((c) => c[1])).toEqual([0, 2, 4]);
        expect(s.hasNextPage.value).toBe(false);
    });
});
