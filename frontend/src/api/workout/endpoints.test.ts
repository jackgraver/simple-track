import { beforeEach, describe, expect, it, vi } from "vitest";

const http = vi.hoisted(() => ({
    apiGET: vi.fn(),
    apiPOST: vi.fn(),
    apiPUT: vi.fn(),
    apiPATCH: vi.fn(),
    apiDELETE: vi.fn(),
}));
vi.mock("~/api/client", () => http);

import * as endpoints from "./endpoints";

const DATE = "2026-03-08" as const;

beforeEach(() => {
    vi.clearAllMocks();
    http.apiPOST.mockResolvedValue({ exercise: {}, block: {} });
});

describe("requests about one workout day", () => {
    it("name it by date, never by an offset from today", async () => {
        await endpoints.getWorkoutDay(DATE);
        await endpoints.switchWorkoutPlan(DATE, [1]);
        await endpoints.addExerciseToDay(DATE, 7);
        await endpoints.addLogBlock(DATE, "cardio");
        await endpoints.removeExerciseFromDay(DATE, 7);

        const params = { params: { date: DATE } };
        expect(http.apiGET.mock.calls).toEqual([["/workout/logs/previous", params]]);
        expect(http.apiPATCH.mock.calls).toEqual([["/workout/logs/switch-plan", { plan_ids: [1] }, params]]);
        expect(http.apiPOST.mock.calls).toEqual([
            ["/workout/exercises/add", { exercise_id: 7 }, params],
            ["/workout/logs/blocks", { type: "cardio" }, params],
        ]);
        expect(http.apiDELETE.mock.calls).toEqual([["/workout/exercises/remove", { data: { exercise_id: 7 }, ...params }]]);
    });
});
