export type RestaurantStatus = "want_to_try" | "tried";

export type Dish = {
    ID: number;
    CreatedAt: string;
    UpdatedAt: string;
    restaurant_id: number;
    name: string;
    /** 0.5–5 in half steps; null is unrated. */
    rating: number | null;
    notes: string;
};

export type Restaurant = {
    ID: number;
    CreatedAt: string;
    UpdatedAt: string;
    name: string;
    cuisine: string;
    location: string;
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
};

export type RestaurantDetail = Restaurant & { dishes: Dish[] };

/** Omitted fields are left alone on edit; null clears rating_override. */
export type RestaurantInput = Partial<{
    name: string;
    cuisine: string;
    location: string;
    notes: string;
    status: RestaurantStatus;
    rating_override: number | null;
}>;

export type DishInput = Partial<{
    name: string;
    rating: number | null;
    notes: string;
}>;
