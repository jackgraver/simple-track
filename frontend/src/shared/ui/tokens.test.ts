import { readFileSync } from "node:fs";
import { fileURLToPath } from "node:url";
import { describe, expect, it } from "vitest";
import { contrast, over, parseColor, resolve, themes, zIndexes, type Rgba } from "./tokens";

const css = readFileSync(fileURLToPath(new URL("../../style.css", import.meta.url)), "utf8");
const { dark, light } = themes(css);
const colorTokens = Object.keys(dark).filter((k) => k.startsWith("--color-") && k !== "--color-*");

const SAME_IN_BOTH_THEMES = ["on-solid", "on-primary", "avatar-a", "avatar-b", "avatar-shade"];

const TONES = ["accent", "success", "warn", "danger", "info"];

const PAIRS: [fg: string, bg: string, min: number][] = [
    ...["canvas", "surface", "surface-2", "surface-3"].map((bg): [string, string, number] => ["fg", bg, 4.5]),
    ...["canvas", "surface", "surface-2"].map((bg): [string, string, number] => ["fg-muted", bg, 4.5]),
    ["fg-subtle", "surface", 3],
    ...["saturated", "trans", "mono", "poly", "unspecified"].map((k): [string, string, number] => [`fat-${k}`, "surface-3", 3]),
    ["on-primary", "primary", 4.5],
    ["fg-inverse", "fg", 4.5],
    ...TONES.flatMap((t) => ["canvas", "surface", "surface-2"].map((bg): [string, string, number] => [t, `${t}-soft/${bg}`, 4.5])),
];

describe.each([
    ["dark", dark],
    ["light", light],
])("%s theme", (_theme, vars) => {
    const color = (name: string): Rgba => {
        const [top, bottom] = name.split("/");
        const c = parseColor(resolve(vars[`--color-${top}`], vars));
        return bottom ? over(c, color(bottom)) : c.a < 1 ? over(c, color("canvas")) : c;
    };

    it("every colour token resolves to a colour", () => {
        for (const t of colorTokens) expect(() => parseColor(resolve(vars[t], vars)), t).not.toThrow();
    });

    it.each(PAIRS)("%s on %s reaches %s:1", (fg, bg, min) => {
        expect(contrast(color(fg), color(bg))).toBeGreaterThanOrEqual(min);
    });
});

describe("tokens", () => {
    it("are kebab-case", () => {
        for (const t of colorTokens) expect(t).toMatch(/^--color-[a-z0-9]+(?:-[a-z0-9]+)*$/);
    });

    it("flip with the theme, except the ones meant to stay", () => {
        const same = colorTokens.filter((t) => resolve(dark[t], dark) === resolve(light[t], light)).map((t) => t.slice("--color-".length));
        expect(same.sort()).toEqual([...SAME_IN_BOTH_THEMES].sort());
    });

    it("stack z-index layers in order", () => {
        const z = zIndexes(css);
        const order = ["z-raised", "z-nav", "z-overlay", "z-popover", "z-toast"];
        expect(Object.keys(z).sort()).toEqual([...order].sort());
        for (let i = 1; i < order.length; i++) expect(z[order[i]], order[i]).toBeGreaterThan(z[order[i - 1]]);
    });
});
