import { describe, expect, it } from "vitest";
import {
    controlFor,
    KNOWN_FIELDS,
    MAX_SETTINGS,
    missingFields,
    settingsToSave,
    TEMPLATES,
    withFields,
} from "./machineSettings";

const kind = (label: string, value: string) => controlFor({ label, value }).kind;

describe("controlFor", () => {
    it("picks the control from the exact label", () => {
        expect(kind("Seat height", "")).toBe("stepper");
        expect(kind("Seat height", "0")).toBe("stepper");
        expect(kind("Foot position", "High")).toBe("choice");
        expect(kind("Attachment", "")).toBe("text");
        expect(kind("Attachment", "Rope")).toBe("text");
        expect(kind("seat height", "4")).toBe("custom");
        expect(kind("constructor", "4")).toBe("custom");
        expect(kind("", "")).toBe("custom");
    });

    it("falls back to text for a value the control can't show", () => {
        expect(kind("Seat height", "3rd hole")).toBe("text");
        expect(kind("Seat height", "-1")).toBe("text");
        expect(kind("Seat height", "2.5")).toBe("text");
        expect(kind("Foot position", "Wide")).toBe("text");
    });
});

describe("templates", () => {
    it("only use known fields", () => {
        for (const t of TEMPLATES) for (const label of t.fields) expect(KNOWN_FIELDS.has(label)).toBe(true);
    });

    it("add only the missing fields, matching labels without case", () => {
        const settings = [
            { label: "seat HEIGHT", value: "high" },
            { label: "Grip", value: "wide" },
        ];
        expect(withFields(settings, ["Seat height", "Back pad"])).toEqual([...settings, { label: "Back pad", value: "" }]);
        expect(missingFields(settings, ["Seat height", "Back pad"])).toEqual(["Back pad"]);
    });

    it("stop at the row limit without dropping rows", () => {
        const settings = Array.from({ length: MAX_SETTINGS - 1 }, (_, i) => ({ label: `L${i}`, value: "1" }));
        expect(withFields(settings, ["Seat height", "Back pad"])).toHaveLength(MAX_SETTINGS);
        const over = [...settings, ...settings];
        expect(withFields(over, ["Seat height"])).toEqual(over);
    });
});

describe("settingsToSave", () => {
    it("trims, drops rows without a value and rejects a value without a label", () => {
        expect(settingsToSave([{ label: " Seat ", value: " 4 " }, { label: "Back pad", value: "" }])).toEqual([
            { label: "Seat", value: "4" },
        ]);
        expect(settingsToSave([{ label: " ", value: "4" }])).toBeNull();
    });
});
