import { describe, expect, it } from "vitest";
import { removeBlock, upsertBlock } from "./cache";
import type { WallTime } from "~/utils/day";
import type { TimeBlock } from "./types";

const block = (id: number, starts_at: WallTime, ends_at: WallTime): TimeBlock => ({
    id,
    kind: "actual",
    category_id: 1,
    label: "",
    starts_at,
    ends_at,
    planned_block_id: null,
});

const morning = block(1, "2026-01-15T09:00", "2026-01-15T10:00");
const evening = block(2, "2026-01-15T18:00", "2026-01-15T19:00");
const ids = (list: TimeBlock[]) => list.map((b) => b.id);

describe("time block cache", () => {
    it("keeps time order when a block is added or moved", () => {
        const noon = block(3, "2026-01-15T12:00", "2026-01-15T13:00");
        expect(ids(upsertBlock([morning, evening], noon, "2026-01-15", "2026-01-15"))).toEqual([1, 3, 2]);
        const moved = block(1, "2026-01-15T20:00", "2026-01-15T21:00");
        expect(ids(upsertBlock([morning, evening], moved, "2026-01-15", "2026-01-15"))).toEqual([2, 1]);
    });

    it("drops a block moved to another day, and keeps one that only reaches into this day", () => {
        const tomorrow = block(1, "2026-01-16T09:00", "2026-01-16T10:00");
        expect(ids(upsertBlock([morning, evening], tomorrow, "2026-01-15", "2026-01-15"))).toEqual([2]);
        const sleep = block(4, "2026-01-14T23:00", "2026-01-15T07:00");
        expect(ids(upsertBlock([morning], sleep, "2026-01-15", "2026-01-15"))).toEqual([4, 1]);
        const lateNight = block(5, "2026-01-15T00:00", "2026-01-15T04:00");
        expect(ids(upsertBlock([morning], lateNight, "2026-01-15", "2026-01-15"))).toEqual([1]);
    });

    it("removes by id", () => {
        expect(ids(removeBlock([morning, evening], 1))).toEqual([2]);
    });
});
