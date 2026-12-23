import { describe, expect, it } from "vitest";
import { reorderSlots, upsertRow } from "./cache";
import type { Restaurant, RestaurantDetail } from "./types";

const row = (ID: number, name = `R${ID}`): Restaurant => ({
    ID,
    CreatedAt: "",
    UpdatedAt: "",
    name,
    cuisine: "",
    location: "",
    notes: "",
    status: "want_to_try",
    priority: ID,
    rating_override: null,
    rating: null,
    derived_rating: null,
    dish_count: 0,
    rated_count: 0,
    website: "",
    cover: null,
});

describe("reorderSlots", () => {
    it("swaps the given rows among their own places and leaves the rest", () => {
        const list = [row(1), row(2), row(3), row(4)];
        expect(reorderSlots(list, [3, 1]).map((r) => r.ID)).toEqual([3, 2, 1, 4]);
    });
});

describe("upsertRow", () => {
    it("replaces a row in place without its dishes, or appends a new one", () => {
        const detail: RestaurantDetail = { ...row(2, "Renamed"), dishes: [] };
        const replaced = upsertRow([row(1), row(2)], detail);
        expect(replaced.map((r) => r.name)).toEqual(["R1", "Renamed"]);
        expect("dishes" in replaced[1]!).toBe(false);
        expect(upsertRow([row(1)], detail).map((r) => r.ID)).toEqual([1, 2]);
    });
});
