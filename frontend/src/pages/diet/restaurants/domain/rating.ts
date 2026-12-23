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

/** `text` as a URL worth looking up, or "" while it's still being typed. */
export function siteUrl(text: string): string {
    const t = text.trim();
    return /^https?:\/\/[^\s/]{4,}/i.test(t) || /^[^\s/:]+\.[a-z]{2,}(\/\S*)?$/i.test(t) ? t : "";
}

/** "classclown.ca" for https://www.classclown.ca/menu. */
export function siteLabel(url: string): string {
    return url.replace(/^https?:\/\/(www\.)?/i, "").split("/")[0] ?? "";
}

export function placeLine(r: Pick<Restaurant, "cuisine" | "location">): string {
    return [r.cuisine, r.location].filter(Boolean).join(" · ");
}
