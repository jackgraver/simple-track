import { config } from "~/config/env";
import type { RestaurantCover } from "./types";

/** For an <img>: the version makes a changed cover a new URL. */
export function coverUrl(id: number, cover: RestaurantCover) {
    return `${config.apiBase}/diet/restaurants/${id}/cover?v=${cover.version}`;
}
