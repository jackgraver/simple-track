import type { Ymd } from "~/utils/day";

export interface DietDay {
    ID: number;
    date: Ymd;
    plan: Plan;
    plannedMeals: PlannedMeal[];
    loggedMeals: DayLog[];
}

export interface Plan {
    ID: number;
    name: string;
    calories: number;
    protein: number;
    fiber: number;
    carbs: number;
    fat: number;
    /** First day it applies; none for a plan that always applied. */
    effective_from?: Ymd;
}

export interface PlannedMeal {
    ID: number;
    day_id: number;
    meal_id: number;
    meal: Meal;
    display_order?: number;
    skipped?: boolean;
    saved_meal_id?: number | null;
    client_id?: string | null;
}

/** How a request names a planned meal: by the client_id it was created with until its id is known. */
export type PlannedRef = { id: number } | { client_id: string };

export interface DayLog {
    ID: number;
    day_id: number;
    meal_id: number;
    meal: Meal;
    /** The planned meal this was logged from (as is or with changes). */
    planned_meal_id?: number | null;
    /** The logged items differ from the planned meal's (set by the server). */
    edited?: boolean;
    CreatedAt?: string;
}

export interface Meal {
    ID: number;
    name: string;
    client_id?: string | null;
    items: MealItem[];
    /** Only on a quick log still saving, never sent by the server: what saving it replaces. */
    replaces?: QuickLogReplaces;
}

/** The logged meal a quick log takes the place of. */
export type QuickLogReplaces = {
    replace_meal_id?: number;
    /** For quick logs still saving when edited. An edit of an edit names both, as either may have failed. */
    replace_client_ids?: string[];
};

export interface MealItem {
    ID: number;
    meal_id: number;
    food_id: number;
    food?: Food;
    amount: number;
    group_id?: string;
    group_label?: string;
    composite_food_id?: number | null;
}

/** Kinds of fat in one serving, in grams. Null or missing means not known, not zero. */
export interface FatBreakdown {
    saturated_fat?: number | null;
    trans_fat?: number | null;
    mono_fat?: number | null;
    poly_fat?: number | null;
}

export interface Food extends FatBreakdown {
    ID: number;
    name: string;
    serving_type: string;
    serving_amount: number;
    calories: number;
    protein: number;
    fiber: number;
    carbs: number;
    fat: number;
    variant_group_id?: number | null;
    variants?: Food[];
    quick_entry?: boolean;
    /** The user's own tags; only on food picker and My foods rows. */
    tags?: string[];
    created_by?: number;
    /** In the catalog everyone sees (kept by the admin); otherwise private to its creator. */
    is_global?: boolean;
    /** The caller may edit or delete it: the admin for global foods, the creator for private ones. */
    can_edit?: boolean;
}

export type MyFoodsPage = {
    foods: Food[];
    total: number;
};

/** `is_global` is admin-only. */
export type FoodInput = Pick<Food, "name" | "serving_type" | "serving_amount" | "calories" | "protein" | "fiber" | "carbs" | "fat" | keyof FatBreakdown> & {
    is_global?: boolean;
};

export interface SavedMeal {
    ID: number;
    name: string;
    items: SavedMealItem[];
    /** Times planned on a day in the last 90 days (logged or not). */
    planned_count?: number;
    last_planned_at?: string | null;
}

export interface SavedMealItem {
    ID: number;
    saved_meal_id: number;
    food_id: number;
    food?: Food;
    amount: number;
    group_id?: string;
    group_label?: string;
    composite_food_id?: number | null;
}

export interface CompositeFoodItem {
    ID: number;
    composite_food_id: number;
    food_id: number;
    food?: Food;
    amount: number;
}

/** Recipe template; API adds entry_kind, aggregate macros for the food picker. */
export interface CompositeFood {
    ID: number;
    name: string;
    items: CompositeFoodItem[];
    entry_kind?: "composite";
    calories?: number;
    protein?: number;
    fiber?: number;
    carbs?: number;
    fat?: number;
}

export type DietLogsTodayResponse = {
    day: DietDay;
    totalCalories: number;
    totalProtein: number;
    totalFiber: number;
    totalCarbs: number;
    totalFat: number;
};

/** Per-day counts for a month; index 0 is the 1st. */
export type MonthPlannedSummary = {
    unlogged: number[];
    all: number[];
};

export type MealResponse = {
    meal: Meal;
};

export type CreateMealResponse = {
    meal_id: number;
};

export type CreateSavedMealResponse = {
    saved_meal_id: number;
};

export type CreateCompositeFoodResponse = {
    composite_food: CompositeFood;
};

export type LogMealResponse = {
    day: DietDay;
    totalCalories: number;
    totalProtein: number;
    totalFiber: number;
    totalCarbs: number;
    totalFat: number;
};

export type UpdatePlanMacrosPayload = {
    calories: number;
    protein: number;
    fiber: number;
    carbs: number;
    fat: number;
};

export type QuickLogPayload = QuickLogReplaces & {
    name: string;
    calories: number;
    protein: number;
    carbs: number;
    fat: number;
    fiber: number;
    /** The day to log on, `YYYY-MM-DD`. */
    date: Ymd;
    /** Retry-safe: the server creates nothing for a known id and returns the current day. */
    client_id?: string;
};

export type SavedMealItemPayload = {
    food_id: number;
    amount: number;
    group_id?: string;
    group_label?: string;
    composite_food_id?: number | null;
};

export type SavedMealDeleteDependentsInfo = {
    reference_count: number;
};

export type CreateFoodResponse = {
    food: Food;
};

/** Copy the planned meals of one day onto another (`YYYY-MM-DD`). */
export interface CopyPair {
    from_date: Ymd;
    to_date: Ymd;
}

/** skip: leave a day that already has planned meals; replace: swap them for the copy. */
export type CopyMode = "skip" | "replace";

export interface CopyResult {
    created_ids: number[];
    replaced_ids: number[];
    filled_days: number;
    skipped_days: number;
}
