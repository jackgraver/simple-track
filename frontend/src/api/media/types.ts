export const MEDIA_TYPES = [
    "movie",
    "tv",
    "book",
    "game",
    "anime",
    "comic",
    "album",
    "podcast",
    "other",
] as const;

export type MediaType = (typeof MEDIA_TYPES)[number];

export const MEDIA_STATUSES = [
    "planned",
    "in_progress",
    "completed",
    "on_hold",
    "dropped",
] as const;

export type MediaStatus = (typeof MEDIA_STATUSES)[number];

export type MediaItem = {
    ID: number;
    CreatedAt: string;
    UpdatedAt: string;
    type: MediaType;
    title: string;
    creator: string;
    release_year: number | null;
    genres: string;
    cover_url: string;
    synopsis: string;
    status: MediaStatus;
    rating: number | null;
    review: string;
    favorite: boolean;
    progress: number | null;
    length: number | null;
    started_at: string | null;
    finished_at: string | null;
    times_consumed: number;
    /** Rank in your "Want to" list, 1 = next up; null unless status is planned. */
    priority: number | null;
    /** A 1-10 score you gave to calibrate the type's ranking; null for most saves. */
    anchor_score: number | null;
    source: string;
    external_id: string;
    /** The shared catalog entry behind this save (several people can save the same one). */
    media_item_id: number;
    /** Who added the catalog entry. */
    created_by: number;
    /** True for the entry's creator and for admins: only they can change the catalog fields. */
    can_edit_catalog: boolean;
};

/** Catalog fields (shared by everyone): only the entry's creator or an admin may change them. */
export type MediaCatalogInput = Partial<
    Pick<
        MediaItem,
        | "type"
        | "title"
        | "creator"
        | "release_year"
        | "genres"
        | "cover_url"
        | "synopsis"
        | "length"
        | "source"
        | "external_id"
    >
>;

/** Your own fields of a save. Omit to leave unchanged; null clears. Dates are YYYY-MM-DD. */
export type MediaPersonalInput = Partial<
    Pick<MediaItem, "status" | "rating" | "review" | "favorite" | "progress" | "times_consumed" | "anchor_score">
> & {
    started_at?: string | null;
    finished_at?: string | null;
};

/** Create: a catalog entry (reused when source + external_id already exist) plus your save of it. */
export type MediaInput = MediaCatalogInput & MediaPersonalInput;

/** A shared catalog entry as the add picker lists it. */
export type CatalogEntry = Pick<
    MediaItem,
    | "type"
    | "title"
    | "creator"
    | "release_year"
    | "genres"
    | "cover_url"
    | "synopsis"
    | "length"
    | "source"
    | "external_id"
    | "created_by"
    | "can_edit_catalog"
    | "CreatedAt"
    | "UpdatedAt"
> & {
    ID: number;
    /** Your save of it (media id), or null if you haven't saved it. */
    saved_id: number | null;
};

export type MediaListParams = {
    type?: MediaType;
    /** One status, or several joined with commas (e.g. "on_hold,dropped"). */
    status?: MediaStatus | `${MediaStatus},${string}`;
    q?: string;
    favorite?: boolean;
    sort?: "updated" | "created" | "title" | "rating" | "finished" | "release" | "priority";
};

export type MediaStats = {
    total: number;
    by_type: Partial<Record<MediaType, number>>;
    by_status: Partial<Record<MediaStatus, number>>;
    average_rating: number | null;
    completed_this_year: number;
    /** This year's finishes by month, January first (always 12 entries). */
    completed_by_month: number[];
    completed_by_type: Partial<Record<MediaType, number>>;
    planned_by_type: Partial<Record<MediaType, number>>;
};

export type LookupResult = {
    /** Set on search results; details leave it out. */
    type?: MediaType;
    source: string;
    external_id: string;
    title: string;
    creator: string;
    release_year: number | null;
    synopsis: string;
    genres: string;
    cover_url: string;
    length: number | null;
};

export type ComparisonOutcome = "left" | "right" | "tie";

export type ComparisonSide = { id: number; title: string; cover_url: string; type: MediaType };

export type MediaComparison = {
    id: number;
    created_at: string;
    outcome: ComparisonOutcome;
    left: ComparisonSide;
    right: ComparisonSide;
};

/**
 * A binary search for where `item` belongs among the ranked items of its type: somewhere from
 * rank `best` to `worst` of `of`. `opponent` is who to compare it with next, null once found;
 * then `rank`, `above` and `below` say where it landed (rank is absent if it was never compared).
 */
export type MediaPlacement = {
    item: MediaItem;
    opponent: MediaItem | null;
    best: number;
    worst: number;
    of: number;
    answers: number;
    rank?: number;
    above: MediaItem | null;
    below: MediaItem | null;
};

export type ComparisonInput = { left_id: number; right_id: number; outcome: ComparisonOutcome };

/**
 * score is the fitted log-strength (0 = the average item), sd its uncertainty, tier 0 = top.
 * points is the 1-10 score from the type's anchors (null until it has one), points_sd its
 * uncertainty (0 for an anchor itself).
 */
export type RankedMediaItem = MediaItem & {
    rank: number;
    score: number;
    sd: number;
    tier: number;
    comparisons: number;
    points: number | null;
    points_sd: number;
    /** Put where it is by hand rather than by the answers. */
    moved: boolean;
};

/** Put save `id` directly below `above_id` and above `below_id`; null for the top or bottom. */
export type RankMoveInput = { id: number; above_id: number | null; below_id: number | null };

/** items are ranked (an answer or a move); unplaced are completed but neither yet. */

export type MediaRanking = {
    type: MediaType;
    items: RankedMediaItem[];
    unplaced: MediaItem[];
    comparisons: number;
    tie_rate: number;
    /** Ranked saves worth giving a score, while the type has fewer than three. */
    suggested_anchors: number[];
};

/** An online search: the matches, and the types whose source failed (only when searching every type). */
export type LookupSearch = { results: LookupResult[]; failed: MediaType[] };
