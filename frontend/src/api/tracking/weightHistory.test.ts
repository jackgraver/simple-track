import type { QueryClient } from "@tanstack/vue-query";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { effectScope, type EffectScope, ref } from "vue";

import { createQueryClient } from "~/api/queryClient";
import type { Ymd } from "~/utils/day";
import type { Span } from "./cache/weight";
import { trackingKeys } from "./keys";

const api = vi.hoisted(() => ({ fetchWeightLogs: vi.fn() }));
vi.mock("~/api/tracking/endpoints", () => api);
vi.mock("~/composables/toast/useToast", () => ({ toast: { push: vi.fn() } }));
const qcRef = vi.hoisted(() => ({ qc: null as unknown }));
vi.mock("@tanstack/vue-query", async (orig) => {
    const real = await orig<typeof import("@tanstack/vue-query")>();
    return { ...real, useQuery: (options: never) => real.useQuery(options, qcRef.qc as never) };
});

import { useWeightHistory } from "./weightHistory";

const all = (["2026-01-05", "2026-02-05", "2026-03-05", "2026-03-09"] as Ymd[]).map((date, i) => ({ ID: i + 1, date, weight_lbs: 180 + i }));
const serve = async ({ from, to }: Span) => ({
    logs: all.filter((l) => l.date >= from && l.date <= to).reverse(),
    first: all[0]!.date,
    latest: all[3]!,
});
const flush = () => vi.advanceTimersByTimeAsync(10);
const asked = () => api.fetchWeightLogs.mock.calls.map(([s]) => `${s.from}..${s.to}`);

const march: Span = { from: "2026-03-01", to: "2026-03-10" };
const year: Span = { from: "2026-01-01", to: "2026-03-10" };

let qc: QueryClient;
let scope: EffectScope;
beforeEach(() => {
    vi.useFakeTimers();
    api.fetchWeightLogs.mockReset().mockImplementation(serve);
    qc = createQueryClient(vi.fn());
    qcRef.qc = qc;
    scope = effectScope();
});
afterEach(() => {
    scope.stop();
    qc.clear();
    vi.useRealTimers();
});

describe("useWeightHistory", () => {
    it("asks for the range, then only for what a wider one misses, and nothing for a loaded one", async () => {
        const want = ref(march);
        const history = scope.run(() => useWeightHistory(want))!;
        await flush();
        expect(asked()).toEqual(["2026-03-01..2026-03-10"]);
        expect(history.logs.value).toHaveLength(2);

        want.value = year;
        await flush();
        expect(asked()).toEqual(["2026-03-01..2026-03-10", "2026-01-01..2026-02-28"]);
        expect(history.logs.value.map((l) => l.ID)).toEqual([4, 3, 2, 1]);

        for (const loaded of [march, { from: "2026-01-20", to: "2026-02-10" } as Span, year]) {
            want.value = loaded;
            await flush();
            expect(history.loaded.value).toBe(true);
        }
        expect(asked()).toHaveLength(2);
    });

    it("loads the range picked while an earlier one is on its way", async () => {
        const want = ref(march);
        const history = scope.run(() => useWeightHistory(want))!;
        want.value = year;
        await flush();
        expect(history.loaded.value).toBe(true);
        expect(history.logs.value).toHaveLength(4);
    });

    it("loads a day outside the range too, without the days between", async () => {
        const day = ref<Ymd>("2026-03-09");
        const history = scope.run(() => useWeightHistory({ from: "2026-02-01", to: "2026-02-10" }, day))!;
        await flush();
        expect(asked()).toEqual(["2026-02-01..2026-02-10", "2026-03-09..2026-03-09"]);
        expect(history.logs.value.map((l) => l.ID)).toEqual([2]);
        expect(history.logOn("2026-03-09")?.ID).toBe(4);

        day.value = "2026-02-05";
        await flush();
        expect(asked()).toHaveLength(2);
    });

    it("another page with a loaded range sends nothing", async () => {
        scope.run(() => useWeightHistory(year));
        await flush();
        const other = scope.run(() => useWeightHistory(march))!;
        await flush();
        expect(other.logs.value).toHaveLength(2);
        expect(asked()).toHaveLength(1);
    });

    it("refetches everything loaded, in one request, after a write", async () => {
        const want = ref(march);
        scope.run(() => useWeightHistory(want));
        await flush();
        want.value = year;
        await flush();
        want.value = march;
        api.fetchWeightLogs.mockClear();
        await qc.invalidateQueries({ queryKey: trackingKeys.weight });
        await flush();
        expect(asked()).toEqual(["2026-01-01..2026-03-10"]);
    });

    it("keeps what it has when a wider range fails, and loads it on retry", async () => {
        const want = ref(march);
        const history = scope.run(() => useWeightHistory(want))!;
        await flush();
        api.fetchWeightLogs.mockRejectedValue(new Error("boom"));
        want.value = year;
        await vi.advanceTimersByTimeAsync(60_000);
        expect(history.isError.value).toBe(true);
        const tries = asked().length;
        await vi.advanceTimersByTimeAsync(60_000);
        expect(asked()).toHaveLength(tries);

        want.value = march;
        await flush();
        expect(history.isError.value).toBe(false);
        expect(history.logs.value).toHaveLength(2);

        api.fetchWeightLogs.mockImplementation(serve);
        want.value = year;
        await flush();
        expect(history.loaded.value).toBe(true);
    });
});
