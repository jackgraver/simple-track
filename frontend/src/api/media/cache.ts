import type { MediaItem, MediaRanking, MediaStatus, RankMoveInput } from "./types";

/** Fields a quick (instant) edit may change. Dates are server-filled from the status, so never patched. */
export type MediaQuickFields = {
    status?: MediaStatus;
    favorite?: boolean;
    progress?: number | null;
};

/** The item with `fields` applied. Only keys present in `fields` change. */
export function patchItem(item: MediaItem, fields: MediaQuickFields): MediaItem {
    return { ...item, ...definedOnly(fields) };
}

/** A list with item `id` patched in place (other rows keep their identity). Missing id: unchanged. */
export function patchList(list: MediaItem[], id: number, fields: MediaQuickFields): MediaItem[] {
    return list.map((it) => (it.ID === id ? patchItem(it, fields) : it));
}

/**
 * Rollback when a sibling also patched this entry: put back only the fields we changed, to the values
 * the snapshot had, leaving the sibling's other fields alone.
 */
export function revertItem(current: MediaItem, fields: MediaQuickFields, snapshot: MediaItem): MediaItem {
    const restore: Record<string, unknown> = {};
    for (const key of Object.keys(definedOnly(fields)) as (keyof MediaQuickFields)[]) restore[key] = snapshot[key];
    return { ...current, ...restore };
}

export function revertList(list: MediaItem[], id: number, fields: MediaQuickFields, snapshot: MediaItem[]): MediaItem[] {
    const before = snapshot.find((it) => it.ID === id);
    if (!before) return list;
    return list.map((it) => (it.ID === id ? revertItem(it, fields, before) : it));
}

/** Replace the server's version of an item in a list. */
export function replaceInList(list: MediaItem[], item: MediaItem): MediaItem[] {
    return list.map((it) => (it.ID === item.ID ? item : it));
}

function definedOnly(fields: MediaQuickFields): MediaQuickFields {
    return Object.fromEntries(Object.entries(fields).filter(([, v]) => v !== undefined));
}

/**
 * `ids` in their new order, put back into the slots they held in `list`; every other row keeps its
 * place. The server does the same with a subset reorder.
 */
export function reorderSlots(list: MediaItem[], ids: number[]): MediaItem[] {
    const byId = new Map(list.map((it) => [it.ID, it]));
    const moved = ids.map((id) => byId.get(id)).filter((it): it is MediaItem => it !== undefined);
    const movedIds = new Set(moved.map((it) => it.ID));
    let next = 0;
    return list.map((it) => (movedIds.has(it.ID) ? moved[next++]! : it));
}

/**
 * The ranking with `move` applied as the server will: the item leaves its place (or the unplaced
 * list) and lands right below `above_id`, or right above `below_id`, in that neighbour's tier.
 * Scores stay; ranks renumber.
 */
export function applyRankMove(ranking: MediaRanking, move: RankMoveInput): MediaRanking {
    const from = ranking.items.find((i) => i.ID === move.id);
    const unplaced = ranking.unplaced.find((i) => i.ID === move.id);
    const items = ranking.items.filter((i) => i.ID !== move.id);
    const aboveAt = items.findIndex((i) => i.ID === move.above_id);
    const belowAt = items.findIndex((i) => i.ID === move.below_id);
    const at = aboveAt >= 0 ? aboveAt + 1 : belowAt >= 0 ? belowAt : -1;
    if (at < 0 || (!from && !unplaced)) return ranking;
    const neighbour = items[aboveAt >= 0 ? aboveAt : belowAt]!;
    const { score, sd, points, points_sd, tier } = neighbour;
    const moved = from ? { ...from, tier, moved: true } : { ...unplaced!, rank: 0, score, sd, points, points_sd, tier, comparisons: 0, moved: true };
    items.splice(at, 0, moved);
    return {
        ...ranking,
        items: items.map((item, k) => (item.rank === k + 1 ? item : { ...item, rank: k + 1 })),
        unplaced: ranking.unplaced.filter((i) => i.ID !== move.id),
    };
}
