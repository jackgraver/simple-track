import { describe, expect, it } from "vitest";
import { parsePrice, priceLabel } from "./price";

describe("dish prices", () => {
    it("reads what people type", () => {
        expect(parsePrice("14")).toBe(14);
        expect(parsePrice(" $9.5 ")).toBe(9.5);
        expect(parsePrice("9,50")).toBe(9.5);
        expect(parsePrice("")).toBeNull();
        for (const bad of ["abc", "-3", "1.234", "1,000", "100000", "."]) expect(parsePrice(bad)).toBeUndefined();
    });

    it("shows cents only when there are some", () => {
        expect(priceLabel(14)).toBe("$14");
        expect(priceLabel(9.5)).toBe("$9.50");
    });
});
