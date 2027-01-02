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
    /** Renpho body-composition metrics; absent for manual entries. */
    body_fat_pct?: number;
    muscle_pct?: number;
    body_water_pct?: number;
    bmi?: number;
    visceral_fat?: number;
    bmr_kcal?: number;
    /** The log holds imported data, which may be more than the metrics above. */
    imported?: boolean;
    /** Who logged it, when that wasn't the owner. */
    logged_by?: number;
};

/** The logs asked for, newest first, with the day of the oldest log of all and the newest log of all. */
export type WeightLogsPage = { logs: BodyWeightLog[]; first: Ymd | null; latest: BodyWeightLog | null };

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
