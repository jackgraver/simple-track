/** Height at the bottom of the screen a toast can reach, with its margin and the home bar. */
const REACH = 128;
const GAP = 8;

/**
 * The `bottom` (px) that puts a toast above a button it would otherwise cover, so a failed Save can
 * be tapped again straight away. `null` leaves the toast where it is.
 */
export function liftAbove(button: { top: number; bottom: number }, viewportHeight: number): number | null {
    const covered = button.bottom > viewportHeight - REACH && button.top < viewportHeight;
    return covered ? Math.round(viewportHeight - button.top) + GAP : null;
}
