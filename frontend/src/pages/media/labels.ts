import type { MediaStatus, MediaType } from "~/api/media/types";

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

export const MEDIA_TYPE_PLURALS: Record<MediaType, string> = {
    movie: "Movies",
    tv: "TV",
    book: "Books",
    game: "Games",
    anime: "Anime",
    comic: "Comics",
    album: "Albums",
    podcast: "Podcasts",
    other: "Other",
};

/** What `progress` and `length` count, per type. */
export const LENGTH_UNITS: Record<MediaType, string> = {
    movie: "minutes",
    tv: "episodes",
    book: "pages",
    game: "hours",
    anime: "episodes",
    comic: "issues",
    album: "tracks",
    podcast: "episodes",
    other: "units",
};

export const MEDIA_STATUS_LABELS: Record<MediaStatus, string> = {
    planned: "Want to",
    in_progress: "In progress",
    completed: "Completed",
    on_hold: "On hold",
    dropped: "Dropped",
};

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
