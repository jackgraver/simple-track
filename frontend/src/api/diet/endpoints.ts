import { api } from "~/api/client";
import { searchParams } from "~/composables/useServerSearch";
import type {
    FoodInput,
    MyFoodsPage,
    CopyMode,
    CopyPair,
    CopyResult,
    Food,
    Meal,
    Plan,
    SavedMeal,
    CreateCompositeFoodResponse,
    CreateFoodResponse,
    CreateMealResponse,
    CreateSavedMealResponse,
    DietLogsTodayResponse,
    LogMealResponse,
    MealResponse,
    MonthPlannedSummary,
    QuickLogPayload,
    SavedMealDeleteDependentsInfo,
    SavedMealItemPayload,
    UpdatePlanMacrosPayload,
} from "./types";

export async function quickLog(payload: QuickLogPayload): Promise<DietLogsTodayResponse> {
    const body: Record<string, unknown> = {
        name: payload.name,
        calories: payload.calories,
        protein: payload.protein,
        carbs: payload.carbs,
        fat: payload.fat,
        fiber: payload.fiber,
        offset: payload.offset ?? 0,
    };
    if (payload.client_id) body.client_id = payload.client_id;
    if (
        payload.replace_meal_id != null &&
        payload.replace_meal_id > 0
    ) {
        body.replace_meal_id = payload.replace_meal_id;
    }
    const response = await api.post<DietLogsTodayResponse>(
        "/diet/meals/quick-log",
        body,
    );
    return response.data;
}

export async function getDietLogsToday(
    offset: number = 0,
): Promise<DietLogsTodayResponse> {
    const response = await api.get<DietLogsTodayResponse>(
        "/diet/logs/today",
        {
            params: { offset },
        },
    );
    return response.data;
}

export type DietDaysEntry = DietLogsTodayResponse & { offset: number };

/** Several days in one request; entries come back in the order of `offsets`. */
export async function getDietDays(offsets: number[]): Promise<DietDaysEntry[]> {
    const params = new URLSearchParams();
    for (const o of offsets) params.append("offset", String(o));
    const response = await api.get<{ days: DietDaysEntry[] }>("/diet/logs/days", { params });
    return response.data.days;
}

export async function getMonthPlannedSummary(
    monthOffset: number,
): Promise<MonthPlannedSummary> {
    const response = await api.get<{ planned_counts: number[]; meal_counts: number[] }>(
        "/diet/logs/month-planned-summary",
        { params: { monthoffset: monthOffset } },
    );
    return { unlogged: response.data.planned_counts, all: response.data.meal_counts };
}

/** `dayId` is the diet day row id (`day.ID`); 0 or omitted means today. */
export async function logPlannedMeal(
    mealId: number,
    dayId = 0,
): Promise<DietLogsTodayResponse> {
    const response = await api.post<DietLogsTodayResponse>(
        "/diet/meals/meal/log-planned",
        dayId > 0 ? { meal_id: mealId, day_id: dayId } : { meal_id: mealId },
    );
    return response.data;
}

export async function deleteLoggedMeal(
    mealId: number,
    dayId: number,
): Promise<DietLogsTodayResponse> {
    const response = await api.delete<DietLogsTodayResponse>(
        "/diet/meals/meal/logged",
        {
            data: {
                meal_id: mealId,
                day_id: dayId,
            },
        },
    );
    return response.data;
}

export async function deletePlannedMeal(
    plannedMealId: number,
    offset = 0,
): Promise<DietLogsTodayResponse> {
    const response = await api.delete<DietLogsTodayResponse>(
        "/diet/meals/planned",
        {
            data: {
                planned_meal_id: plannedMealId,
                offset,
            },
        },
    );
    return response.data;
}

export async function setPlannedMealSkipped(
    plannedMealId: number,
    skipped: boolean,
    offset = 0,
): Promise<DietLogsTodayResponse> {
    const response = await api.post<DietLogsTodayResponse>("/diet/meals/planned/skip", {
        planned_meal_id: plannedMealId,
        skipped,
        offset,
    });
    return response.data;
}

