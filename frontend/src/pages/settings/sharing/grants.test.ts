import { describe as suite, expect, it } from "vitest";
import type { SharingNode } from "~/api/sharing/parts.gen";
import type { Access } from "~/api/sharing/types";
import { describe, moduleOf, partsOf } from "./grants";

suite("sharing grants", () => {
    it("finds a part's module and a module's parts", () => {
        expect(moduleOf("diet.plans").node).toBe("diet");
        expect(moduleOf("gym").node).toBe("gym");
        expect(partsOf("diet").map((p) => p.node)).toEqual(["diet.plans"]);
        expect(partsOf("tracking")).toEqual([]);
    });

    it("describes modules in registry order with narrowed parts", () => {
        const grants = new Map<SharingNode, Access>([
            ["gym", "read"],
            ["diet.plans", "read"],
            ["diet", "write"],
        ]);
        expect(describe(grants)).toEqual(["Diet: write (Plans and saved foods: read)", "Gym: read"]);
        expect(describe(grants, false, (m) => m.node === "gym")).toEqual(["Diet: write", "Gym: read, paused"]);
    });
});
