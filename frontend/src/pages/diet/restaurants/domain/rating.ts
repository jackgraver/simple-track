import type { Restaurant } from "~/api/restaurants/types";

/** Stars show the nearest half; the number keeps one decimal. */
export const halfStar = (rating: number | null) => (rating == null ? null : Math.round(rating * 2) / 2);

export function ratingNumber(rating: number | null): string {
    return rating == null ? "" : rating.toFixed(1);
}

export function ratingSource(r: Pick<Restaurant, "rating_override" | "rated_count">): string {
    if (r.rating_override != null) return "Your rating";
    if (r.rated_count === 0) return "Not rated yet";
    return r.rated_count === 1 ? "From 1 dish" : `From ${r.rated_count} dishes`;
}

export function placeLine(r: Pick<Restaurant, "cuisine" | "location">): string {
    return [r.cuisine, r.location].filter(Boolean).join(" · ");
}
