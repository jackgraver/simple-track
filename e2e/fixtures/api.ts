import type { APIRequestContext, APIResponse } from '@playwright/test';

/** The day `n` days before the suite's default today (E2E_EPOCH, 2026-01-15); negative = ahead. */
export const dayAgo = (n: number) => new Date(Date.UTC(2026, 0, 15 - n)).toISOString().slice(0, 10);

/**
 * Typed arrange helpers over the app's real API (bound to this worker's backend, authenticated).
 * Grow this per module (README: "Arrange via API, act and assert via UI"). Paths are backend paths,
 * without the /api prefix the browser uses.
 */
export class Api {
  constructor(
    readonly request: APIRequestContext,
    readonly baseUrl: string,
  ) {}

  private async check(r: APIResponse, what: string): Promise<APIResponse> {
    if (!r.ok()) throw new Error(`${what}: ${r.status()} ${await r.text()}`);
    return r;
  }

  async get<T = unknown>(path: string): Promise<T> {
    return (await this.check(await this.request.get(this.baseUrl + path), `GET ${path}`)).json();
  }

  async post<T = unknown>(path: string, data?: unknown): Promise<T> {
    return (await this.check(await this.request.post(this.baseUrl + path, { data }), `POST ${path}`)).json();
  }

  async patch<T = unknown>(path: string, data?: unknown): Promise<T> {
    return (await this.check(await this.request.patch(this.baseUrl + path, { data }), `PATCH ${path}`)).json();
  }

  async put<T = unknown>(path: string, data?: unknown): Promise<T> {
    return (await this.check(await this.request.put(this.baseUrl + path, { data }), `PUT ${path}`)).json();
  }

  async delete(path: string): Promise<void> {
    await this.check(await this.request.delete(this.baseUrl + path), `DELETE ${path}`);
  }

  // --- diet ---

  createFood(food: { name: string; serving_type?: string; serving_amount?: number; calories?: number; protein?: number }) {
    return this.post<{ food: { ID: number; name: string } }>('/diet/foods', {
      serving_type: 'g',
      serving_amount: 100,
      calories: 100,
      protein: 10,
      ...food,
    });
  }

  // --- gym ---

  /** Log a set through the real per-set endpoint (idempotent by client_id). `date` is YYYY-MM-DD. */
  logSet(set: {
    exerciseId: number;
    reps: number;
    weight: number;
    date: string;
    clientId?: string;
    /** One side of a unilateral exercise; omitted for a bilateral set. */
    side?: 'left' | 'right';
    /** The first side's clientId, on both sides of a set number (as the logger stores it). */
    pairId?: string;
    /** Plates per side on a 45 lb bar, e.g. { 45: 1, 10: 2 }. */
    platesPerSide?: Record<string, number>;
  }) {
    return this.post<{ set: { ID: number; reps: number; weight: number }; created: boolean }>('/workout/sets', {
      client_id: set.clientId ?? crypto.randomUUID(),
      date: set.date,
      exercise_id: set.exerciseId,
      reps: set.reps,
      weight: set.weight,
      weight_setup: '',
      ...(set.side && { side: set.side }),
      ...(set.pairId && { pair_id: set.pairId }),
      ...(set.platesPerSide && { plate_setup: { base: 45, mode: 'per_side', plates: set.platesPerSide } }),
    });
  }

  /** The signed-in user's own settings for an exercise; omitted fields are left alone. */
  saveExerciseSettings(exerciseId: number, settings: { base_weight?: number | null; weight_step?: number | null }) {
    return this.put(`/workout/exercises/${exerciseId}/settings`, settings);
  }

  // --- finances ---

  async createAccount(a: { name: string; kind?: string; opening_balance?: number; balance_date?: string }) {
    const r = await this.post<{ account: { ID: number; name: string } }>('/money/accounts', {
      kind: 'savings',
      institution: '',
      notes: '',
      balance_date: '2026-01-10',
      ...a,
    });
    return r.account;
  }

  addTransaction(accountId: number, t: { kind: 'deposit' | 'withdrawal'; amount: number; date: string; note?: string }) {
    return this.post(`/money/accounts/${accountId}/transactions`, { note: '', ...t });
  }

  // --- grocery ---

