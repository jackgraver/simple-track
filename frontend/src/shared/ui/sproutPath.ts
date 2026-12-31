// The outline of a panel that grows out of a row: the row's end carries on through a neck, which
// flares into the panel's side. Drawn as a CSS path() so the line and the fill are one shape, and
// always with the same commands so any two of them can be animated between.

export type Sprout = {
    side: "left" | "right";
    /** From the row's end to the panel's side. */
    neck: number;
    /** Of the whole shape, neck included. */
    width: number;
    height: number;
    /** The row's top and bottom, from the panel's top. */
    rowTop: number;
    rowBottom: number;
};

const CORNER = 8;
/** How far a quarter circle's control points sit from its ends, as a share of the radius. */
const ROUND = 0.5523;

/**
 * `inset` draws the fill inside a line of that width. The neck isn't inset, so the line around the
 * panel thins out along the flare and is gone where the row begins.
 */
export function sproutPath(s: Sprout, inset = 0, corner = CORNER): string {
    const wall = s.neck + inset;
    const far = s.width - inset;
    const top = inset;
    const bottom = s.height - inset;
    const { rowTop, rowBottom } = s;

    const x = (v: number) => (s.side === "right" ? v : s.width - v);
    const at = (px: number, py: number) => `${round(x(px))} ${round(py)}`;
    /** A quarter turn, from a line heading to the corner to a line leaving it. */
    const turn = (fx: number, fy: number, cx: number, cy: number, tx: number, ty: number) =>
        `L${at(fx, fy)} C${at(fx + (cx - fx) * ROUND, fy + (cy - fy) * ROUND)} ${at(tx + (cx - tx) * ROUND, ty + (cy - ty) * ROUND)} ${at(tx, ty)}`;

    const r = Math.max(0, corner - inset);
    // Beside the neck the side has to fit a flare and a corner; with no room there it runs straight on.
    const fit = (room: number) => {
        const flare = Math.min(s.neck, Math.max(0, room) / 2);
        return { flare, reach: flare > 0 ? flare + inset : 0, corner: Math.max(0, Math.min(r, room - flare)) };
    };
    const above = fit(rowTop - top);
    const below = fit(bottom - rowBottom);

    return [
        `M${at(0, rowTop)}`,
        turn(wall - above.reach, rowTop, wall, rowTop, wall, rowTop - above.flare),
        turn(wall, top + above.corner, wall, top, wall + above.corner, top),
        turn(far - r, top, far, top, far, top + r),
        turn(far, bottom - r, far, bottom, far - r, bottom),
        turn(wall + below.corner, bottom, wall, bottom, wall, bottom - below.corner),
        turn(wall, rowBottom + below.flare, wall, rowBottom, wall - below.reach, rowBottom),
        `L${at(0, rowBottom)} Z`,
    ].join(" ");
}

/** The same outline before it has grown: a nub at the end of the row. */
export function sproutStart(s: Sprout, inset = 0): string {
    const nub = 4;
    const height = s.rowBottom - s.rowTop;
    const small: Sprout = { ...s, width: s.neck + nub, height, rowTop: 0, rowBottom: height };
    return offset(sproutPath(small, inset, 2), s.side === "left" ? s.width - small.width : 0, s.rowTop);
}

function offset(path: string, dx: number, dy: number): string {
    return path.replace(/(-?[\d.]+) (-?[\d.]+)/g, (_, px: string, py: string) => `${round(+px + dx)} ${round(+py + dy)}`);
}

const round = (v: number) => Math.round(v * 100) / 100;
