import type { MachineSetting } from "~/api/workout/types";

/** Trimmed rows ready to save: a row without a value is dropped (an untouched template field).
 *  Null when a row has a value but no label. */
export function settingsToSave(settings: readonly MachineSetting[]): MachineSetting[] | null {
    const rows = settings.map((s) => ({ label: s.label.trim(), value: s.value.trim() })).filter((s) => s.value);
    return rows.some((s) => !s.label) ? null : rows;
}

export const MAX_SETTINGS = 20;
export const MAX_SETTING_LENGTH = 60;
export const MAX_NOTES_LENGTH = 1000;

/** A stepper counts notches or holes, never degrees or units. */
export type FieldControl = { kind: "stepper" } | { kind: "choice"; options: readonly string[] };

const stepper: FieldControl = { kind: "stepper" };
const choice = (...options: string[]): FieldControl => ({ kind: "choice", options });

export const KNOWN_FIELDS: ReadonlyMap<string, FieldControl> = new Map([
    ["Bench angle", stepper],
    ["Seat height", stepper],
    ["Back pad", stepper],
    ["Start angle", stepper],
    ["Cable height", stepper],
    ["Bar height", stepper],
    ["Attachment", choice("Rope", "Straight bar", "EZ bar", "V-bar", "Lat bar", "Single handle", "Ankle strap", "None")],
    ["Foot position", choice("Low", "Middle", "High")],
]);

export const TEMPLATES: readonly { name: string; fields: readonly string[] }[] = [
    { name: "Bench", fields: ["Bench angle"] },
    { name: "Pin machine", fields: ["Seat height", "Back pad", "Start angle"] },
    { name: "Cable", fields: ["Cable height", "Attachment"] },
    { name: "Smith", fields: ["Bench angle", "Bar height"] },
    { name: "Plate-loaded machine", fields: ["Seat height", "Back pad", "Foot position"] },
];

/** `text`: a known field holding a value its control can't show. `custom`: a label of the lifter's own. */
export type RowControl = FieldControl | { kind: "text" } | { kind: "custom" };

export function controlFor({ label, value }: MachineSetting): RowControl {
    const control = KNOWN_FIELDS.get(label);
    if (!control) return { kind: "custom" };
    const fits = !value || (control.kind === "stepper" ? /^\d{1,6}$/.test(value) : control.options.includes(value));
    return fits ? control : { kind: "text" };
}

export function missingFields(settings: readonly MachineSetting[], labels: Iterable<string>): string[] {
    const present = new Set(settings.map((s) => s.label.trim().toLowerCase()));
    return [...labels].filter((label) => !present.has(label.toLowerCase()));
}

/** The settings with an empty row for each of the labels they lack, up to the row limit. */
export function withFields(settings: readonly MachineSetting[], labels: readonly string[]): MachineSetting[] {
    const added = missingFields(settings, labels).map((label) => ({ label, value: "" }));
    return [...settings, ...added.slice(0, Math.max(0, MAX_SETTINGS - settings.length))];
}
