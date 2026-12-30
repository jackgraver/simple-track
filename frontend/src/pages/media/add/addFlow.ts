import { type CatalogEntry, type LookupResult, MEDIA_TYPES, type MediaStatus, type MediaType } from "~/api/media/types";
import { LOOKUP_SOURCE_LABELS, LENGTH_UNITS, MEDIA_STATUS_LABELS } from "../labels";

export type Candidate =
    | { kind: "saved"; key: string; type: MediaType; entry: CatalogEntry & { saved_id: number } }
    | { kind: "catalog"; key: string; type: MediaType; entry: CatalogEntry }
    | { kind: "online"; key: string; type: MediaType; result: LookupResult };

export type CandidateGroup = { id: "saved" | MediaType; label: string; items: Candidate[] };

const GROUP_LABELS: Record<MediaType, string> = {
    movie: "Movies",
    tv: "TV",
    book: "Books",
    game: "Games",
    anime: "Anime",
    comic: "Comics",
    album: "Albums",
    podcast: "Podcasts",
    other: "Other",
};

export function groupLabel(type: MediaType): string {
    return GROUP_LABELS[type];
}

const externalKey = (source: string, id: string) => `${source}:${id}`;

/**
 * One result list from the shared catalog and the online lookup. What's on your list comes first, then
 * one group per type in `order`: catalog entries, then online matches the catalog doesn't already hold
 * (same source and external id). Online results without a type are dropped.
 */
export function groupCandidates(
    catalog: readonly CatalogEntry[] = [],
    online: readonly LookupResult[] = [],
    order: readonly MediaType[] = MEDIA_TYPES,
): CandidateGroup[] {
    const saved: Candidate[] = [];
    const byType = new Map<MediaType, Candidate[]>();
    const add = (c: Candidate) => byType.set(c.type, [...(byType.get(c.type) ?? []), c]);
    const known = new Set<string>();
    for (const entry of catalog) {
        if (entry.source && entry.external_id) known.add(externalKey(entry.source, entry.external_id));
        if (entry.saved_id !== null) saved.push({ kind: "saved", key: `c${entry.ID}`, type: entry.type, entry: { ...entry, saved_id: entry.saved_id } });
        else add({ kind: "catalog", key: `c${entry.ID}`, type: entry.type, entry });
    }
    for (const result of online) {
        const key = externalKey(result.source, result.external_id);
        if (!result.type || known.has(key)) continue;
        known.add(key);
        add({ kind: "online", key: `o${key}`, type: result.type, result });
    }
    const groups: CandidateGroup[] = saved.length ? [{ id: "saved", label: "On your list", items: saved }] : [];
    for (const type of order) {
        const items = byType.get(type);
        if (items?.length) groups.push({ id: type, label: GROUP_LABELS[type], items });
    }
    return groups;
}

/** Types you add most first (ties keep the usual order), so your usual groups lead the results. */
export function typeOrder(byType: Partial<Record<MediaType, number>> = {}): MediaType[] {
    return [...MEDIA_TYPES].sort((a, b) => (byType[b] ?? 0) - (byType[a] ?? 0));
}

/** "anime and comics": the groups whose online source failed, for the inline notice. */
export function failedLabel(types: readonly MediaType[]): string {
    const names = types.map((t) => GROUP_LABELS[t].toLowerCase());
    return names.length < 2 ? (names[0] ?? "") : `${names.slice(0, -1).join(", ")} and ${names[names.length - 1]}`;
}

/** How many rows a group shows before "Show all". */
export const GROUP_PREVIEW = 3;

export function sourceLabel(source: string): string {
    return LOOKUP_SOURCE_LABELS[source] ?? source;
}

/** The fields a candidate row and the picked card show. */
export type CandidateView = {
    title: string;
    year: number | null;
    creator: string;
    cover: string;
    length: number | null;
    genres: string;
};

export function candidateView(c: Candidate): CandidateView {
    const d = c.kind === "online" ? c.result : c.entry;
    return { title: d.title, year: d.release_year, creator: d.creator, cover: d.cover_url, length: d.length, genres: d.genres };
}

export function subtitle(v: Pick<CandidateView, "year" | "creator">): string {
    return [v.year, v.creator].filter(Boolean).join(" · ");
}

export function lengthLabel(type: MediaType, length: number | null): string {
    return length ? `${length} ${LENGTH_UNITS[type]}` : "";
}

export function addLabel(status: MediaStatus): string {
    return status === "planned" ? "Add to Want to" : `Add as ${MEDIA_STATUS_LABELS[status]}`;
}

export type DraftStep = { kind: "search" } | { kind: "picked"; candidate: Candidate } | { kind: "manual" };

/** Where the add flow was, kept for a short while in case it closed by accident. */
export type AddDraft = {
    filter: MediaType | "all";
    /** The type for adding by hand. */
    type: MediaType;
    q: string;
    step: DraftStep;
    status: MediaStatus;
    progress: string | number;
    finishedAt: string;
    manual: { title: string; creator: string; year: string | number };
};

export const DRAFT_KEY = "media:add:draft";
/** A draft for someone else's list is kept apart from yours. */
export const draftKey = (owner: number | null) => (owner === null ? DRAFT_KEY : `${DRAFT_KEY}:${owner}`);
export const DRAFT_TTL_MS = 10 * 60_000;

type DraftStorage = Pick<Storage, "getItem" | "setItem" | "removeItem">;

/** A draft with nothing typed or picked isn't worth restoring; the type is remembered on its own. */
export function isBlankDraft(d: AddDraft): boolean {
    return d.step.kind === "search" && !d.q.trim();
}

export function saveDraft(storage: DraftStorage, draft: AddDraft, now = Date.now(), key = DRAFT_KEY): void {
    if (isBlankDraft(draft)) storage.removeItem(key);
    else storage.setItem(key, JSON.stringify({ at: now, draft }));
}

export function loadDraft(storage: DraftStorage, now = Date.now(), key = DRAFT_KEY): AddDraft | null {
    const raw = storage.getItem(key);
    if (!raw) return null;
    try {
        const { at, draft } = JSON.parse(raw) as { at: number; draft: AddDraft };
        if (typeof at === "number" && now - at < DRAFT_TTL_MS && draft?.step && draft.filter) return draft;
    } catch {
        // A draft we can't read is as good as none.
    }
    storage.removeItem(key);
    return null;
}

export function clearDraft(storage: DraftStorage, key = DRAFT_KEY): void {
    storage.removeItem(key);
}
