import { describe, expect, it } from "vitest";
import { countUnsavedSets } from "../composables/waitForPendingSets";
import { unsavedSetsSummary } from "./unsavedSets";

describe("countUnsavedSets", () => {
    it("counts failed and pending rows, ignoring saved ones", () => {
        const rows = [{ status: "success" }, { status: "pending" }, { status: "error" }, { status: "pending" }] as const;
        expect(countUnsavedSets(rows)).toEqual({ failed: 1, pending: 2 });
    });
});

describe("unsavedSetsSummary", () => {
    it("says a pending set is still saving while online", () => {
        expect(unsavedSetsSummary({ failed: 0, pending: 1 }, true)).toBe("1 set still saving. Finishes once saved.");
    });

    it("says pending sets are waiting for a connection while offline", () => {
        expect(unsavedSetsSummary({ failed: 0, pending: 2 }, false)).toBe(
            "2 sets waiting for connection. Finishes once you're back online.",
        );
    });

    it("says all saved once nothing is left, as the dialog closes itself", () => {
        expect(unsavedSetsSummary({ failed: 0, pending: 0 }, true)).toBe("All sets saved.");
    });

    it("leads with failed sets, which block finishing", () => {
        expect(unsavedSetsSummary({ failed: 1, pending: 0 }, true)).toBe("1 set didn't save. Finish once they've all saved.");
        expect(unsavedSetsSummary({ failed: 2, pending: 1 }, false)).toBe(
            "2 sets didn't save, 1 waiting for connection. Finish once they've all saved.",
        );
    });
});
