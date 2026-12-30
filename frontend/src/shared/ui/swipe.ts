const REST_MS = 80;

/** Release speed of a swipe along one axis: `pos` in px, `t` in ms, the result in px/s with the sign of `pos`. */
export function createVelocityTracker() {
    let last = 0;
    let lastT = 0;
    let velocity = 0;

    return {
        start(pos: number, t: number) {
            last = pos;
            lastT = t;
            velocity = 0;
        },
        move(pos: number, t: number) {
            velocity = ((pos - last) / Math.max(1, t - lastT)) * 1000;
            last = pos;
            lastT = t;
        },
        /** A finger that rested before lifting is not a fling: the last move's speed is ignored. */
        release(t: number): number {
            return t - lastT < REST_MS ? velocity : 0;
        },
    };
}

/**
 * Whether a released swipe goes through. `moved` (same unit as `size`) and `v` (px/s) are positive toward
 * the outcome being asked about. A fling goes its way; a slow release goes through past `share` of `size`.
 */
export function swipeCommits(moved: number, size: number, v: number, fling: number, share: number): boolean {
    if (Math.abs(v) > fling) return v > 0;
    return moved > size * share;
}
