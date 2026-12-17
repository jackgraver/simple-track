import { describe, expect, it } from "vitest";
import { mediaItem } from "~/api/media/testing";
import {
    archiveCount,
    monthBars,
    elapsed,
    moveToTop,
    nextInType,
    progressInfo,
    queuePosition,
    shortDate,
    typeBreakdown,
    upNextChips,
    upNextQueue,
} from "./dashboard";

const planned = [
    mediaItem(1, { type: "book", title: "Piranesi" }),
    mediaItem(2, { type: "anime", title: "Dungeon Meshi" }),
    mediaItem(3, { type: "book", title: "Hyperion" }),
    mediaItem(4, { type: "movie", title: "Arrival" }),
    mediaItem(5, { type: "book", title: "Annihilation" }),
];

describe("up next", () => {
    it("shows All plus the types with something planned, in a fixed order", () => {
        expect(upNextChips({ movie: 1, book: 3, anime: 1, game: 0 })).toEqual([
            { value: "", label: "All", count: 5 },
            { value: "anime", label: "Anime", count: 1 },
            { value: "book", label: "Books", count: 3 },
            { value: "movie", label: "Movies", count: 1 },
        ]);
        expect(upNextChips({})).toEqual([{ value: "", label: "All", count: 0 }]);
    });

    it("narrows the queue to a type, keeping priority order", () => {
        expect(upNextQueue(planned, "book").map((it) => it.ID)).toEqual([1, 3, 5]);
        expect(upNextQueue(planned, "")).toBe(planned);
    });

    it("finds the next of a type and ranks within it", () => {
        expect(nextInType(planned, "book")?.title).toBe("Piranesi");
        expect(nextInType(planned, "tv")).toBeNull();
        expect(queuePosition(planned, 5)).toEqual({ rank: 5, of: 5, typeRank: 3, typeOf: 3 });
        expect(queuePosition(planned, 4)).toEqual({ rank: 4, of: 5, typeRank: 1, typeOf: 1 });
        expect(queuePosition(planned, 99)).toBeNull();
    });

    it("moves an item to the top of the whole queue", () => {
        expect(moveToTop(planned, 4)).toEqual([4, 1, 2, 3, 5]);
        expect(moveToTop(planned, 1)).toBeNull();
        expect(moveToTop(planned, 99)).toBeNull();
    });
});

describe("progress", () => {
    it("shows a share and steps by the type's unit, stopping at the length", () => {
        expect(progressInfo({ type: "tv", progress: 6, length: 9 })).toEqual({
            percent: 67,
            label: "6/9 episodes",
            left: 3,
            step: { label: "+1 ep", next: 7 },
        });
        expect(progressInfo({ type: "book", progress: 470, length: 476 }).step).toEqual({ label: "+10 pg", next: 476 });
        expect(progressInfo({ type: "book", progress: 476, length: 476 }).step).toBeNull();
    });

    it("works without a length or any progress, and gives movies no step", () => {
        expect(progressInfo({ type: "book", progress: 142, length: null })).toEqual({
            percent: null,
            label: "142 pages",
            left: null,
            step: { label: "+10 pg", next: 152 },
        });
        expect(progressInfo({ type: "anime", progress: null, length: 28 })).toMatchObject({ percent: 0, label: "0/28 episodes" });
        expect(progressInfo({ type: "game", progress: null, length: null }).label).toBe("");
        expect(progressInfo({ type: "movie", progress: 30, length: 120 }).step).toBeNull();
    });
});

describe("elapsed", () => {
    it("rounds down to the largest whole unit", () => {
        const now = new Date(2026, 11, 17, 21, 30);
        expect(elapsed("2026-12-17T08:00:00Z", now)).toBe("same day");
        expect(elapsed("2026-12-16", now)).toBe("1 day");
        expect(elapsed("2026-12-04", now)).toBe("13 days");
        expect(elapsed("2026-11-20", now)).toBe("3 weeks");
        expect(elapsed("2026-06-01", now)).toBe("6 months");
        expect(elapsed("2023-12-01", now)).toBe("3 years");
        expect(elapsed(null, now)).toBe("");
    });
});

describe("year card", () => {
    it("scales month bars to the busiest month and marks now and the future", () => {
        const bars = monthBars([1, 4, 2, 0, 0, 0, 0, 0, 0, 0, 0, 0], new Date(2026, 2, 15));
        expect(bars.map((b) => b.percent).slice(0, 3)).toEqual([25, 100, 50]);
        expect(bars[2]).toMatchObject({ label: "M", name: "March", current: true, future: false });
        expect(bars[3]?.future).toBe(true);
        expect(monthBars(Array(12).fill(0), new Date(2026, 0, 1))[0]?.percent).toBe(0);
    });

    it("lists finishes by type, biggest first", () => {
        expect(typeBreakdown({ book: 6, movie: 9, tv: 4, game: 0 })).toBe("9 movies · 6 books · 4 TV");
        expect(typeBreakdown({})).toBe("");
    });

    it("counts on hold and dropped as the archive", () => {
        expect(archiveCount({ on_hold: 2, dropped: 5, completed: 80 })).toBe(7);
    });

    it("formats dates short, with the year only when it isn't this one", () => {
        const now = new Date(2026, 11, 16);
        expect(shortDate("2026-12-03T00:00:00Z", now)).toBe("Dec 3");
        expect(shortDate("2024-05-01", now)).toBe("May 1, 2024");
        expect(shortDate(null, now)).toBe("");
    });
});
