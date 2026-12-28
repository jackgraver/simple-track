import { apiDELETE, apiGET, apiPATCH, apiPOST, apiPUT } from '~/api/client';
import type {
    ActivityLevel,
    BodyWeightLog,
    WeightImportResult,
    DrinkSizePreset,
    GroceryItem,
    ParsedGroceryLine,
    StepLog,
    UserProfile,
    WaterLog,
    WaterSettings,
} from '~/api/tracking/types';
import type { Ymd } from '~/utils/day';

export async function fetchProfile(): Promise<UserProfile | null> {
    const res = await apiGET<{ profile: UserProfile | null }>('/tracking/profile');
    return res.profile ?? null;
}

export async function saveProfile(body: {
    height_in: number;
    age: number;
    sex: 'male' | 'female';
    activity_level?: ActivityLevel;
}): Promise<UserProfile> {
    const res = await apiPUT<{ profile: UserProfile }>('/tracking/profile', {
        ...body,
        activity_level: body.activity_level ?? 'moderately_active',
    });
    return res.profile;
}

export async function fetchWeightLogs(limit?: number): Promise<BodyWeightLog[]> {
    const params = limit != null && limit > 0 ? { limit } : undefined;
    const res = await apiGET<{ logs: BodyWeightLog[] }>('/tracking/weight', { params });
    return res.logs ?? [];
}

export async function importWeightCsv(csv: string): Promise<WeightImportResult> {
    return apiPOST<WeightImportResult>('/tracking/weight/import', { csv });
}

export async function saveWeight(date: Ymd, weightLbs: number): Promise<BodyWeightLog> {
    const res = await apiPOST<{ log: BodyWeightLog }>('/tracking/weight', {
        date,
        weight_lbs: weightLbs,
    });
    return res.log;
}

export async function deleteWeight(date: BodyWeightLog['date']): Promise<void> {
    await apiDELETE(`/tracking/weight/${date}`);
}

export async function fetchStepLogs(limit?: number): Promise<StepLog[]> {
    const params = limit != null && limit > 0 ? { limit } : undefined;
    const res = await apiGET<{ logs: StepLog[] }>('/tracking/steps', { params });
    return res.logs ?? [];
}

export async function fetchGroceryItems(): Promise<GroceryItem[]> {
    const res = await apiGET<{ items: GroceryItem[] }>('/tracking/grocery/items');
    return res.items ?? [];
}

export async function createGroceryItem(name: string, clientId: string): Promise<GroceryItem> {
    const res = await apiPOST<{ item: GroceryItem }>('/tracking/grocery/items', {
        name,
        client_id: clientId,
    });
    return res.item;
}

export async function parseGroceryList(text: string): Promise<ParsedGroceryLine[]> {
    const res = await apiPOST<{ lines: ParsedGroceryLine[] }>(
        '/tracking/grocery/items/parse',
        { text },
    );
    return res.lines ?? [];
}

export async function createGroceryItems(
    names: string[],
): Promise<{ items: GroceryItem[]; skipped: string[] }> {
    const res = await apiPOST<{ items: GroceryItem[]; skipped: string[] }>(
        '/tracking/grocery/items/bulk',
        { names },
    );
    return { items: res.items ?? [], skipped: res.skipped ?? [] };
}

/** `ref` is the numeric id or the item's client_id (the server accepts either). */
export async function completeGroceryItem(ref: number | string): Promise<GroceryItem> {
    const res = await apiPATCH<{ item: GroceryItem }>(
        `/tracking/grocery/items/${ref}/complete`,
        {},
    );
    return res.item;
}

/** Moves the item to the end of the list. `ref` is the numeric id or the client_id, as for complete. */
export async function moveGroceryItemToBottom(ref: number | string): Promise<GroceryItem> {
    const res = await apiPATCH<{ item: GroceryItem }>(
        `/tracking/grocery/items/${ref}/move-to-bottom`,
        {},
    );
    return res.item;
}

export async function deleteGroceryItem(id: number): Promise<void> {
    await apiDELETE(`/tracking/grocery/items/${id}`);
}

export async function fetchGrocerySuggestions(query: string, signal?: AbortSignal): Promise<string[]> {
    const res = await apiGET<{ suggestions: string[] }>('/tracking/grocery/suggestions', {
        params: { q: query },
        signal,
    });
    return res.suggestions ?? [];
}

export async function saveSteps(date: Ymd, steps: number): Promise<StepLog> {
    const res = await apiPOST<{ log: StepLog }>('/tracking/steps', {
        date,
        steps,
    });
    return res.log;
}

export async function fetchWaterLogs(date: Ymd): Promise<WaterLog[]> {
    const res = await apiGET<{ logs: WaterLog[] }>('/tracking/water', { params: { date } });
    return res.logs ?? [];
}

export async function saveWater(
    date: Ymd,
    amountOz: number,
    presetId?: number,
    clientId?: string,
): Promise<WaterLog> {
    const body: Record<string, unknown> = {
        date,
        amount_oz: amountOz,
    };
    if (clientId) body.client_id = clientId;
    if (presetId != null) body.preset_id = presetId;
    const res = await apiPOST<{ log: WaterLog }>('/tracking/water', body);
    return res.log;
}

/** `ref` is the numeric id or the entry's client_id. */
export async function deleteWater(ref: number | string): Promise<void> {
    await apiDELETE(`/tracking/water/${ref}`);
}

export async function fetchDrinkSizePresets(): Promise<DrinkSizePreset[]> {
    const res = await apiGET<{ presets: DrinkSizePreset[] }>('/tracking/water/presets');
    return res.presets ?? [];
}

export async function createDrinkSizePreset(
    name: string,
    amountOz: number,
): Promise<DrinkSizePreset> {
    const res = await apiPOST<{ preset: DrinkSizePreset }>('/tracking/water/presets', {
        name,
        amount_oz: amountOz,
    });
    return res.preset;
}

export async function updateDrinkSizePreset(
    id: number,
    name: string,
    amountOz: number,
): Promise<DrinkSizePreset> {
    const res = await apiPUT<{ preset: DrinkSizePreset }>(`/tracking/water/presets/${id}`, {
        name,
        amount_oz: amountOz,
    });
    return res.preset;
}

export async function deleteDrinkSizePreset(id: number): Promise<void> {
    await apiDELETE(`/tracking/water/presets/${id}`);
}

export async function fetchWaterSettings(): Promise<WaterSettings> {
    return (await apiGET<{ settings: WaterSettings }>('/tracking/water/settings')).settings;
}

export async function saveWaterSettings(changes: Partial<WaterSettings>): Promise<WaterSettings> {
    return (await apiPUT<{ settings: WaterSettings }>('/tracking/water/settings', changes)).settings;
}

/** Fills in only the settings the user never chose. */
export async function importWaterSettings(saved: Partial<WaterSettings>): Promise<WaterSettings> {
    return (await apiPOST<{ settings: WaterSettings }>('/tracking/water/settings/import', saved)).settings;
}
