import { VueQueryPlugin, type QueryClient } from "@tanstack/vue-query";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { createApp, effectScope, nextTick, ref, type EffectScope } from "vue";

import { createQueryClient } from "~/api/queryClient";

const api = vi.hoisted(() => ({
    getDietDays: vi.fn(),
    getDietDay: vi.fn(),
}));
vi.mock("./endpoints", () => api);

import { useDietDays, useDietLogsToday } from "./queries";
import { dietKeys } from "./keys";
import type { DietLogsTodayResponse } from "./types";
import { refreshToday } from "~/utils/today";

const flushPromises = () => new Promise<void>((r) => setTimeout(r, 0));

const NOW = new Date(2026, 11, 14, 12, 0, 0);

/** How a day is numbered here: today (Dec 14) is 100, the day before 101. */
const kcalOn = (date: string) => 114 - Number(date.slice(-2));

const dayOf = (kcal: number) => ({ day: { ID: kcal }, totalCalories: kcal }) as unknown as DietLogsTodayResponse;

let qc: QueryClient;
let scope: EffectScope;
function mount<T>(fn: () => T): T {
    const app = createApp({});
    app.use(VueQueryPlugin, { queryClient: qc });
    scope = effectScope();
    return app.runWithContext(() => scope.run(fn)!);
}

beforeEach(() => {
    vi.useFakeTimers({ toFake: ["Date"] });
    vi.setSystemTime(NOW);
    refreshToday();
    api.getDietDays.mockReset().mockImplementation(async (dates: string[]) =>
        dates.map((d) => dayOf(kcalOn(d))),
    );
    api.getDietDay.mockReset().mockResolvedValue(dayOf(-1));
    qc = createQueryClient(() => {});
});
afterEach(() => {
    scope?.stop();
    vi.useRealTimers();
});

describe("useDietDays", () => {
    it("loads every day in one request and fills each day's entry", async () => {
        const res = mount(() => useDietDays([0, 1, 2]));
        expect(res.isPending.value).toBe(true);
        await flushPromises();

        expect(api.getDietDays).toHaveBeenCalledTimes(1);
        expect(api.getDietDays).toHaveBeenCalledWith(["2026-12-14", "2026-12-13", "2026-12-12"]);
        expect(res.isPending.value).toBe(false);
        expect(res.days.value.map((d) => d?.totalCalories)).toEqual([100, 101, 102]);
        expect(qc.getQueryData(dietKeys.days.day("2026-12-13"))).toEqual(dayOf(101));

        const single = mount(() => useDietLogsToday(1));
        await flushPromises();
        expect(single.data.value?.totalCalories).toBe(101);
        expect(api.getDietDay).not.toHaveBeenCalled();
    });

    it("shows a change to a day's entry, as an optimistic patch makes", async () => {
        const res = mount(() => useDietDays([0, 1]));
        await flushPromises();
        qc.setQueryData(dietKeys.days.day("2026-12-14"), dayOf(555));
        await nextTick();
        expect(res.days.value[0]?.totalCalories).toBe(555);
    });

    it("keeps a day that changed while the request was in flight", async () => {
        let answer!: () => void;
        api.getDietDays.mockImplementationOnce(
            (dates: string[]) =>
                new Promise((resolve) => {
                    answer = () => resolve(dates.map((d) => dayOf(kcalOn(d))));
                }),
        );
        const res = mount(() => useDietDays([0, 1]));
        await flushPromises();
        vi.setSystemTime(NOW.getTime() + 1000);
        qc.setQueryData(dietKeys.days.day("2026-12-14"), dayOf(555));
        answer();
        await flushPromises();
        expect(res.days.value.map((d) => d?.totalCalories)).toEqual([555, 101]);
    });

    it("refetches the whole range, not single days, when a day is invalidated", async () => {
        mount(() => useDietDays([0, 1, 2]));
        await flushPromises();
        await qc.invalidateQueries({ queryKey: dietKeys.days.day("2026-12-13") });
        await flushPromises();
        expect(api.getDietDays).toHaveBeenCalledTimes(2);
        expect(api.getDietDay).not.toHaveBeenCalled();

        await qc.invalidateQueries({ queryKey: dietKeys.days.all });
        await flushPromises();
        expect(api.getDietDays).toHaveBeenCalledTimes(3);
        expect(api.getDietDay).not.toHaveBeenCalled();
    });

    it("puts back a day entry that was garbage-collected while the range is cached", async () => {
        const offsets = ref([0, 1]);
        mount(() => useDietDays(offsets));
        await flushPromises();
        scope.stop();
        qc.removeQueries({ queryKey: dietKeys.days.day("2026-12-13"), exact: true });

        const res = mount(() => useDietDays(offsets));
        await flushPromises();
        expect(api.getDietDays).toHaveBeenCalledTimes(1);
        expect(res.days.value.map((d) => d?.totalCalories)).toEqual([100, 101]);
    });

    it("keeps its days when it refetches after the day changes", async () => {
        mount(() => useDietDays([0, 1]));
        await flushPromises();
        vi.setSystemTime(new Date(2026, 11, 15, 4, 1, 0));
        refreshToday();
        api.getDietDays.mockClear();
        await qc.refetchQueries({ queryKey: dietKeys.days.range(["2026-12-14", "2026-12-13"]) });
        expect(api.getDietDays).toHaveBeenCalledWith(["2026-12-14", "2026-12-13"]);
    });
});
