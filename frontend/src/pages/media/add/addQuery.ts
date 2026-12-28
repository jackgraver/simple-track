import type { LocationQuery, LocationQueryRaw, LocationQueryValue } from "vue-router";

/** `?add` opens the add overlay; `?add=<status>` preselects a status, `add_type` a type, `add_q` a search. */
export const ADD_QUERY_KEYS = ["add", "add_type", "add_q"] as const;

type QueryValue = LocationQueryValue | LocationQueryValue[] | undefined;
const one = (v: QueryValue) => (typeof v === "string" && v ? v : undefined);

export function addQuery(status?: QueryValue, type?: QueryValue, q?: QueryValue): LocationQueryRaw {
    const query: LocationQueryRaw = { add: one(status) ?? null };
    const t = one(type);
    if (t) query.add_type = t;
    const search = one(q)?.trim();
    if (search) query.add_q = search;
    return query;
}

export function withoutAddQuery(query: LocationQuery): LocationQuery {
    const rest = { ...query };
    for (const k of ADD_QUERY_KEYS) delete rest[k];
    return rest;
}
