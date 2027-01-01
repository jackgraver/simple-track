/**
 * Optimistic and wait-for-server mutations with shared conventions (DESIGN.md §2).
 *
 * Concurrency model, across hooks:
 * - Each mutation's `meta` lists the keys it patches, so `siblingCount` can ask who else is writing a key.
 * - Rollback restores the snapshot only if nobody else writes the key and the cache still holds what
 *   this mutation wrote; otherwise it runs `revert`, or invalidates.
 * - Settle-time invalidation waits while siblings are pending; the last to settle flushes it.
 * - A success that settled with siblings pending is remembered; if the last writer then fails, its
 *   rollback refetches that key.
 * - `scope` is a promise chain per id, not TanStack's `scope` (fixed per `useMutation` instance).
 *   Patches apply at once; only the request waits for the previous same-scope one.
 */
import {
    hashKey,
    onlineManager,
    partialMatchKey,
    useMutation,
    useMutationState,
    useQueryClient,
    type Mutation,
    type MutationFunctionContext,
    type MutationScope,
    type MutationStatus,
    type QueryClient,
    type QueryKey,
    type UseMutationReturnType,
} from "@tanstack/vue-query";
import { computed, type Ref } from "vue";

import { getApiErrorMessage, httpStatus, isUnauthorizedError, OFFLINE_MESSAGE } from "~/api/httpError";
import { putOutbox, removeOutbox } from "~/api/outbox";
import { keepOwner } from "~/api/owner";
import { ownerOf } from "~/api/queryClient";
import { toast } from "~/composables/toast/useToast";

export type CachePatch<TVars, TCache = any> = {
    /** Exact key, not a prefix: cancel, snapshot and restore are per entry. */
    queryKey: QueryKey;
    /** Pure. Not called when the entry isn't cached. */
    apply: (old: TCache, vars: TVars) => TCache;
    /**
     * Pure inverse for rollback when another mutation patched the key since our snapshot (restoring
     * it would wipe their change). Without it the key is invalidated instead.
     */
    revert?: (current: TCache, vars: TVars, snapshot: TCache) => TCache;
    /**
     * Always roll back through `revert`. For whole-value upserts: a stacked call's snapshot holds the
     * earlier call's optimistic value, which the server may never have saved.
     */
    alwaysRevert?: boolean;
};

export type FailureMode = "rollback" | "mark";

export type ReconcileHelpers = {
    /** Other in-flight mutations patching a key overlapping `queryKey` by prefix. */
    siblingsPending: (queryKey: QueryKey) => number;
    /**
     * Invalidate once no sibling writes `queryKey`. For a reconcile that skipped writing: the siblings'
     * reconcile would otherwise clear the stale flag and nothing would refetch.
     */
    deferInvalidate: (queryKey: QueryKey) => void;
};

type BaseOptions<TVars, TData> = {
    mutationKey: QueryKey;
    mutationFn: (vars: TVars) => Promise<TData>;
    /**
     * Preferred over invalidation. While siblings are pending, merge only this entity (by `client_id`);
     * replace aggregates only when `siblingsPending(key) === 0`.
     */
    reconcile?: (data: TData, vars: TVars, qc: QueryClient, helpers: ReconcileHelpers) => void;
    /** Deferred per key while a sibling on it is pending. */
    invalidate?: (vars: TVars, data: TData | undefined) => QueryKey[];
    /** Requests with the same scope id run one after another, across hooks (create, then edit). */
    scope?: (vars: TVars) => MutationScope;
    /**
     * Only for idempotent writes. Default 0. A function can skip errors a retry won't fix (4xx), so a
     * scope isn't held up by backoff.
     */
    retry?: number | ((failureCount: number, error: unknown) => boolean);
    retryDelay?: number;
    /**
     * Persist the vars to the IndexedDB outbox until the write succeeds or is dismissed, so a replayer
     * can re-issue them after the app was killed. Only for idempotent writes whose vars carry a `client_id`.
     * A 401 keeps the entry for the replayer to re-issue after sign-in; it is never retried, toasted or marked failed.
     */
    durable?: boolean;
    queryClient?: QueryClient;
};

