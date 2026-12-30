/** One `key:value` filter that can be typed into a `FilterInput`. */
export type QueryFilter = {
    /** The word before the colon, lowercase. */
    key: string;
    label: string;
    values: readonly string[];
    /** Text colour of a value in the suggestions, e.g. a macro's. */
    valueClass?: Readonly<Record<string, string>>;
    tone: "accent" | "warn" | "success";
    /** Request parameter the picked values go to, comma-separated, each with `paramPrefix`. */
    param: string;
    paramPrefix?: string;
};

export type QueryToken = {
    start: number;
    end: number;
    raw: string;
    /** Set when the token is `key:…` for a known key. */
    filter?: QueryFilter;
    /** What follows the colon, without quotes. */
    value: string;
    /** The filter's value it names; undefined while it's incomplete or unknown. */
    match?: string;
};

export type Choice = { filter: QueryFilter; value: string };
export type Suggestions = {
    /** The text a picked choice replaces. */
    start: number;
    end: number;
    /** The filter whose values these are; unset when a plain word matched values of any filter. */
    filter?: QueryFilter;
    choices: Choice[];
    /** What was typed after the colon. */
    typedValue: string;
    /** A filter was asked for, so Enter picks a value rather than a search result. */
    picksValue: boolean;
};

const MAX_VALUES = 3;
const MIN_WORD_LENGTH = 2;
const unquote = (s: string) => s.replace(/"/g, "").trim().toLowerCase();
export const filterText = ({ filter: f, value }: Choice) => `${f.key}:${/\s/.test(value) ? `"${value}"` : value}`;

export function tokenize(text: string, filters: readonly QueryFilter[]): QueryToken[] {
    return [...text.matchAll(/([a-z]+):("[^"]*"?|\S*)|\S+/gi)].map((m) => {
        const raw = m[0];
        const token = { start: m.index, end: m.index + raw.length, raw };
        const filter = filters.find((f) => f.key === m[1]?.toLowerCase());
        if (!filter) return { ...token, value: "" };
        const value = unquote(m[2] ?? "");
        return { ...token, filter, value, match: filter.values.find((v) => v.toLowerCase() === value) };
    });
}

export const plainText = (tokens: readonly QueryToken[]) =>
    tokens
        .filter((t) => !t.filter)
        .map((t) => t.raw)
        .join(" ");

/** The word being typed at the end could still turn into a filter ("hi" into "high:"). */
export function mayBecomeFilter(text: string, filters: readonly QueryFilter[]): boolean {
    const last = tokenize(text, filters).pop();
    if (!last || last.filter || last.end < text.length) return false;
    return filters.some((f) => f.key.startsWith(last.raw.toLowerCase()));
}

export const completeFiltersText = (tokens: readonly QueryToken[]) =>
    tokens
        .filter((t) => t.match !== undefined)
        .map((t) => `${t.raw} `)
        .join("");

export function filterParams(tokens: readonly QueryToken[]): Record<string, string> {
    const params: Record<string, string> = {};
    for (const { filter, match } of tokens) {
        if (!filter || match === undefined) continue;
        const value = (filter.paramPrefix ?? "") + match;
        params[filter.param] = params[filter.param] ? `${params[filter.param]},${value}` : value;
    }
    return params;
}

export const usableFilters = (filters: readonly QueryFilter[]) => filters.filter((f) => f.values.length);

/** The filter's values containing `typed` that aren't in the text yet; the token being replaced doesn't count. */
function freeChoices(filter: QueryFilter, tokens: readonly QueryToken[], replacedFrom: number, typed = ""): Choice[] {
    const used = tokens.filter((t) => t.filter === filter && t.start !== replacedFrom).map((t) => t.match);
    const startsWithTyped = (v: string) => Number(v.toLowerCase().startsWith(typed));
    return filter.values
        .filter((v) => !used.includes(v) && v.toLowerCase().includes(typed))
        .sort((a, b) => startsWithTyped(b) - startsWithTyped(a))
        .map((value) => ({ filter, value }));
}

export function suggest(text: string, caret: number, filters: readonly QueryFilter[]): Suggestions | null {
    const tokens = tokenize(text, filters);
    const token = tokens.find((t) => t.start < caret && caret <= t.end);
    if (!token) return null;
    const { start, end, filter } = token;

    if (filter && caret > start + filter.key.length) {
        const typedValue = unquote(text.slice(start + filter.key.length + 1, caret));
        const matching = freeChoices(filter, tokens, start, typedValue);
        const isComplete = matching.length === 1 && matching[0]?.value === token.match;
        if (!matching.length || isComplete) return null;
        return { start, end, filter, choices: matching.slice(0, MAX_VALUES), typedValue, picksValue: true };
    }

    const word = text.slice(start, caret).toLowerCase();
    if (word.length < MIN_WORD_LENGTH) return null;
    const usable = usableFilters(filters);
    const named = usable.find((f) => f.key.startsWith(word));
    const startsWithWord = (c: Choice) => c.value.toLowerCase().startsWith(word);
    const choices = named
        ? freeChoices(named, tokens, start).slice(0, MAX_VALUES)
        : usable.flatMap((f) => freeChoices(f, tokens, start, word).filter(startsWithWord).slice(0, MAX_VALUES));
    return choices.length ? { start, end, filter: named, choices, typedValue: "", picksValue: false } : null;
}

/** The filter menu held open on one filter, whatever the caret is in. */
export type Browsing = {
    /** The text when it opened, and the part of it a picked value replaces. */
    text: string;
    start: number;
    end: number;
    key: string;
    /** The user chose this filter, so what they type next searches its values. */
    chosen: boolean;
};

/** Opens at the end of the text. A filter left without a value there ("low:") is replaced. */
export function browse(text: string, filters: readonly QueryFilter[]): Browsing | null {
    const tokens = tokenize(text, filters);
    const last = tokens[tokens.length - 1];
    const unfinished = last?.filter && last.match === undefined ? last : undefined;
    const start = unfinished?.start ?? text.length;
    const usable = usableFilters(filters);
    const filter = unfinished?.filter ?? usable.find((f) => freeChoices(f, tokens, start).length) ?? usable[0];
    return filter ? { text, start, end: text.length, key: filter.key, chosen: false } : null;
}

/** Null once the text has changed in a way that isn't searching the chosen filter's values. */
export function browseSuggestions(b: Browsing, text: string, filters: readonly QueryFilter[]): Suggestions | null {
    const filter = usableFilters(filters).find((f) => f.key === b.key);
    const before = b.text.slice(0, b.end);
    const after = b.text.slice(b.end);
    if (!filter || text.length < b.text.length || !text.startsWith(before) || !text.endsWith(after)) return null;
    const end = text.length - after.length;
    const typedValue = unquote(text.slice(b.end, end));
    const choices = freeChoices(filter, tokenize(text, filters), b.start, typedValue).slice(0, MAX_VALUES);
    if (typedValue && !(b.chosen && choices.length)) return null;
    return { start: b.start, end, filter, choices, typedValue, picksValue: true };
}
