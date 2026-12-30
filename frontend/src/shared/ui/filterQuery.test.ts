import { describe, expect, it } from "vitest";
import { browse, browseSuggestions, completeFiltersText, filterParams, filterText, mayBecomeFilter, plainText, type QueryFilter, suggest, tokenize } from "./filterQuery";

const filters: QueryFilter[] = [
    { key: "high", label: "High in", values: ["protein", "carbs"], tone: "accent", param: "nutrients", paramPrefix: "high-" },
    { key: "low", label: "Low in", values: ["carbs"], tone: "warn", param: "nutrients", paramPrefix: "low-" },
    { key: "tag", label: "Tag", values: ["cereal", "meal prep"], tone: "success", param: "tags" },
];
const parse = (text: string) => tokenize(text, filters);
const labels = (text: string, caret = text.length) => suggest(text, caret, filters)?.choices.map(filterText) ?? [];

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
    it("ignores filters left without a value", () => {
        const tokens = parse("low: tag: cereal");
        expect(plainText(tokens)).toBe("cereal");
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
    it("offers a filter's values for the start of its name, and matching values for another word", () => {
        expect(labels("oat hi")).toEqual(["high:protein", "high:carbs"]);
        expect(labels("car")).toEqual(["high:carbs", "low:carbs"]);
        expect(labels("h")).toEqual([]);
        expect(labels("chicken")).toEqual([]);
        expect(labels("high:protein ")).toEqual([]);
    });
    it("offers a key's values after the colon, minus those already used", () => {
        expect(labels("high:")).toEqual(["high:protein", "high:carbs"]);
        expect(labels("high:protein high:")).toEqual(["high:carbs"]);
        expect(labels("high:protein")).toEqual([]);
    });
    it("quotes a value with a space and replaces the whole token", () => {
        const s = suggest("a tag:pre b", 9, filters);
        expect(s).toMatchObject({ start: 2, end: 9 });
        expect(s?.choices.map(filterText)).toEqual(['tag:"meal prep"']);
    });
});

describe("browse", () => {
    it("adds at the end, starting with the first filter that has values left", () => {
        expect(browse("oats", filters)).toMatchObject({ start: 4, end: 4, key: "high" });
        expect(browse("high:protein high:carbs ", filters)).toMatchObject({ start: 24, key: "low" });
    });
    it("replaces a filter left without a value", () => {
        expect(browse("oats low: ", filters)).toMatchObject({ start: 5, end: 10, key: "low" });
    });

    const tagged: QueryFilter[] = [{ ...filters[2]!, values: ["breakfast", "cereal", "dinner", "meal prep", "snack"] }];
    const open = { text: "oats low: x", start: 5, end: 9, key: "tag", chosen: true };
    const search = (typed: string, chosen = true) => browseSuggestions({ ...open, chosen }, `oats low:${typed} x`, tagged);
    it("shows three values, narrowed by what's typed after choosing the filter", () => {
        expect(search("")?.choices.map((c) => c.value)).toEqual(["breakfast", "cereal", "dinner"]);
        expect(search("sna")).toMatchObject({ start: 5, end: 12, choices: [{ value: "snack" }] });
    });
    it("ends when the typing is for the food search", () => {
        expect(search("sna", false)).toBeNull();
        expect(search("chicken")).toBeNull();
        expect(browseSuggestions(open, "oats", tagged)).toBeNull();
    });
});
