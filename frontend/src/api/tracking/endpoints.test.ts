import { afterEach, expect, it, vi } from "vitest";

const client = vi.hoisted(() => ({ apiGET: vi.fn(), apiPOST: vi.fn(), apiPUT: vi.fn(), apiPATCH: vi.fn(), apiDELETE: vi.fn() }));
vi.mock("~/api/client", () => client);

import { fetchWaterLogs, saveSteps, saveWater, saveWeight } from "./endpoints";

afterEach(() => vi.clearAllMocks());

it("names the day in every tracking request, never an offset", async () => {
    client.apiPOST.mockResolvedValue({ log: {} });
    client.apiGET.mockResolvedValue({ logs: [] });
    const date = "2026-01-15";
    await saveWeight(date, 180);
    await saveSteps(date, 9000);
    await saveWater(date, 16, undefined, "c1");
    await fetchWaterLogs(date);
    expect(client.apiPOST.mock.calls).toEqual([
        ["/tracking/weight", { date, weight_lbs: 180 }],
        ["/tracking/steps", { date, steps: 9000 }],
        ["/tracking/water", { date, amount_oz: 16, client_id: "c1" }],
    ]);
    expect(client.apiGET).toHaveBeenCalledWith("/tracking/water", { params: { date } });
});