export type OptimisticMutationOptions<TVars, TData> = BaseOptions<TVars, TData> & {
    optimistic: (vars: TVars) => CachePatch<TVars>[];
    /**
     * 'rollback' (default): undo the patch and toast with Retry.
     * 'mark': keep the row; the mutation stays in the cache as 'error' (`usePendingIds(key, 'error')`)
     * until `retry` or `dismiss`. `apply` must then be idempotent: `retry` re-runs it on the existing row.
     */
    onFailure?: FailureMode;
    errorMessage?: (err: unknown, vars: TVars) => string;
    /**
     * Message for a 404: the write's target is gone (deleted on another device), so no retry can
     * succeed. The patched queries are refetched, the call is forgotten (outbox included, so it is
     * not replayed on every start) and this is shown instead of a failed row or a Retry toast.
     */
    goneMessage?: (vars: TVars) => string;
};

export type ServerMutationOptions<TVars, TData> = BaseOptions<TVars, TData> & {
    /** `false` when the caller renders the error itself. */
    errorMessage?: ((err: unknown, vars: TVars) => string) | false;
};

/** `next` lets rollback tell whether anyone changed the entry since. */
type Snapshot = { patch: CachePatch<unknown>; prev: unknown; next?: unknown; applied: boolean };

/** onMutate result. Its identity marks "self" when counting siblings. */
export type OptimisticContext = {
    snapshots: Snapshot[];
    /** Siblings stop counting it as pending once set. */
    settled: boolean;
    release?: () => void;
};

export type OptimisticMutationReturn<TVars, TData> = UseMutationReturnType<TData, unknown, TVars, OptimisticContext> & {
    /** Drop the failed mutation for `vars` (same client_id) and run it again. */
    retry: (vars: TVars) => void;
    /** Forget the failed 'mark' mutation for `vars`; the caller removes the row. */
    dismiss: (vars: TVars) => void;
};

const KEYS_META = "optimisticKeys";
const FAILURE_META = "onFailure";
const ERROR_TOAST_MS = 6000;

type Meta = { handled: true; [KEYS_META]?: (vars: unknown) => QueryKey[]; [FAILURE_META]?: FailureMode };
type AnyMutation = Mutation<any, any, any, any>;

function keysOverlap(a: QueryKey, b: QueryKey): boolean {
    return partialMatchKey(a, b) || partialMatchKey(b, a);
}

function touchedKeys(m: AnyMutation): QueryKey[] {
    const fn = (m.options.meta as Meta | undefined)?.[KEYS_META];
    if (!fn || m.state.variables === undefined) return [];
    try {
        return fn(m.state.variables);
    } catch {
        return [];
    }
}

/**
 * Pending mutations (any hook) patching `key`, excluding `self`. `includeMarked` adds failed 'mark'
 * ones: their rows are still in the cache, so a snapshot restore would wipe them.
 */
export function siblingCount(
    qc: QueryClient,
    key: QueryKey,
    self?: OptimisticContext,
    { includeMarked = false } = {},
): number {
    return qc.getMutationCache().getAll().filter((m) => {
        const ctx = m.state.context as OptimisticContext | undefined;
        if (self && ctx === self) return false;
        const pending = m.state.status === "pending" && !ctx?.settled;
        const marked =
            includeMarked && m.state.status === "error" && (m.options.meta as Meta | undefined)?.[FAILURE_META] === "mark";
        if (!pending && !marked) return false;
        return touchedKeys(m).some((k) => keysOverlap(k, key));
    }).length;
}

const scopeTails = new Map<string, Promise<void>>();
/** Keyed by the MutationFunctionContext, which TanStack passes to both onMutate and mutationFn (tested). */
const gates = new WeakMap<object, Promise<void>>();

function enterScope(id: string, fnCtx: object): () => void {
    const prev = scopeTails.get(id) ?? Promise.resolve();
    let done!: () => void;
    const tail = new Promise<void>((r) => (done = r));
    scopeTails.set(id, tail);
    gates.set(fnCtx, prev);
    return () => {
        done();
        if (scopeTails.get(id) === tail) scopeTails.delete(id);
    };
}

