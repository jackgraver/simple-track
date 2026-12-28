/** Midnight on this device for a `YYYY-MM-DD` day. `new Date(ymd)` reads it as UTC, the day before west of it. */
export function parseYmd(ymd: string): Date {
    const [y, m, d] = ymd.split("-").map(Number);
    return new Date(y!, m! - 1, d);
}
