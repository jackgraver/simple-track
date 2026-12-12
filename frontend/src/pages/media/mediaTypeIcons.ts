import { Book, BookImage, Disc3, Film, Gamepad2, Podcast, Shapes, Sparkles, Tv, type LucideIcon } from "lucide-vue-next";
import type { MediaType } from "~/api/media/types";

export const MEDIA_TYPE_ICONS: Record<MediaType, LucideIcon> = {
    movie: Film,
    tv: Tv,
    book: Book,
    game: Gamepad2,
    anime: Sparkles,
    comic: BookImage,
    album: Disc3,
    podcast: Podcast,
    other: Shapes,
};
