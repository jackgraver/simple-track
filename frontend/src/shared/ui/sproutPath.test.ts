import { describe, expect, it } from "vitest";
import { sproutPath, sproutStart, type Sprout } from "./sproutPath";

const base: Sprout = { side: "right", neck: 4, width: 228, height: 170, rowTop: 0, rowBottom: 40 };
const commands = (d: string) => d.replace(/[^A-Z]/g, "");
const xs = (d: string) => [...d.matchAll(/(-?[\d.]+) -?[\d.]+/g)].map((m) => Number(m[1]));

describe("sproutPath", () => {
    it("keeps the same commands wherever the row is, so the browser can animate between outlines", () => {
        const shapes = [base, { ...base, rowTop: 90, rowBottom: 130 }, { ...base, rowTop: 130, rowBottom: 170 }, { ...base, height: 50 }];
        const all = shapes.flatMap((s) => [sproutPath(s), sproutPath(s, 1), sproutStart(s), sproutStart(s, 1)]);
        expect(new Set(all.map(commands)).size).toBe(1);
        expect(all.join()).not.toContain("NaN");
    });

    it("begins at the row's own edges, for the line and the fill alike", () => {
        for (const inset of [0, 1]) {
            const d = sproutPath(base, inset);
            expect(d.startsWith("M0 0 ")).toBe(true);
            expect(d.endsWith("L0 40 Z")).toBe(true);
        }
    });

    it("mirrors for a panel on the left, and starts beside the row there", () => {
        const left: Sprout = { ...base, side: "left" };
        const mirrored = xs(sproutPath(base)).map((x) => base.width - x);
        xs(sproutPath(left)).forEach((x, i) => expect(x).toBeCloseTo(mirrored[i] ?? NaN, 1));
        expect(Math.min(...xs(sproutStart(left)))).toBe(base.width - 8);
    });
});
