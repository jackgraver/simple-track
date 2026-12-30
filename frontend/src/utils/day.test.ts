import { afterEach, describe, expect, it, vi } from "vitest";
import { addDays, daysBetween, formatYmd, localYmd, parseYmd, startOfWeek, toYmd, weekdayOf } from "./day";

afterEach(() => vi.unstubAllEnvs());

describe.each(["America/Edmonton", "UTC", "Asia/Tokyo", "Pacific/Kiritimati"])("in %s", (zone) => {
    const inZone = (name: string, run: () => void) =>
        it(name, () => {
            vi.stubEnv("TZ", zone);
            expect(Intl.DateTimeFormat().resolvedOptions().timeZone).toBe(zone);
            run();
        });

    // Edmonton changes its clocks on 2026-03-08 and 2026-11-01.
    inZone("turns a day into local midnight and back", () => {
        for (const day of ["2026-01-15", "2026-03-08", "2026-07-01", "2026-11-01", "2026-12-31"] as const) {
            expect(localYmd(parseYmd(day))).toBe(day);
            expect(parseYmd(day).getHours()).toBe(0);
            expect(formatYmd(day, { day: "numeric" }, "en-US")).toBe(String(Number(day.slice(8))));
        }
    });

    inZone("counts days across clock changes", () => {
        expect(addDays("2026-03-07", 1)).toBe("2026-03-08");
        expect(addDays("2026-03-08", 1)).toBe("2026-03-09");
        expect(addDays("2026-11-02", -1)).toBe("2026-11-01");
        expect(addDays("2026-11-01", -1)).toBe("2026-10-31");
        expect(daysBetween("2026-03-07", "2026-03-09")).toBe(2);
        expect(daysBetween("2026-11-02", "2026-10-31")).toBe(-2);
        expect(daysBetween("2026-01-01", "2027-01-01")).toBe(365);
    });

    inZone("knows the weekday and week", () => {
        expect(weekdayOf("2026-03-08")).toBe(0);
        expect(weekdayOf("2026-03-07")).toBe(6);
        expect(startOfWeek("2026-03-08")).toBe("2026-03-08");
        expect(startOfWeek("2026-11-07")).toBe("2026-11-01");
    });
});

it("adds days across months, years and leap days", () => {
    expect(addDays("2026-12-28", 7)).toBe("2027-01-04");
    expect(addDays("2028-02-28", 1)).toBe("2028-02-29");
    expect(addDays("2026-03-01", -1)).toBe("2026-02-28");
});

it("accepts only real days", () => {
    expect(toYmd("2026-02-28")).toBe("2026-02-28");
    for (const bad of ["2026-02-30", "2026-13-01", "0002-01-01", "2026-1-5", "2026-01-15T00:00:00Z", "", null, undefined, 20260115, ["2026-01-15"]]) {
        expect(toYmd(bad)).toBeNull();
    }
});
