import { beforeEach, describe, expect, it, vi } from "vitest";

const http = vi.hoisted(() => ({ api: { get: vi.fn(), post: vi.fn(), put: vi.fn(), delete: vi.fn() } }));
vi.mock("~/api/client", () => http);

import * as endpoints from "./endpoints";
import type { Meal } from "./types";

const DATE = "2026-03-08";
const MEAL: Meal = { ID: 0, name: "Lunch", items: [] };

beforeEach(() => {
    for (const fn of Object.values(http.api)) fn.mockReset().mockResolvedValue({ data: {} });
});

/** Every URL, param and body sent, as text. */
function sent(): string {
    return JSON.stringify(
        Object.values(http.api).flatMap((fn) =>
            fn.mock.calls.map(([url, body, config]) => {
                const params = body?.params ?? config?.params;
                return [url, body, params instanceof URLSearchParams ? params.toString() : params];
            }),
        ),
    );
}

describe("diet requests about a day", () => {
    it("read days and months by name", async () => {
        await endpoints.getDietDay(DATE);
        await endpoints.getDietDays([DATE, "2026-03-07"]);
        await endpoints.getMonthPlannedSummary("2026-03");

        const [day, days, month] = http.api.get.mock.calls;
        expect(day).toEqual(["/diet/logs/today", { params: { date: DATE } }]);
        expect(days![0]).toBe("/diet/logs/days");
        expect(days![1].params.toString()).toBe("date=2026-03-08&date=2026-03-07");
        expect(month).toEqual(["/diet/logs/month-planned-summary", { params: { month: "2026-03" } }]);
    });

    it("write to the date they name, never to an offset from today", async () => {
        await endpoints.quickLog({ name: "Snack", calories: 1, protein: 0, carbs: 0, fat: 0, fiber: 0, date: DATE });
        await endpoints.quickLog({ name: "Snack", calories: 1, protein: 0, carbs: 0, fat: 0, fiber: 0, date: DATE, replace_client_ids: ["c1"] });
        expect(http.api.post).toHaveBeenLastCalledWith(expect.any(String), expect.objectContaining({ replace_client_ids: ["c1"] }));
        await endpoints.addPlannedMealFromSaved(5, DATE, "c1");
        await endpoints.reorderPlannedMeals([{ id: 1 }, { client_id: "c1" }], DATE);
        await endpoints.setPlannedMealSkipped(9, true, DATE);
        await endpoints.createMeal(MEAL, { date: DATE });
        for (const [url, body] of http.api.post.mock.calls) expect(body, url).toMatchObject({ date: DATE });

        await endpoints.deletePlannedMeal({ id: 9 }, DATE);
        await endpoints.deletePlannedMeal({ client_id: "c1" }, DATE);
        expect(http.api.delete.mock.calls[0]![1]).toEqual({ data: { planned_meal_id: 9, date: DATE } });
        expect(http.api.delete.mock.calls[1]![1]).toEqual({ data: { client_id: "c1", date: DATE } });

        await endpoints.copyPlannedPairs([{ from_date: DATE, to_date: "2026-03-09" }], "skip");
        expect(http.api.post).toHaveBeenLastCalledWith("/diet/meals/planned/copy", {
            pairs: [{ from_date: DATE, to_date: "2026-03-09" }],
            mode: "skip",
        });
        expect(sent()).not.toContain("offset");
    });

    it("always name the day row when logging or editing a meal", async () => {
        await endpoints.logPlannedMeal(3, 7);
        await endpoints.logEditedMeal(MEAL, { dayId: 7 });
        await endpoints.updateLoggedMeal(MEAL, 3, { dayId: 7 });
        for (const [url, body] of http.api.post.mock.calls) expect(body, url).toMatchObject({ day_id: 7 });
    });
});
