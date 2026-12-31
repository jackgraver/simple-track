import type { MachineSetting } from "~/api/workout/types";

/** Trimmed rows ready to save: a row without a value is dropped (an untouched template field).
 *  Null when a row has a value but no label. */
export function settingsToSave(settings: readonly MachineSetting[]): MachineSetting[] | null {
    const rows = settings.map((s) => ({ label: s.label.trim(), value: s.value.trim() })).filter((s) => s.value);
    return rows.some((s) => !s.label) ? null : rows;
}
