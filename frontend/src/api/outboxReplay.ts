import { createApp, getCurrentInstance, effectScope, watch, type App } from "vue";
import { hashKey, useQueryClient, VUE_QUERY_CLIENT, type QueryClient, type QueryKey } from "@tanstack/vue-query";

import { toast } from "~/composables/toast/useToast";
import { currentUserId } from "~/utils/userStorage";

import { listOutbox, OUTBOX_VERSION, removeOutbox } from "./outbox";
import type { Owner } from "./owner";
import { clientFor } from "./queryClient";

export type DurableHook = {
    mutate: (vars: never) => void;
    retry: (vars: never) => void;
};

const registry = new Map<string, () => DurableHook>();

/**
 * Register the hook that re-issues stored calls for `mutationKey`. Call at module level in the file
 * that defines the durable hook, and make sure that file is imported before the app mounts.
 * The factory runs inside the app context, so `useQueryClient()` works in it.
 */
export function registerDurable(mutationKey: QueryKey, factory: () => DurableHook): void {
    registry.set(hashKey(mutationKey), factory);
}

export const DISCARDED_MESSAGE = "Some unsaved changes from an older version were discarded";

function isLive(qc: QueryClient, mutationKey: QueryKey, clientId: string): boolean {
    return qc
        .getMutationCache()
        .findAll({ mutationKey, exact: true })
        .some((m) => {
            const status = m.state.status;
            return (
                (status === "pending" || status === "error") &&
                (m.state.variables as { client_id?: unknown } | null)?.client_id === clientId
            );
        });
}

/**
 * Re-issue the user's stored writes. An entry about someone else's data goes through their cache
 * (`clientOf`), so it is sent as them even if the module has since switched back.
 */
export async function replayOutbox(
    user: number,
    clientOf: (owner: Owner) => QueryClient,
    instantiate: (factory: () => DurableHook, qc: QueryClient) => DurableHook,
): Promise<void> {
    const entries = await listOutbox(user);
    const hooks = new Map<string, DurableHook>();
    let discarded = false;
    for (const entry of entries) {
        const owner = entry.owner ?? null;
        const hash = hashKey(entry.mutationKey);
        const factory = registry.get(hash);
        if (entry.appVersion !== OUTBOX_VERSION) {
            removeOutbox(entry.mutationKey, entry.vars, owner);
            discarded = true;
            continue;
        }
        // Kept, not dropped: a hook registered late (a lazy chunk) must not cost the user their sets.
        if (!factory) continue;
        const qc = clientOf(owner);
        if (isLive(qc, entry.mutationKey, entry.vars.client_id)) continue;
        const hookId = `${owner ?? ""}|${hash}`;
        let hook = hooks.get(hookId);
        if (!hook) hooks.set(hookId, (hook = instantiate(factory, qc)));
        hook.mutate(entry.vars as never);
    }
    if (discarded) toast.push(DISCARDED_MESSAGE, "info");
}

/** An app context that gives `useQueryClient()` `qc` and everything else from `app`. */
function contextWith(app: App, qc: QueryClient): App {
    const child = createApp({});
    Object.setPrototypeOf(child._context.provides, app._context.provides);
    child.provide(VUE_QUERY_CLIENT, qc);
    return child;
}

/** Mount once at the app root. Replays the signed-in user's stored writes, once per sign-in. */
export function useOutboxReplayer(): void {
    const qc = useQueryClient();
    const app = getCurrentInstance()?.appContext.app;
    const clientOf = (owner: Owner) => (owner === null ? qc : clientFor(owner));
    const scope = effectScope(true);
    let replayedFor: number | null = null;

    watch(
        currentUserId,
        (user) => {
            if (user === null) {
                replayedFor = null;
                return;
            }
            if (user === replayedFor) return;
            replayedFor = user;
            void replayOutbox(user, clientOf, (factory, client) => {
                const run = () => scope.run(factory)!;
                if (!app) return run();
                return (client === qc ? app : contextWith(app, client)).runWithContext(run);
            });
        },
        { immediate: true },
    );
}