  async createGroceryItem(name: string) {
    const r = await this.post<{ item: { ID: number; name: string } }>('/tracking/grocery/items', { name });
    return r.item;
  }

  deleteGroceryItem(id: number) {
    return this.delete(`/tracking/grocery/items/${id}`);
  }

  // --- sharing ---

  /** The signed-in user's id. */
  async myId() {
    return (await this.get<{ user: { ID: number } }>('/auth/me')).user.ID;
  }

  groceryMembership() {
    return this.get<GroceryMembership>('/sharing/grocery');
  }

  /** Share a part of this user's data ("diet", "gym.plans") with `granteeId`; inherit takes it back. */
  setGrant(granteeId: number, node: string, access: 'read' | 'write' | 'inherit') {
    return this.put('/sharing/grants', { grantee_id: granteeId, node, access });
  }

  /** Invites `userId` to this user's grocery list (starting one); returns the list's id. */
  async inviteToGrocery(userId: number) {
    return (await this.post<GroceryMembership>('/sharing/grocery/invites', { user_id: userId })).list!.id;
  }

  acceptGroceryInvite(listId: number) {
    return this.post<GroceryMembership>(`/sharing/grocery/invites/${listId}/accept`);
  }

  // --- tracking ---

  saveWeight(date: string, weight_lbs: number) {
    return this.post('/tracking/weight', { date, weight_lbs });
  }

  // gym session

  /** A new routine in a program (no blocks), optionally on a weekday (0 = Sunday). Returns its id. */
  async createPlan(programId: number, name: string, dayOfWeek?: number) {
    const r = await this.post<{ plan: { ID: number } }>(`/workout/programs/${programId}/plans`, { name, day_of_week: dayOfWeek });
    return r.plan.ID;
  }

  /** Adds a block to a workout plan (last, or at `position`). Returns the plan block's id. */
  async addPlanBlock(
    planId: number,
    block: {
      type: 'mobility' | 'lifts' | 'cardio';
      label?: string;
      mobility_items?: string[];
      cardio_type?: string;
      cardio_minutes?: number;
      position?: number;
      exercise_ids?: number[];
    },
  ) {
    const r = await this.post<{ block: { id: number } }>(`/workout/plans/${planId}/blocks`, block);
    return r.block.id;
  }

  /** The day's log blocks, in order (`GET /workout/logs/previous`). */
  async logBlocks(date: string) {
    const r = await this.get<{ blocks: { id: number; type: string; label: string; done_at: string | null; skipped_exercise_ids?: number[] }[] }>(
      `/workout/logs/previous?date=${date}`,
    );
    return r.blocks;
  }

  async setLogBlockDone(blockId: number, done = true) {
    await this.patch(`/workout/logs/blocks/${blockId}`, { done });
  }

  // diet home

  /** A saved meal from catalogue foods (`amount` is a multiple of the food's serving). Returns its id. */
  async createSavedMeal(name: string, items: { food_id: number; amount: number; group_id?: string; group_label?: string }[]) {
    const r = await this.post<{ saved_meal_id: number }>('/diet/meals/saved-meal/new', {
      name,
      items: items.map((i) => ({ group_id: '', group_label: '', composite_food_id: null, ...i })),
    });
    return r.saved_meal_id;
  }

  /** Plan a saved meal on a day (`daysAgo` as in `dayAgo`). Returns the day as the app loads it. */
  addPlannedFromSaved(savedMealId: number, daysAgo = 0) {
    return this.post<DietDayResponse>('/diet/meals/planned/from-saved', {
      saved_meal_id: savedMealId,
      date: dayAgo(daysAgo),
      client_id: crypto.randomUUID(),
    });
  }

  /** Log a planned meal (by its `meal_id`) on a day row, as the Log button does. */
  logPlannedMeal(mealId: number, dayId: number) {
    return this.post<DietDayResponse>('/diet/meals/meal/log-planned', { meal_id: mealId, day_id: dayId });
  }

  quickLog({ daysAgo = 0, ...entry }: { name: string; calories: number; protein?: number; carbs?: number; fat?: number; fiber?: number; daysAgo?: number }) {
    return this.post<DietDayResponse>('/diet/meals/quick-log', {
      protein: 0,
      carbs: 0,
      fat: 0,
      fiber: 0,
      date: dayAgo(daysAgo),
      client_id: crypto.randomUUID(),
      ...entry,
    });
  }

