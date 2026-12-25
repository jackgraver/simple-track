/** One `key:value` filter that can be typed into a `FilterInput`. */
export type QueryFilter = {
    /** The word before the colon, lowercase. */
    key: string;
    label: string;
    values: readonly string[];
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

export type Suggestion = { label: string; hint?: string; insert: string };
export type Suggestions = { heading: string; start: number; end: number; items: Suggestion[]; picksValue: boolean };

const MAX_SUGGESTIONS = 8;
const unquote = (s: string) => s.replace(/"/g, "").trim().toLowerCase();
const filterText = (f: QueryFilter, value: string) => `${f.key}:${/\s/.test(value) ? `"${value}"` : value}`;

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

/** The search text left once the filters are taken out. */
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

/** Only the complete filters, ready to type after. */
export const filtersOnly = (tokens: readonly QueryToken[]) =>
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

const keySuggestion = (f: QueryFilter): Suggestion => ({ label: `${f.key}:`, hint: f.label, insert: `${f.key}:` });

export const allKeys = (text: string, filters: readonly QueryFilter[]): Suggestions => ({
    heading: "Filters",
    start: text.length,
    end: text.length,
    items: filters.filter((f) => f.values.length).map(keySuggestion),
    picksValue: false,
});

/** What could complete the token the caret is in. */
export function suggest(text: string, caret: number, filters: readonly QueryFilter[]): Suggestions | null {
    const tokens = tokenize(text, filters);
    const token = tokens.find((t) => t.start < caret && caret <= t.end);
    if (!token) return null;
    const { start, end, filter } = token;

    if (filter && caret > start + filter.key.length) {
        const typed = unquote(text.slice(start + filter.key.length + 1, caret));
        const used = tokens.filter((t) => t !== token && t.filter === filter).map((t) => t.match);
        const free = filter.values.filter((v) => !used.includes(v) && v.toLowerCase().includes(typed));
        const isComplete = free.length === 1 && free[0] === token.match;
        if (!free.length || isComplete) return null;
        const startsWithTyped = (v: string) => Number(v.toLowerCase().startsWith(typed));
        const items = free
            .sort((a, b) => startsWithTyped(b) - startsWithTyped(a))
            .slice(0, MAX_SUGGESTIONS)
            .map((v) => ({ label: v, insert: `${filterText(filter, v)} ` }));
        return { heading: filter.label, start, end, items, picksValue: true };
    }

    const typed = text.slice(start, caret).toLowerCase();
    const available = filters.filter((f) => f.values.length);
    const items = available.filter((f) => f.key.startsWith(typed)).map(keySuggestion);
    if (typed.length >= 2) {
        for (const f of available) {
            for (const v of f.values) {
                if (!v.toLowerCase().startsWith(typed)) continue;
                items.push({ label: filterText(f, v), hint: f.label, insert: `${filterText(f, v)} ` });
            }
        }
    }
    return items.length ? { heading: "Filters", start, end, items: items.slice(0, MAX_SUGGESTIONS), picksValue: false } : null;
}