type CoreOptions<TVars, TData> = BaseOptions<TVars, TData> & {
    optimistic?: (vars: TVars) => CachePatch<TVars>[];
    onFailure?: FailureMode;
    errorMessage?: ((err: unknown, vars: TVars) => string) | false;
    goneMessage?: (vars: TVars) => string;
    retryAction: boolean;
};

function sameCall<TVars>(a: unknown, b: TVars): boolean {
    if (a === b) return true;
    const ida = (a as { client_id?: unknown } | null)?.client_id;
    const idb = (b as { client_id?: unknown } | null)?.client_id;
    return ida !== undefined && ida === idb;
}

function durableRetry<TVars, TData>(opts: BaseOptions<TVars, TData>): BaseOptions<TVars, TData>["retry"] {
    const retry = opts.retry ?? 0;
    if (!opts.durable) return retry;
    return (count, err) =>
        !isUnauthorizedError(err) && (typeof retry === "function" ? retry(count, err) : count < retry);
}

/** The mutation that produced `ctx`: its failed row would duplicate the one the replayer re-issues. */
function dropMutation(qc: QueryClient, ctx: OptimisticContext | undefined) {
    const cache = qc.getMutationCache();
    const m = cache.getAll().find((x) => x.state.context === ctx);
    if (m) cache.remove(m);
}

