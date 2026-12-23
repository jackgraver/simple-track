import { describe as suite, expect, it } from "vitest";
import type { SharingNode } from "~/api/sharing/parts.gen";
import type { Access } from "~/api/sharing/types";
import { describe, MODULES, partsOf } from "./grants";

suite("sharing grants", () => {
    it("tells modules from their parts", () => {
        expect(MODULES.map((m) => m.node)).toEqual(["diet", "gym", "tracking", "finances", "media"]);
        expect(partsOf("diet").map((p) => p.node)).toEqual(["diet.plans"]);
        expect(partsOf("tracking")).toEqual([]);
    });

    it("describes modules in registry order, without their parts", () => {
        const grants = new Map<SharingNode, Access>([
            ["gym", "read"],
            ["diet.plans", "read"],
            ["diet", "write"],
        ]);
        expect(describe(grants)).toEqual(["Diet: write", "Gym: read"]);
        expect(describe(grants, (m) => m.node === "gym")).toEqual(["Diet: write", "Gym: read, paused"]);
    });
});
