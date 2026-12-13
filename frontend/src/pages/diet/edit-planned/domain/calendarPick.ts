/**
 * Picking days on a calendar of whole weeks. Offsets as elsewhere (0 = today, positive = past);
 * `selectable` says which days can be picked (not past, not the copy's source).
 *
 * - click: toggles the day and makes it the anchor.
 * - shift-click: adds every selectable day between the anchor and this one.
 * - a week or weekday toggle: adds all its selectable days, or removes them if all are picked.
 */
export type CalendarPick = { days: ReadonlySet<number>; anchor: number | null };

export const EMPTY_PICK: CalendarPick = { days: new Set(), anchor: null };

export function clickDay(pick: CalendarPick, offset: number, shift: boolean, selectable: (o: number) => boolean): CalendarPick {
    if (!selectable(offset)) return pick;
    if (shift && pick.anchor !== null) {
        const next = new Set(pick.days);
        const [lo, hi] = pick.anchor < offset ? [pick.anchor, offset] : [offset, pick.anchor];
        for (let o = lo; o <= hi; o++) if (selectable(o)) next.add(o);
        return { days: next, anchor: offset };
    }
    const next = new Set(pick.days);
    if (next.has(offset)) next.delete(offset);
    else next.add(offset);
    return { days: next, anchor: offset };
}

export function toggleGroup(pick: CalendarPick, offsets: readonly number[], selectable: (o: number) => boolean): CalendarPick {
    const group = offsets.filter(selectable);
    if (!group.length) return pick;
    const next = new Set(pick.days);
    const all = group.every((o) => next.has(o));
    for (const o of group) {
        if (all) next.delete(o);
        else next.add(o);
    }
    return { days: next, anchor: pick.anchor };
}

export function setDays(offsets: Iterable<number>, selectable: (o: number) => boolean): CalendarPick {
    return { days: new Set([...offsets].filter(selectable)), anchor: null };
}
