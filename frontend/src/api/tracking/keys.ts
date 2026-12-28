import type { Ymd } from "~/utils/day";

export const trackingKeys = {
    all: ['tracking'] as const,
    weight: ['tracking', 'weight'] as const,
    profile: ['tracking', 'profile'] as const,
    steps: ['tracking', 'steps'] as const,
    groceryItems: ['tracking', 'grocery', 'items'] as const,
    /** Base of every suggestions query; `useServerSearch` appends the search term. */
    grocerySuggestionsAll: ['tracking', 'grocery', 'suggestions'] as const,
    /** Prefix of every per-date water log query. Does not include presets. */
    waterLogsAll: ['tracking', 'water', 'logs'] as const,
    water: (date: Ymd) => ['tracking', 'water', 'logs', date] as const,
    waterPresets: ['tracking', 'water', 'presets'] as const,
    waterSettings: ['tracking', 'water', 'settings'] as const,
    mutations: {
        saveActivityLevel: ['tracking', 'mutation', 'activity-level-save'] as const,
        addWater: ['tracking', 'mutation', 'water-add'] as const,
        deleteWater: ['tracking', 'mutation', 'water-delete'] as const,
        saveWaterSettings: ['tracking', 'mutation', 'water-settings-save'] as const,
        saveWeight: ['tracking', 'mutation', 'weight-save'] as const,
        deleteWeight: ['tracking', 'mutation', 'weight-delete'] as const,
        saveSteps: ['tracking', 'mutation', 'steps-save'] as const,
        groceryCreate: ['tracking', 'grocery', 'create'] as const,
        groceryComplete: ['tracking', 'grocery', 'complete'] as const,
        groceryMoveToBottom: ['tracking', 'grocery', 'move-to-bottom'] as const,
    },
};
