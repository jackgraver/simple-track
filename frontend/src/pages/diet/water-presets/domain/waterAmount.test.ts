import { describe, expect, it } from "vitest";
import { parseAmount, parseSize } from "./waterAmount";

describe("parseAmount", () => {
    it("reads a positive number, ignoring spaces", () => {
        expect(parseAmount("24")).toBe(24);
        expect(parseAmount(" 1 892.7 ")).toBe(1892.7);
    });
    it.each(["", "0", "-5", "abc"])("refuses %j", (text) => {
        expect(parseAmount(text)).toBeNull();
    });
});

describe("parseSize", () => {
    it("trims the name", () => {
        expect(parseSize(" Large bottle ", "24")).toEqual({ name: "Large bottle", amount: 24 });
    });
    it("asks for the name first, then the amount", () => {
        expect(parseSize("   ", "0")).toEqual({ error: "Name is required" });
        expect(parseSize("Large bottle", "0")).toEqual({ error: "Enter a valid amount" });
    });
});
