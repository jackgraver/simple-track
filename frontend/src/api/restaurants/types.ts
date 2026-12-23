export type RestaurantStatus = "want_to_try" | "tried";

export type Dish = {
    ID: number;
    CreatedAt: string;
    UpdatedAt: string;
    restaurant_id: number;
    name: string;
    /** 0.5–5 in half steps; null is unrated. */
    rating: number | null;
    price: number | null;
    notes: string;
};

/** How a cover fills its box: a photo is cropped, a logo is shown whole on `background`. */
export type CoverFit = "cover" | "contain";

export type RestaurantCover = {
    /** Changes with the image, so its URL can be cached for good. */
    version: string;
    fit: CoverFit;
    background: string;
};

/** What a restaurant's website offers. `preview` is a small data: URL. */
export type SiteCover = { url: string; preview: string; fit: CoverFit; background: string };
export type SiteLookup = { url: string; name: string; covers: SiteCover[] };

export type Restaurant = {
    ID: number;
    CreatedAt: string;
    UpdatedAt: string;
    name: string;
    cuisine: string;
    location: string;
    website: string;
    notes: string;
    status: RestaurantStatus;
    /** Rank in the want-to-try list, 1 = next; null unless want_to_try. */
    priority: number | null;
    rating_override: number | null;
    /** What to show: the override when set, else derived_rating. */
    rating: number | null;
    /** Rated dishes weighted best first (1, 1/2, 1/4, ...); null when none is rated. */
    derived_rating: number | null;
    dish_count: number;
    rated_count: number;
    cover: RestaurantCover | null;
};

export type RestaurantDetail = Restaurant & { dishes: Dish[] };

/** Omitted fields are left alone on edit; null clears rating_override. */
export type RestaurantInput = Partial<{
    name: string;
    cuisine: string;
    location: string;
    website: string;
    notes: string;
    status: RestaurantStatus;
    rating_override: number | null;
}>;

export type DishInput = Partial<{
    name: string;
    rating: number | null;
    price: number | null;
    notes: string;
}>;