export async function addPlannedMealFromSaved(
    savedMealId: number,
    offset = 0,
    clientId?: string,
): Promise<DietLogsTodayResponse> {
    const response = await api.post<DietLogsTodayResponse>(
        "/diet/meals/planned/from-saved",
        {
            saved_meal_id: savedMealId,
            offset,
            ...(clientId && { client_id: clientId }),
        },
    );
    return response.data;
}

export async function reorderPlannedMeals(
    plannedMealIds: number[],
    offset = 0,
): Promise<DietLogsTodayResponse> {
    const response = await api.post<DietLogsTodayResponse>(
        "/diet/meals/planned/reorder",
        {
            planned_meal_ids: plannedMealIds,
            offset,
        },
    );
    return response.data;
}

export async function getMealById(id: number): Promise<MealResponse> {
    const response = await api.get<Meal>(`/diet/meals/meal/${id}`);
    return { meal: response.data };
}

export async function createSavedMeal(payload: {
    name: string;
    items: SavedMealItemPayload[];
}): Promise<CreateSavedMealResponse> {
    const response = await api.post<CreateSavedMealResponse>(
        "/diet/meals/saved-meal/new",
        payload,
    );
    return response.data;
}

export async function getSavedMeals(): Promise<SavedMeal[]> {
    const response = await api.get<{ saved_meals: SavedMeal[] }>(
        "/diet/meals/saved-meal/all",
    );
    return response.data.saved_meals;
}

export async function getSavedMealById(id: number): Promise<SavedMeal> {
    const response = await api.get<{ saved_meal: SavedMeal }>(
        `/diet/meals/saved-meal/${id}`,
    );
    return response.data.saved_meal;
}

export async function updateSavedMeal(
    savedMealId: number,
    payload: { name: string; items: SavedMealItemPayload[] },
): Promise<void> {
    await api.put(`/diet/meals/saved-meal/${savedMealId}`, payload);
}

export async function deleteSavedMeal(
    savedMealId: number,
    options?: { force?: boolean },
): Promise<void> {
    const config =
        options?.force === true
            ? { params: { force: "true" as const } }
            : undefined;
    await api.delete(`/diet/meals/saved-meal/${savedMealId}`, config);
}

export async function previewSavedMealDelete(
    savedMealId: number,
): Promise<SavedMealDeleteDependentsInfo> {
    const response = await api.delete<SavedMealDeleteDependentsInfo>(
        `/diet/meals/saved-meal/${savedMealId}`,
    );
    return response.data;
}

export async function createCompositeFood(body: {
    name: string;
    items: { food_id: number; amount: number }[];
}): Promise<CreateCompositeFoodResponse> {
    const response = await api.post<CreateCompositeFoodResponse>(
        "/diet/meals/composite-food/new",
        body,
    );
    return response.data;
}

export async function createMeal(
    meal: Meal,
    log: boolean,
    options?: { saveToLibrary?: boolean; offset?: number },
): Promise<CreateMealResponse> {
    const body: {
        meal: Meal;
        log: boolean;
        save_to_library?: boolean;
        offset?: number;
    } = {
        meal,
        log,
    };
    if (log) {
        body.save_to_library = options?.saveToLibrary === true;
        body.offset = options?.offset ?? 0;
    }
    const response = await api.post<CreateMealResponse>(
        "/diet/meals/meal/new",
        body,
    );
    return response.data;
}

export async function logEditedMeal(
    meal: Meal,
    options?: { plannedSourceMealId?: number; dayId?: number },
): Promise<LogMealResponse> {
    const body: {
        meal: Meal;
        planned_source_meal_id?: number;
        day_id?: number;
    } = { meal };
    const pid = options?.plannedSourceMealId;
    if (pid != null && pid > 0) {
        body.planned_source_meal_id = pid;
    }
    const did = options?.dayId;
    if (did != null && did > 0) {
        body.day_id = did;
    }
    const response = await api.post<LogMealResponse>(
        "/diet/meals/meal/logedited",
        body,
    );
    return response.data;
}

