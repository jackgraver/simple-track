import { afterEach, expect, it, vi } from "vitest";
import { parseYmd } from "./day";
import { localYmd } from "./today";

afterEach(() => vi.unstubAllEnvs());

it.each(["America/Edmonton", "UTC", "Asia/Tokyo"])("keeps the day in %s", (zone) => {
    vi.stubEnv("TZ", zone);
    expect(Intl.DateTimeFormat().resolvedOptions().timeZone).toBe(zone);
    for (const ymd of ["2026-01-15", "2026-07-01", "2026-12-31"]) {
        const d = parseYmd(ymd);
        expect(localYmd(d)).toBe(ymd);
        expect(d.getHours()).toBe(0);
    }
});
