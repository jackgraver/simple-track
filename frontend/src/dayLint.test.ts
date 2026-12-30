import { fileURLToPath } from "node:url";
import { ESLint } from "eslint";
import { beforeAll, describe, expect, it } from "vitest";

const RULE = "day/no-day-as-moment";
const eslint = new ESLint({ cwd: fileURLToPath(new URL("..", import.meta.url)) });

const HEAD = `import type { Ymd } from "~/utils/day";
declare const day: Ymd; declare const maybe: Ymd | null; declare const row: { date: Ymd; created_at: string }; declare const text: string; declare const now: Date;
`;

/** Lints as if `code` were in `filePath`, which must be a real file for its types to load. */
async function reports(code: string, filePath: string): Promise<number> {
    const [result] = await eslint.lintText(code, { filePath });
    expect(result!.messages.filter((m) => m.fatal)).toEqual([]);
    return result!.messages.filter((m) => m.ruleId === RULE).length;
}

describe(RULE, { timeout: 60_000 }, () => {
    beforeAll(() => eslint.calculateConfigForFile("src/utils/today.ts"));

    it.each([
        "new Date(day)",
        "new Date(maybe!)",
        "new Date(maybe ?? '')",
        "new Date(row.date)",
        "new Date('2026-12-07')",
        "new Date(`${day}T00:00:00Z`)",
        "new Date(`${text}T12:00:00`)",
        "Date.parse(day)",
        "Date.parse(`${day}T00:00:00Z`)",
        "now.toISOString().slice(0, 10)",
        "now.toISOString().substring(0, 10)",
        "now.toISOString().split('T')[0]",
    ])("reports %s", async (expr) => {
        expect(await reports(`${HEAD}export const x = ${expr};`, "src/utils/today.ts")).toBe(1);
    });

    it.each([
        "new Date()",
        "new Date(row.created_at)",
        "new Date('2026-12-07T10:00:00Z')",
        "new Date(2026, 11, 7)",
        "new Date(now.getTime())",
        "Date.parse(text)",
        "now.toISOString()",
        "text.slice(0, 10)",
    ])("allows %s", async (expr) => {
        expect(await reports(`${HEAD}export const x = ${expr};`, "src/utils/today.ts")).toBe(0);
    });

    it("sees types in Vue files", async () => {
        const vue = (expr: string) => `<script setup lang="ts">\n${HEAD}const x = ${expr};\n</script>\n\n<template><p>{{ x }}</p></template>\n`;
        expect(await reports(vue("new Date(day)"), "src/pages/gym/steps/index.vue")).toBe(1);
        expect(await reports(vue("new Date(row.created_at)"), "src/pages/gym/steps/index.vue")).toBe(0);
    });
});
