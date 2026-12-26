import type { MediaRanking, MediaStatus, RankMoveInput } from "./types";

/** Fields a quick (instant) edit may change. Dates are server-filled from the status, so never patched. */
export type MediaQuickFields = {
    status?: MediaStatus;
    favorite?: boolean;
    progress?: number | null;
};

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
