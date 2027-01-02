import type { Ymd } from "~/utils/day";

export type ActivityLevel =
    | 'sedentary'
    | 'lightly_active'
    | 'moderately_active'
    | 'very_active'
    | 'extra_active';

export type UserProfile = {
    ID: number;
    height_in: number;
    age: number;
    sex: 'male' | 'female';
    activity_level: ActivityLevel;
};

export type BodyWeightLog = {
    ID: number;
    date: Ymd;
    weight_lbs: number;
    /** Renpho body-composition metrics; absent on manual entries. */
    bmi?: number | null;
    body_fat_pct?: number | null;
    muscle_pct?: number | null;
    body_water_pct?: number | null;
    visceral_fat?: number | null;
    bmr_kcal?: number | null;
    /** An import filled in more than the weight, including metrics not listed here. */
    imported?: boolean;
};

export type WeightImportResult = { created: number; updated: number };

export type StepLog = {
    ID: number;
    date: Ymd;
    steps: number;
};

export type GroceryItem = {
    ID: number;
    name: string;
    completed_at: string | null;
    CreatedAt?: string;
    /** Set on rows created through the optimistic add; stable across the temp -> server swap. */
    client_id?: string;
    /** Who added it; on a shared list some rows are other members'. Unset on an optimistic row (yours). */
    added_by?: number;
};

export type ParsedGroceryLine = {
    input: string;
    name: string;
    matched: boolean;
    on_list: boolean;
};

export type DrinkSizePreset = {
    ID: number;
    name: string;
    amount_oz: number;
};

export type WaterDisplayUnit = 'oz' | 'ml';

/** null: never chosen, so the app's default applies. */
export type WaterSettings = {
    goal_oz: number | null;
    display_unit: WaterDisplayUnit | null;
};

export type WaterLog = {
    ID: number;
    date: Ymd;
    amount_oz: number;
    preset_id: number | null;
    preset?: DrinkSizePreset | null;
    CreatedAt?: string;
    /** Idempotency key of rows created from this client. */
    client_id?: string | null;
};