  /** The day as the diet page loads it. */
  dietDay(daysAgo = 0) {
    return this.get<DietDayResponse>(`/diet/logs/today?date=${dayAgo(daysAgo)}`);
  }

  // diet plan

  /** A day's planned meal names in display order, as the day view loads them. */
  async plannedMeals(daysAgo: number): Promise<string[]> {
    const r = await this.dietDay(daysAgo);
    return [...(r.day.plannedMeals ?? [])]
      .sort((a, b) => (a.display_order ?? 0) - (b.display_order ?? 0) || a.ID - b.ID)
      .map((m) => m.meal?.name ?? m.name ?? '');
  }

  /** Drink-size presets are stored in oz. */
  async createDrinkSize(name: string, amount_oz: number) {
    return (await this.post<{ preset: { ID: number; name: string; amount_oz: number } }>('/tracking/water/presets', { name, amount_oz })).preset;
  }

  // diet logmeal

  savedMeals() {
    return this.get<{
      saved_meals: { ID: number; name: string; items: { food_id: number; amount: number; group_id: string; group_label: string }[] }[];
    }>('/diet/meals/saved-meal/all');
  }

  /** A logged meal on a day built from catalogue foods, without the UI. */
  async logCatalogueMeal(name: string, items: { food_id: number; amount: number }[], daysAgo = 0) {
    const r = await this.post<{ meal_id: number }>('/diet/meals/meal/new', {
      meal: { name, items: items.map((i) => ({ group_id: '', group_label: '', composite_food_id: null, ...i })) },
      log: true,
      save_to_library: false,
      date: dayAgo(daysAgo),
    });
    return r.meal_id;
  }

  allFoods() {
    return this.get<{ foods: { ID: number; name: string; calories: number }[] }>('/diet/meals/food/all');
  }

  // diet targets

  /** Body profile (height, age, sex, activity). Gives /diet/targets a formula TDEE to anchor the goal chips on. */
  saveProfile(p: { height_in: number; age: number; sex: 'male' | 'female'; activity_level?: string }) {
    return this.request
      .put(this.baseUrl + '/tracking/profile', { data: { activity_level: 'moderately_active', ...p } })
      .then((r) => this.check(r, 'PUT /tracking/profile'));
  }

  /** The profile row (null before it is saved). */
  async profile() {
    return (await this.get<{ profile: { activity_level: string } | null }>('/tracking/profile')).profile;
  }

  /** Every diet plan row, as the targets history lists them. */
  async dietPlans() {
    return (
      await this.get<{ plans: { ID: number; name: string; calories: number; protein: number; carbs: number; fat: number; fiber: number; effective_from: string }[] }>(
        '/diet/plans/plan/all',
      )
    ).plans;
  }

  async waterSettings() {
    return (await this.get<{ settings: { goal_oz: number | null; display_unit: 'oz' | 'ml' | null } }>('/tracking/water/settings')).settings;
  }

  saveWaterSettings(changes: { goal_oz?: number; display_unit?: 'oz' | 'ml' }) {
    return this.put('/tracking/water/settings', changes);
  }

  async drinkSizes() {
    return (await this.get<{ presets: { ID: number; name: string; amount_oz: number }[] }>('/tracking/water/presets')).presets;
  }
}

/** A meal inside a diet day (planned or logged). */
export interface DietMeal {
  ID: number;
  name: string;
  items: { food_id: number; amount: number; group_id: string; group_label: string }[];
}

/** The diet day response (`GET /diet/logs/today`, and every day write), loosely typed. */
export interface DietDayResponse {
  day: {
    ID: number;
    plan: { ID: number; name: string; calories: number; protein: number };
    plannedMeals: { ID: number; meal_id: number; display_order?: number; name?: string; meal: DietMeal }[];
    loggedMeals: { ID: number; meal_id: number; meal: DietMeal }[];
  };
  totalCalories: number;
  totalProtein: number;
  totalCarbs: number;
  totalFat: number;
}

export interface GroceryMembership {
  list: { id: number; members: { user_id: number; username: string; status: 'pending' | 'accepted' }[] } | null;
  invites: { id: number }[];
}
