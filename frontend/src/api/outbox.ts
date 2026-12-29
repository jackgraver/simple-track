import { hashKey, type QueryKey } from "@tanstack/vue-query";

import type { Owner } from "~/api/owner";
import { currentUserId } from "~/utils/userStorage";

/** Bump when the shape of stored `vars` or entries changes; the replayer drops other versions. */
export const OUTBOX_VERSION = "1";

export type OutboxEntry = {
    id: string;
    user: number;
    /** Whose data the write is about (owner.ts): it replays as them even after switching back. Absent: the user's own. */
    owner?: number;
    mutationKey: QueryKey;
    vars: { client_id: string } & Record<string, unknown>;
    /** Strictly increasing across sessions: replay order = tap order. */
    seq: number;
    appVersion: string;
    createdAt: number;
};

const DB_NAME = "st-outbox";
const STORE = "entries";

let lastSeq = 0;
// Writes are chained so they commit in call order, and nothing here ever rejects into the caller.
let queue: Promise<unknown> = Promise.resolve();
let db: Promise<IDBDatabase> | null = null;
let persistAsked = false;

function nextSeq(): number {
    lastSeq = Math.max(lastSeq + 1, Date.now());
    return lastSeq;
}

function openDb(): Promise<IDBDatabase> {
    db ??= new Promise((resolve, reject) => {
        const req = indexedDB.open(DB_NAME, 1);
        req.onupgradeneeded = () => {
            req.result.createObjectStore(STORE, { keyPath: "id" }).createIndex("user", "user");
        };
        req.onsuccess = () => resolve(req.result);
        req.onerror = () => reject(req.error);
        req.onblocked = () => reject(new Error("outbox blocked"));
    });
    db.catch(() => (db = null));
    return db;
}

function wrap<T>(req: IDBRequest<T>): Promise<T> {
    return new Promise((resolve, reject) => {
        req.onsuccess = () => resolve(req.result);
        req.onerror = () => reject(req.error);
    });
}

function enqueue<T>(fallback: T, run: (store: IDBObjectStore) => Promise<T>, mode: IDBTransactionMode): Promise<T> {
    const result = queue.then(async () => {
        const tx = (await openDb()).transaction(STORE, mode);
        const done = new Promise<void>((resolve, reject) => {
            tx.oncomplete = () => resolve();
            tx.onerror = () => reject(tx.error);
            tx.onabort = () => reject(tx.error);
        });
        const value = await run(tx.objectStore(STORE));
        await done;
        return value;
    });
    const safe = result.catch(() => fallback);
    queue = safe;
    return safe;
}

/** Your own entries keep the id they had before sharing, so entries stored by an older build still match. */
export function outboxId(user: number, mutationKey: QueryKey, clientId: string, owner: Owner = null): string {
    const base = `${user}|${hashKey(mutationKey)}|${clientId}`;
    return owner === null ? base : `${base}|${owner}`;
}

function clientIdOf(vars: unknown): string | null {
    const id = (vars as { client_id?: unknown } | null)?.client_id;
    return typeof id === "string" && id !== "" ? id : null;
}

/**
 * Store a call's vars. Synchronous up to the point the write is queued, so call order = seq order.
 * Writing an existing entry (a replay) overwrites it but keeps its seq and createdAt.
 */
export function putOutbox(mutationKey: QueryKey, vars: unknown, owner: Owner = null): void {
    const user = currentUserId.value;
    const clientId = clientIdOf(vars);
    if (user === null || clientId === null) return;
    const seq = nextSeq();
    const createdAt = Date.now();
    const id = outboxId(user, mutationKey, clientId, owner);
    if (!persistAsked) {
        persistAsked = true;
        try {
            void navigator.storage?.persist?.().catch(() => {});
        } catch {
            // best effort
        }
    }
    void enqueue(
        undefined,
        async (store) => {
            const existing = (await wrap(store.get(id))) as OutboxEntry | undefined;
            const entry: OutboxEntry = {
                id,
                user,
                ...(owner !== null && { owner }),
                mutationKey,
                vars: JSON.parse(JSON.stringify(vars)),
                seq: existing?.seq ?? seq,
                appVersion: existing?.appVersion ?? OUTBOX_VERSION,
                createdAt: existing?.createdAt ?? createdAt,
            };
            await wrap(store.put(entry));
        },
        "readwrite",
    );
}

/** Only if the stored vars are still these: a later call on the same client_id (a second edit) overwrote them. */
export function removeOutbox(mutationKey: QueryKey, vars: unknown, owner: Owner = null): void {
    const user = currentUserId.value;
    const clientId = clientIdOf(vars);
    if (user === null || clientId === null) return;
    const id = outboxId(user, mutationKey, clientId, owner);
    const stored = JSON.stringify(vars);
    void enqueue(
        undefined,
        async (store) => {
            const existing = (await wrap(store.get(id))) as OutboxEntry | undefined;
            if (existing && JSON.stringify(existing.vars) === stored) await wrap(store.delete(id));
        },
        "readwrite",
    );
}

/** The user's stored entries in tap order. Empty when IndexedDB is unavailable. */
export function listOutbox(user: number | null = currentUserId.value): Promise<OutboxEntry[]> {
    if (user === null) return Promise.resolve([]);
    return enqueue<OutboxEntry[]>(
        [],
        async (store) => {
            const rows = (await wrap(store.index("user").getAll(user))) as OutboxEntry[];
            return rows.sort((a, b) => a.seq - b.seq);
        },
        "readonly",
    );
}

export function clearOutbox(user: number | null = currentUserId.value): Promise<void> {
    if (user === null) return Promise.resolve();
    return enqueue<void>(
        undefined,
        async (store) => {
            const keys = (await wrap(store.index("user").getAllKeys(user))) as IDBValidKey[];
            for (const key of keys) store.delete(key);
        },
        "readwrite",
    );
}
