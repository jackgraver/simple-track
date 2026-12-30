import { describe, expect, it } from "vitest";
import { completeFiltersText, filterParams, mayBecomeFilter, plainText, type QueryFilter, suggest, tokenize } from "./filterQuery";

const filters: QueryFilter[] = [
    { key: "high", label: "High in", values: ["protein", "carbs"], tone: "accent", param: "nutrients", paramPrefix: "high-" },
    { key: "low", label: "Low in", values: ["carbs"], tone: "warn", param: "nutrients", paramPrefix: "low-" },
    { key: "tag", label: "Tag", values: ["cereal", "meal prep"], tone: "success", param: "tags" },
];
const parse = (text: string) => tokenize(text, filters);
const labels = (text: string, caret = text.length) => suggest(text, caret, filters)?.items.map((i) => i.label) ?? [];

describe("parsing", () => {
    it("separates filters from the search text", () => {
        const tokens = parse('oat high:protein tag:"meal prep" LOW:Carbs bar');
        expect(plainText(tokens)).toBe("oat bar");
        expect(filterParams(tokens)).toEqual({ nutrients: "high-protein,low-carbs", tags: "meal prep" });
    });
    it("leaves unknown keys and stray quotes in the search text", () => {
        expect(plainText(parse('brand:x 6" sub'))).toBe('brand:x 6" sub');
    });
    it("neither filters by nor searches for an incomplete value", () => {
        const tokens = parse("oat high:pro");
        expect(plainText(tokens)).toBe("oat");
        expect(filterParams(tokens)).toEqual({});
    });
    it("keeps complete filters when the text is cleared", () => {
        expect(completeFiltersText(parse("oat high:protein tag:nope"))).toBe("high:protein ");
    });
});

describe("mayBecomeFilter", () => {
    it.each(["h", "hi", "oat LO", "tag"])("holds for %j", (text) => expect(mayBecomeFilter(text, filters)).toBe(true));
    it.each(["", "hip", "hi ", "high:", "high:protein", "lo oat"])("doesn't for %j", (text) =>
        expect(mayBecomeFilter(text, filters)).toBe(false),
    );
});

describe("suggestions", () => {
    it("offers keys and values for a plain word", () => {
        expect(labels("oat hi")).toEqual(["high:"]);
        expect(labels("car")).toEqual(["high:carbs", "low:carbs"]);
        expect(labels("chicken")).toEqual([]);
        expect(labels("high:protein ")).toEqual([]);
    });
    it("offers a key's values after the colon, minus those already used", () => {
        expect(labels("high:")).toEqual(["protein", "carbs"]);
        expect(labels("high:protein high:")).toEqual(["carbs"]);
        expect(labels("high:protein")).toEqual([]);
    });
    it("quotes a value with a space and replaces the whole token", () => {
        expect(suggest("a tag:pre b", 9, filters)).toMatchObject({ start: 2, end: 9, items: [{ insert: 'tag:"meal prep" ' }] });
    });
});
