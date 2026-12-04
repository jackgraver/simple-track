import { describe, expect, it } from "vitest";
import { countUnsavedSets } from "../composables/waitForPendingSets";
import { combinedStatus, failedSets, setNumbersLabel, setsWithKeys, unsavedSets, unsavedSetsTitle } from "./failedSets";

describe("countUnsavedSets", () => {
    it("counts failed and pending rows, ignoring saved ones", () => {
        const rows = [{ status: "success" }, { status: "pending" }, { status: "error" }, { status: "pending" }] as const;
        expect(countUnsavedSets(rows)).toEqual({ failed: 1, pending: 2 });
    });
});

describe("failedSets", () => {
    it("lists failed sets by their number in the plain list", () => {
        const rows = [
            { key: "a", weight: 100, reps: 8, status: "success" },
            { key: "b", weight: 100, reps: 7, status: "error" },
            { key: "c", weight: 105, reps: 6, status: "pending" },
            { key: "d", weight: 105, reps: 5, status: "error" },
        ] as const;
        expect(failedSets(rows)).toEqual([
            { key: "b", number: 2, status: "error", label: "Set 2 · 100 × 7" },
            { key: "d", number: 4, status: "error", label: "Set 4 · 105 × 5" },
        ]);
    });

    it("numbers unilateral sides by pair and names the side", () => {
        const rows = [
            { key: "1l", weight: 40, reps: 10, side: "left", pair_id: "p1", status: "success" },
            { key: "1r", weight: 40, reps: 10, side: "right", pair_id: "p1", status: "success" },
            { key: "2r", weight: 40, reps: 9, side: "right", pair_id: "p2", status: "error" },
            { key: "2l", weight: 40, reps: 8, side: "left", pair_id: "p2", status: "error" },
        ] as const;
        expect(failedSets(rows).map((s) => s.label)).toEqual(["Set 2 · Left · 40 × 8", "Set 2 · Right · 40 × 9"]);
    });
});

describe("unsavedSets", () => {
    it("lists failed and still-saving sets", () => {
        const rows = [
            { key: "a", weight: 100, reps: 8, status: "success" },
            { key: "b", weight: 100, reps: 7, status: "error" },
            { key: "c", weight: 105, reps: 6, status: "pending" },
        ] as const;
        expect(unsavedSets(rows).map((s) => s.key)).toEqual(["b", "c"]);
    });
});

describe("setsWithKeys", () => {
    it("follows the given sets through later status changes", () => {
        const rows = [
            { key: "a", weight: 100, reps: 8, status: "success" },
            { key: "b", weight: 100, reps: 7, status: "pending" },
            { key: "c", weight: 105, reps: 6, status: "success" },
        ] as const;
        expect(setsWithKeys(rows, ["b", "c"]).map((s) => [s.label, s.status])).toEqual([
            ["Set 2 · 100 × 7", "pending"],
            ["Set 3 · 105 × 6", "success"],
        ]);
    });
});

describe("combinedStatus", () => {
    it("is failed if any failed, else saving if any is saving", () => {
        expect(combinedStatus([{ status: "success" }, { status: "error" }, { status: "pending" }])).toBe("error");
        expect(combinedStatus([{ status: "success" }, { status: "pending" }])).toBe("pending");
        expect(combinedStatus([{ status: "success" }])).toBe("success");
    });
});

describe("setNumbersLabel", () => {
    it("collapses runs and drops repeated numbers", () => {
        expect(setNumbersLabel([2, 3, 4, 5, 6])).toBe("Sets 2–6");
        expect(setNumbersLabel([1, 3, 3, 4, 5, 7])).toBe("Sets 1, 3–5, 7");
        expect(setNumbersLabel([2, 2])).toBe("Set 2");
    });
});

describe("unsavedSetsTitle", () => {
    it("counts every unsaved set, and says didn't save only when all failed", () => {
        expect(unsavedSetsTitle([{ status: "error" }])).toBe("1 set didn't save");
        expect(unsavedSetsTitle([{ status: "error" }, { status: "error" }])).toBe("2 sets didn't save");
        expect(unsavedSetsTitle([{ status: "error" }, { status: "pending" }])).toBe("2 sets aren't saved");
        expect(unsavedSetsTitle([{ status: "pending" }])).toBe("1 set isn't saved");
    });
});
