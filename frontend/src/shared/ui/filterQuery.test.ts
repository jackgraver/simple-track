import { describe, expect, it } from "vitest";
import { browse, completeFiltersText, filterParams, filterText, mayBecomeFilter, plainText, type QueryFilter, suggest, tokenize } from "./filterQuery";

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
    it("shows three values, narrowed by what's typed after the colon", () => {
        const tagged: QueryFilter[] = [{ ...filters[2]!, values: ["breakfast", "cereal", "dinner", "snack"] }];
        const values = (text: string) => suggest(text, text.length, tagged)?.choices.map((c) => c.value);
        expect(values("tag:")).toEqual(["breakfast", "cereal", "dinner"]);
        expect(values("tag:sna")).toEqual(["snack"]);
        expect(values("tag:nope")).toBeUndefined();
    });
    it("stays open on a filter whose values are all used, but not on one without values", () => {
        expect(suggest("low:carbs low:", 14, filters)).toMatchObject({ filter: { key: "low" }, choices: [] });
        expect(suggest("tag:", 4, [{ ...filters[2]!, values: [] }])).toBeNull();
    });
    it("quotes a value with a space and replaces the whole token", () => {
        const s = suggest("a tag:pre b", 9, filters);
        expect(s).toMatchObject({ start: 2, end: 9 });
        expect(s?.choices.map(filterText)).toEqual(['tag:"meal prep"']);
    });
});

describe("browse", () => {
    it("adds at the end, starting with the first filter that has values left", () => {
        expect(browse("oats", filters)).toMatchObject({ start: 4, end: 4, filter: { key: "high" } });
        expect(browse("high:protein high:carbs ", filters)).toMatchObject({ start: 24, filter: { key: "low" } });
    });
    it("replaces a filter left without a value", () => {
        expect(browse("oats low: ", filters)).toMatchObject({ start: 5, end: 10, filter: { key: "low" } });
    });
});