export async function updateLoggedMeal(
    meal: Meal,
    oldMealId: number,
    options?: { dayId?: number },
): Promise<LogMealResponse> {
    const body: { meal: Meal; oldMealID: number; day_id?: number } = {
        meal,
        oldMealID: oldMealId,
    };
    const did = options?.dayId;
    if (did != null && did > 0) {
        body.day_id = did;
    }
    const response = await api.post<LogMealResponse>(
        "/diet/meals/meal/editlogged",
        body,
    );
    return response.data;
}

export async function updatePlanMacros(
    planId: number,
    payload: UpdatePlanMacrosPayload,
): Promise<{ plan: Plan }> {
    const response = await api.put<{ plan: Plan }>(
        `/diet/plans/plan/${planId}`,
        payload,
    );
    return response.data;
}

export async function getAllPlans(): Promise<Plan[]> {
    const response = await api.get<{ plans: Plan[] | null }>("/diet/plans/plan/all");
    return response.data.plans ?? [];
}

export async function createFood(
    food: Food,
    relatedFoodId?: number,
): Promise<CreateFoodResponse> {
    const body: Record<string, unknown> = {
        name: food.name,
        serving_type: food.serving_type,
        serving_amount: food.serving_amount,
        calories: food.calories,
        protein: food.protein,
        fiber: food.fiber,
        carbs: food.carbs,
        fat: food.fat ?? 0,
    };
    if (relatedFoodId != null && relatedFoodId > 0) {
        body.related_food_id = relatedFoodId;
    }
    const response = await api.post<CreateFoodResponse>("/diet/foods", body);
    return response.data;
}

export async function searchMyFoods(
    o: { q: string; limit?: number; offset?: number },
    signal?: AbortSignal,
): Promise<MyFoodsPage> {
    const response = await api.get<MyFoodsPage>("/diet/foods", { params: searchParams(o), signal });
    return response.data;
}

export async function updateFood(id: number, input: FoodInput): Promise<Food> {
    const response = await api.put<CreateFoodResponse>(`/diet/foods/${id}`, input);
    return response.data.food;
}

export async function deleteFood(id: number): Promise<void> {
    await api.delete(`/diet/foods/${id}`);
}

export async function copyPlannedPairs(pairs: CopyPair[], mode: CopyMode): Promise<CopyResult> {
    const response = await api.post<CopyResult>("/diet/meals/planned/copy", { pairs, mode });
    return response.data;
}

export async function undoPlannedCopy(createdIds: number[], replacedIds: number[]): Promise<void> {
    await api.post("/diet/meals/planned/copy/undo", { created_ids: createdIds, replaced_ids: replacedIds });
}

/** Change one day's planned meal (that day only; the saved meal is untouched). Returns the day. */
export async function updatePlannedMeal(
    plannedMealId: number,
    meal: Pick<Meal, "name" | "items">,
): Promise<DietLogsTodayResponse> {
    const response = await api.put<DietLogsTodayResponse>(`/diet/meals/planned/${plannedMealId}`, {
        name: meal.name,
        items: meal.items.map((i) => ({
            food_id: i.food_id,
            amount: i.amount,
            group_id: i.group_id ?? "",
            group_label: i.group_label ?? "",
            composite_food_id: i.composite_food_id ?? null,
        })),
    });
    return response.data;
}

export async function getFoodTags(): Promise<string[]> {
    return (await api.get<{ tags: string[] }>("/diet/foods/tags")).data.tags;
}

/** Replaces the user's tags on a food. */
export async function setFoodTags(foodId: number, tags: string[]): Promise<string[]> {
    return (await api.put<{ tags: string[] }>(`/diet/foods/${foodId}/tags`, { tags })).data.tags;
}
