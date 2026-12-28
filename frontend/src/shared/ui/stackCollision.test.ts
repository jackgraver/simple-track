import { describe, expect, it } from "vitest";
import { pastMiddle } from "./stackCollision";

describe("pastMiddle", () => {
    it.each([
        { name: "short past tall", held: 100, other: 400 },
        { name: "tall past short", held: 400, other: 100 },
        { name: "equal", held: 100, other: 100 },
    ])("$name, moving down: swaps once and stays swapped", ({ held, other }) => {
        const swapAt = other / 2;
        expect(pastMiddle({ top: swapAt - 1, height: held }, { top: held, height: other }, true)).toBeLessThan(0);
        expect(pastMiddle({ top: swapAt + 1, height: held }, { top: held, height: other }, true)).toBeGreaterThan(0);
        expect(pastMiddle({ top: swapAt + 1, height: held }, { top: 0, height: other }, false)).toBeLessThan(0);
    });

    it("moving up swaps when the top edge passes the middle", () => {
        expect(pastMiddle({ top: 201, height: 100 }, { top: 0, height: 400 }, false)).toBeLessThan(0);
        expect(pastMiddle({ top: 199, height: 100 }, { top: 0, height: 400 }, false)).toBeGreaterThan(0);
    });
});