function useCoreMutation<TVars, TData>(opts: CoreOptions<TVars, TData>): OptimisticMutationReturn<TVars, TData> {
    const qc = opts.queryClient ?? useQueryClient();
    const owner = ownerOf(qc);
    const mark = opts.onFailure === "mark";

    const meta: Meta = { handled: true, [FAILURE_META]: opts.onFailure ?? "rollback" };
    if (opts.optimistic) {
        const optimistic = opts.optimistic;
        meta[KEYS_META] = (vars) => optimistic(vars as TVars).map((p) => p.queryKey);
    }

    const mutation = useMutation<TData, unknown, TVars, OptimisticContext>(
        {
            mutationKey: opts.mutationKey,
            meta,
            retry: durableRetry(opts),
            // Optimistic writes pause offline and go out on reconnect; wait-for-server writes fail at once.
            networkMode: opts.optimistic ? "online" : "always",
            ...(opts.retryDelay !== undefined && { retryDelay: opts.retryDelay }),
            // Failed 'mark' mutations are the failed rows: they must outlive the default 5 min.
            ...(mark && { gcTime: Infinity }),
            mutationFn: async (vars, fnCtx: MutationFunctionContext) => {
                // Don't queue a wait-for-server write behind paused optimistic ones in its scope.
                if (!opts.optimistic && !onlineManager.isOnline()) throw new Error(OFFLINE_MESSAGE);
                const asOwner = keepOwner();
                const gate = gates.get(fnCtx);
                if (gate) await gate;
                return asOwner(() => opts.mutationFn(vars));
            },
            onMutate: async (vars, fnCtx) => {
                if (opts.durable) putOutbox(opts.mutationKey, vars, owner);
                const ctx: OptimisticContext = { snapshots: [], settled: false };
                // Synchronous, before any await, so scope order = call order.
                if (opts.scope) ctx.release = enterScope(String(opts.scope(vars).id), fnCtx);
                try {
                    const patches = (opts.optimistic?.(vars) ?? []) as CachePatch<unknown>[];
                    // An in-flight refetch would overwrite the optimistic value when it lands.
                    await Promise.all(patches.map((p) => qc.cancelQueries({ queryKey: p.queryKey, exact: true })));
                    for (const patch of patches) {
                        const prev = qc.getQueryData(patch.queryKey);
                        const applied = prev !== undefined;
                        // Structural sharing may store a different object than `apply` returned.
                        const next = applied ? qc.setQueryData(patch.queryKey, patch.apply(prev, vars)) : undefined;
                        ctx.snapshots.push({ patch, prev, next, applied });
                    }
                } catch (err) {
                    ctx.release?.();
                    throw err;
                }
                return ctx;
            },
            onError: (err, vars, ctx) => {
                if (opts.durable && isUnauthorizedError(err)) {
                    if (ctx) rollback(qc, ctx, vars);
                    if (mark) dropMutation(qc, ctx);
                    return;
                }
                if (opts.goneMessage && httpStatus(err) === 404) {
                    if (ctx) rollback(qc, ctx, vars);
                    if (mark) dropMutation(qc, ctx);
                    // The rollback restored the row the server no longer has.
                    for (const { patch } of ctx?.snapshots ?? []) void qc.invalidateQueries({ queryKey: patch.queryKey, exact: true });
                    if (opts.durable) removeOutbox(opts.mutationKey, vars, owner);
                    toast.push(opts.goneMessage(vars), "info");
                    return;
                }
                if (!mark && ctx) rollback(qc, ctx, vars);
                if (opts.durable && !mark) removeOutbox(opts.mutationKey, vars, owner);
                if (mark || opts.errorMessage === false) return;
                const message = opts.errorMessage?.(err, vars) ?? getApiErrorMessage(err, "Couldn’t save");
                if (opts.retryAction) {
                    toast.push(message, "error", {
                        action: { label: "Retry", onClick: () => retry(vars) },
                        duration: ERROR_TOAST_MS,
                    });
                } else {
                    toast.push(message, "error");
                }
            },
            onSuccess: (data, vars, ctx) => {
                if (opts.durable) removeOutbox(opts.mutationKey, vars, owner);
                // With siblings pending, reconcile may only merge or skip; if the last writer then fails,
                // its rollback must refetch.
                for (const { patch } of ctx?.snapshots ?? []) {
                    if (siblingCount(qc, patch.queryKey, ctx) > 0) remember(unreconciled, qc, patch.queryKey);
                }
                opts.reconcile?.(data, vars, qc, {
                    siblingsPending: (key) => siblingCount(qc, key, ctx),
                    deferInvalidate: (key) => {
                        if (siblingCount(qc, key, ctx) === 0) refetchAfterWrite(qc, key);
                        else remember(deferredInvalidations, qc, key);
                    },
                });
                for (const { patch } of ctx?.snapshots ?? []) restartFirstLoads(qc, { queryKey: patch.queryKey, exact: true });
            },
            onSettled: (data, err, vars, ctx) => {
                if (ctx) ctx.settled = true;
                ctx?.release?.();
                if (!err) {
                    // Last writer succeeded, so its reconcile wrote the server's answer.
                    for (const { patch } of ctx?.snapshots ?? []) {
                        if (siblingCount(qc, patch.queryKey, ctx) === 0) forget(unreconciled, qc, patch.queryKey);
                    }
                }
                for (const key of opts.invalidate?.(vars, data) ?? []) {
                    // Refetching while siblings are pending would briefly drop their optimistic rows.
                    if (siblingCount(qc, key, ctx) === 0) {
                        forget(deferredInvalidations, qc, key);
                        refetchAfterWrite(qc, key);
                    } else {
                        remember(deferredInvalidations, qc, key);
                    }
                }
                // Keys other hooks deferred: they may never invalidate them themselves.
                for (const key of drain(deferredInvalidations, qc, ctx)) refetchAfterWrite(qc, key);
            },
        },
        qc,
    );

    function failedFor(vars: TVars): AnyMutation[] {
        return qc
            .getMutationCache()
            .findAll({ mutationKey: opts.mutationKey, exact: true, status: "error" })
            .filter((m) => sameCall(m.state.variables, vars)) as AnyMutation[];
    }

    function dropFailed(vars: TVars) {
        for (const m of failedFor(vars)) qc.getMutationCache().remove(m);
    }

    function dismiss(vars: TVars) {
        dropFailed(vars);
        if (opts.durable) removeOutbox(opts.mutationKey, vars, owner);
    }

    // The entry stays, so the retried call keeps its place in the outbox order.
    function retry(vars: TVars) {
        dropFailed(vars);
        mutation.mutate(vars);
    }

    return Object.assign(mutation, { retry, dismiss });
}

/**
 * Restart first loads that began before a write was saved: they may have been answered without it, and
 * there is no cached entry yet to patch. TanStack restarts a refetch itself but joins a first load.
 * A silent cancel hands whoever awaits the old request the new one.
 */
