import {
    MutationCache,
    QueryCache,
    QueryClient,
    type MutationFunctionContext,
    type QueryClientConfig,
    type QueryFunctionContext,
} from "@tanstack/vue-query";
import { runAs, type Owner } from "~/api/owner";
import { resetOwners } from "~/composables/sharing/selection";
import { getApiErrorMessage, httpStatus } from "~/api/httpError";
import { toast } from "~/composables/toast/useToast";

/**
 * Mutation meta for a plain `useMutation` whose callers all catch `mutateAsync` (or pass `onError`) and
 * toast the error themselves: it keeps the global MutationCache toast quiet so the error shows once.
 * Only use it when every caller toasts; a plain `.mutate` caller with no `onError` relies on the global
 * toast. `useServerMutation` / `useOptimisticMutation` set this already (they toast via `errorMessage`).
 */
export const CALLER_TOASTS = { handled: true } as const;

/** staleTime tiers (DESIGN.md §3). Hooks pick one explicitly when the default is wrong. */
export const STALE = { hot: 30_000, default: 60_000, catalog: 10 * 60_000, static: Infinity } as const;

const GC_TIME = 24 * 60 * 60_000;
const MAX_QUERY_RETRIES = 2;

/** A 4xx response: the request itself is wrong, so repeating it cannot help. */
export function isClientError(err: unknown): boolean {
    const status = httpStatus(err);
    return status !== undefined && status >= 400 && status < 500;
}

/** Query retry policy: up to 2 retries, never for 4xx. */
export function shouldRetryQuery(failureCount: number, err: unknown): boolean {
    return failureCount < MAX_QUERY_RETRIES && !isClientError(err);
}

type Notify = (message: string) => void;

type QueryFn = (ctx: QueryFunctionContext) => unknown;
type MutationFn = (vars: unknown, ctx: MutationFunctionContext) => Promise<unknown>;
const wrapped = new WeakSet<object>();

function asOwner<F extends (...args: never[]) => unknown>(owner: Owner, fn: F): F {
    if (wrapped.has(fn)) return fn;
    const out = ((...args: Parameters<F>) => runAs(owner, () => fn(...args))) as F;
    wrapped.add(out);
    return out;
}

/**
 * A cache for one person's data: every query and mutation function it runs is about `owner`
 * (owner.ts). Keeping each person in their own client, rather than adding the owner to every key,
 * means a prefix invalidation or `setQueriesData` can never reach another person's entries.
 */
export class OwnerQueryClient extends QueryClient {
    constructor(
        readonly owner: Owner,
        config?: QueryClientConfig,
    ) {
        super(config);
        const queryOptions = this.defaultQueryOptions.bind(this);
        const mutationOptions = this.defaultMutationOptions.bind(this);
        this.defaultQueryOptions = ((options) => {
            const out = queryOptions(options);
            if (typeof out.queryFn === "function") out.queryFn = asOwner(owner, out.queryFn as QueryFn) as never;
            return out;
        }) as QueryClient["defaultQueryOptions"];
        this.defaultMutationOptions = ((options) => {
            const out = mutationOptions(options);
            if (out.mutationFn) out.mutationFn = asOwner(owner, out.mutationFn as MutationFn) as never;
            return out;
        }) as QueryClient["defaultMutationOptions"];
    }
}

/** Whose data `qc` holds. A plain QueryClient (tests) holds the signed-in user's. */
export function ownerOf(qc: QueryClient): Owner {
    return qc instanceof OwnerQueryClient ? qc.owner : null;
}

/** Factory so tests can inject a notifier. The app uses the `queryClient` singleton below. */
export function createQueryClient(notifyError: Notify = (m) => toast.push(m, "error"), owner: Owner = null): OwnerQueryClient {
    return new OwnerQueryClient(owner, {
        queryCache: new QueryCache({
            onError: (err, query) => {
                // A failed background refetch with cached data on screen gets a quiet toast. A cold-load
                // error is rendered by the page's own error state. 401 redirects to sign-in instead.
                if (httpStatus(err) === 401) return;
                if (query.state.data !== undefined && !query.meta?.silent) notifyError("Couldn’t refresh");
            },
        }),
        mutationCache: new MutationCache({
            onError: (err, _vars, _ctx, mutation) => {
                if (httpStatus(err) === 401 || mutation.meta?.handled) return;
                notifyError(getApiErrorMessage(err, "Couldn’t save"));
            },
        }),
        defaultOptions: {
            queries: {
                staleTime: STALE.default,
                gcTime: GC_TIME,
                retry: shouldRetryQuery,
                refetchOnWindowFocus: true,
                refetchOnReconnect: true,
            },
            // Idempotent hooks opt in to retries explicitly. 'always': a wait-for-server write (a form)
            // fails at once offline with "You're offline" and keeps its inputs, instead of pausing
            // with a spinner until reconnect. Optimistic writes opt back into 'online' (queued).
            mutations: { retry: 0, networkMode: "always" },
        },
    });
}

/** The signed-in user's own data, and everything that isn't anyone's (auth, settings, sharing). */
export const queryClient = createQueryClient();

const owners = new Map<number, OwnerQueryClient>();

/**
 * The cache for `owner`'s data, made on first use and kept while signed in so switching back to
 * someone shows their data at once.
 */
export function clientFor(owner: Owner): OwnerQueryClient {
    if (owner === null) return queryClient;
    let qc = owners.get(owner);
    if (!qc) {
        qc = createQueryClient(undefined, owner);
        qc.mount();
        owners.set(owner, qc);
    }
    return qc;
}

/** Drop other people's caches: on sign-out, or for one person once they stop sharing. */
export function dropOwnerClients(owner?: number): void {
    for (const [id, qc] of owners) {
        if (owner !== undefined && id !== owner) continue;
        qc.clear();
        qc.unmount();
        owners.delete(id);
    }
}

/** Every cache, own first. */
export function allClients(): OwnerQueryClient[] {
    return [queryClient, ...owners.values()];
}

/** Sign-out: forget everyone's cached data and go back to your own in every module. */
export function clearAllCaches(): void {
    resetOwners();
    dropOwnerClients();
    queryClient.clear();
}
