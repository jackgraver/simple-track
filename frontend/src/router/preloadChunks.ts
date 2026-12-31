import type { RouteRecordNormalized, Router } from "vue-router";
import { allClients } from "~/api/queryClient";

type Loader = () => Promise<unknown>;

/** Lazy route components are loader functions; an already-loaded one is the component object. */
function loaderOf(component: unknown): Loader | null {
    return typeof component === "function" && !("__vccOpts" in component) && !("setup" in component)
        ? (component as Loader)
        : null;
}

/** `requestIdleCallback` where available (not Safari), else a short timeout. */
function whenIdle(fn: () => void): void {
    if (typeof globalThis.requestIdleCallback === "function") globalThis.requestIdleCallback(fn, { timeout: 3000 });
    else globalThis.setTimeout(fn, 1500);
}

const DATA_POLL_MS = 200;
/** A slow or retrying request holds the preload back at most this long. */
const DATA_WAIT_MS = 10_000;

/**
 * Runs `fn` once the landing page has its code and its data, so background downloads never share
 * the connection with what the user is waiting for.
 */
async function whenPageLoaded(router: Router, fn: () => void): Promise<void> {
    await router.isReady().catch(() => undefined);
    const deadline = Date.now() + DATA_WAIT_MS;
    const check = () => {
        const loading = allClients().some((qc) => qc.isFetching() > 0);
        if (loading && Date.now() < deadline) globalThis.setTimeout(() => whenIdle(check), DATA_POLL_MS);
        else fn();
    };
    whenIdle(check);
}

type Matched = Pick<RouteRecordNormalized, "components">;

/**
 * Start loading every lazy component of a resolved route (parents included), e.g. on hover, so
 * the click doesn't wait on the chunk. A failed load is harmless: the navigation retries it.
 */
export function loadRouteComponents(route: { matched: Matched[] }): void {
    for (const record of route.matched) {
        for (const component of Object.values(record.components ?? {})) {
            loaderOf(component)?.().catch(() => undefined);
        }
    }
}

/**
 * Download the code of the named routes once the current page has loaded and the browser is idle, so
 * navigating there later doesn't wait on chunk requests. Only fetches JS (no data, no render), and skips Save-Data
 * connections. Loaders resolve to the same module later, so this never loads anything twice.
 */
export function preloadRouteChunks(router: Router, names: string[]): void {
    type WithConnection = Navigator & { connection?: { saveData?: boolean } };
    const conn = (globalThis.navigator as WithConnection | undefined)?.connection;
    if (conn?.saveData) return;
    void whenPageLoaded(router, () => {
        for (const name of names) {
            if (!router.hasRoute(name)) continue;
            try {
                loadRouteComponents(router.resolve({ name }));
            } catch {
                // a route that needs params can't be resolved by name alone
            }
        }
    });
}
