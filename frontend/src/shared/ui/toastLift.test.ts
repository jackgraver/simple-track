import { describe, expect, it } from "vitest";
import { liftAbove } from "./toastLift";

describe("liftAbove", () => {
    it("lifts the toast above a button at the bottom of the screen", () => {
        expect(liftAbove({ top: 780, bottom: 824 }, 844)).toBe(72);
    });

    it("leaves it for a button the toast can't reach, or one scrolled off screen", () => {
        expect(liftAbove({ top: 400, bottom: 444 }, 844)).toBeNull();
        expect(liftAbove({ top: 900, bottom: 944 }, 844)).toBeNull();
    });
});