function restartFirstLoads(qc: QueryClient, filters: { queryKey: QueryKey; exact?: boolean }) {
    for (const query of qc.getQueryCache().findAll({ ...filters, fetchStatus: "fetching" })) {
        if (query.state.data !== undefined) continue;
        void query.cancel({ silent: true });
        query.fetch().catch(() => undefined); // the query's own error state reports it
    }
}

function refetchAfterWrite(qc: QueryClient, queryKey: QueryKey) {
    restartFirstLoads(qc, { queryKey });
    void qc.invalidateQueries({ queryKey });
}

/**
 * Refetch `key` for a change made elsewhere. While own writes to it are pending it waits for the last
 * of them, since the refetch would briefly drop their optimistic rows.
 */
export function refetchWhenSettled(qc: QueryClient, key: QueryKey) {
    if (siblingCount(qc, key) === 0) refetchAfterWrite(qc, key);
    else remember(deferredInvalidations, qc, key);
}

type KeySet = WeakMap<QueryClient, Map<string, QueryKey>>;
/** Keys where a success settled with siblings pending (its reconcile may have been skipped). */
const unreconciled: KeySet = new WeakMap();
const deferredInvalidations: KeySet = new WeakMap();

function remember(set: KeySet, qc: QueryClient, key: QueryKey) {
    let m = set.get(qc);
    if (!m) set.set(qc, (m = new Map()));
    m.set(hashKey(key), key);
}

function forget(set: KeySet, qc: QueryClient, key: QueryKey): boolean {
    return set.get(qc)?.delete(hashKey(key)) ?? false;
}

/** Removes and returns the keys nobody but `self` is still writing. */
function drain(set: KeySet, qc: QueryClient, self?: OptimisticContext): QueryKey[] {
    const m = set.get(qc);
    if (!m) return [];
    const out: QueryKey[] = [];
    for (const [h, key] of m) {
        if (siblingCount(qc, key, self) > 0) continue;
        m.delete(h);
        out.push(key);
    }
    return out;
}

function rollback<TVars>(qc: QueryClient, ctx: OptimisticContext, vars: TVars) {
    for (const { patch, prev, next, applied } of [...ctx.snapshots].reverse()) {
        if (!applied) continue;
        const others = siblingCount(qc, patch.queryKey, ctx, { includeMarked: true });
        // A sibling that settled after our patch may have changed the entry, making the snapshot stale.
        const untouched = qc.getQueryData(patch.queryKey) === next;
        // Last writer, and a sibling's success may never have reached the cache.
        const refetch = others === 0 && forget(unreconciled, qc, patch.queryKey);
        if (others === 0 && untouched && !patch.alwaysRevert) {
            qc.setQueryData(patch.queryKey, prev);
        } else if (patch.revert) {
            const revert = patch.revert;
            qc.setQueryData(patch.queryKey, (cur: unknown) => (cur === undefined ? cur : revert(cur, vars, prev)));
        } else {
            void qc.invalidateQueries({ queryKey: patch.queryKey, exact: true });
            continue;
        }
        if (refetch) void qc.invalidateQueries({ queryKey: patch.queryKey, exact: true });
    }
}

/** Patch the cache now, reconcile with the server's answer, roll back or mark on failure. */
export function useOptimisticMutation<TVars, TData>(
    opts: OptimisticMutationOptions<TVars, TData>,
): OptimisticMutationReturn<TVars, TData> {
    return useCoreMutation({ ...opts, retryAction: true });
}

/** Wait-for-server write with the same conventions. Its error toast has no Retry: forms keep their inputs. */
export function useServerMutation<TVars, TData>(
    opts: ServerMutationOptions<TVars, TData>,
): OptimisticMutationReturn<TVars, TData> {
    return useCoreMutation({ ...opts, retryAction: false });
}

/** `client_id`s of this key's calls in `status`. Use `'error'` for failed 'mark' rows. */
export function usePendingIds(
    mutationKey: QueryKey,
    status: MutationStatus = "pending",
    queryClient?: QueryClient,
): Readonly<Ref<Set<string>>> {
    const ids = useMutationState(
        {
            filters: { mutationKey, exact: true, status },
            select: (m) => (m.state.variables as { client_id?: string } | undefined)?.client_id,
        },
        queryClient,
    );
    return computed(() => new Set(ids.value.filter((id): id is string => typeof id === "string")));
}
