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

export const MEDIA_TYPE_LABELS: Record<MediaType, string> = {
    movie: "Movie",
    tv: "TV",
    book: "Book",
    game: "Game",
    anime: "Anime",
    comic: "Comic",
    album: "Album",
    podcast: "Podcast",
    other: "Other",
};

export const MEDIA_STATUS_LABELS: Record<MediaStatus, string> = {
    planned: "Want to",
    in_progress: "In progress",
    completed: "Completed",
    on_hold: "On hold",
    dropped: "Dropped",
};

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
    Pick<MediaItem, "status" | "rating" | "review" | "favorite" | "progress" | "times_consumed">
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
    status?: MediaStatus;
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
};

/** Media types that have an online lookup source. */
export const LOOKUP_TYPES: ReadonlySet<MediaType> = new Set<MediaType>([
    "movie",
    "tv",
    "book",
    "anime",
    "comic",
    "album",
    "podcast",
]);

export const LOOKUP_SOURCE_LABELS: Record<string, string> = {
    tmdb: "TMDB",
    openlibrary: "Open Library",
    anilist: "AniList",
    itunes: "Apple",
};

export type LookupResult = {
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
