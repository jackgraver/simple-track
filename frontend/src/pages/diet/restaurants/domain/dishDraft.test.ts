import { describe, expect, it } from "vitest";
import { dishFromDraft, emptyDraft, hasDish } from "./dishDraft";

describe("dishFromDraft", () => {
    it("trims the name and parses the price", () => {
        expect(dishFromDraft({ name: " Soup ", rating: 4, price: "$9.5" })).toEqual({ name: "Soup", rating: 4, price: 9.5 });
        expect(dishFromDraft({ name: "Soup", rating: null, price: "" })).toEqual({ name: "Soup", rating: null, price: null });
    });
    it("is null without a name or with a bad price", () => {
        expect(dishFromDraft(emptyDraft())).toBeNull();
        expect(dishFromDraft({ name: "Soup", rating: 4, price: "abc" })).toBeNull();
    });
});

it("hasDish ignores case and outer spaces", () => {
    expect(hasDish([{ name: "Soup" }], " soup ")).toBe(true);
    expect(hasDish([{ name: "Soup" }], "Salad")).toBe(false);
});
