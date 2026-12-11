import { describe, expect, it } from "vitest";
import { allowedNavGroups, navGroups } from "./nav";

describe("allowedNavGroups", () => {
    it("keeps everything when every route is allowed", () => {
        expect(allowedNavGroups(() => true)).toEqual(navGroups);
    });

    it("drops disallowed items and groups left empty", () => {
        const financeRoutes = new Set(["finances", "finance-rules"]);
        const groups = allowedNavGroups((name) => !financeRoutes.has(name) && name !== "grocery");
        expect(groups.map((g) => g.key)).not.toContain("finance");
        const food = groups.find((g) => g.key === "food");
        expect(food?.items.map((i) => i.to)).not.toContain("grocery");
        expect(food?.items.map((i) => i.to)).toContain("diet");
    });
});
