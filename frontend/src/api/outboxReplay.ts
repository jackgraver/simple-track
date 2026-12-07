import { getCurrentInstance, effectScope, watch } from "vue";
import { hashKey, useQueryClient, type QueryClient, type QueryKey } from "@tanstack/vue-query";

import { toast } from "~/composables/toast/useToast";
import { currentUserId } from "~/utils/userStorage";

import { listOutbox, OUTBOX_VERSION, removeOutbox } from "./outbox";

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

export async function replayOutbox(
    user: number,
    qc: QueryClient,
    instantiate: (factory: () => DurableHook) => DurableHook,
): Promise<void> {
    const entries = await listOutbox(user);
    const hooks = new Map<string, DurableHook>();
    let discarded = false;
    for (const entry of entries) {
        const hash = hashKey(entry.mutationKey);
        const factory = registry.get(hash);
        if (entry.appVersion !== OUTBOX_VERSION) {
            removeOutbox(entry.mutationKey, entry.vars);
            discarded = true;
            continue;
        }
        // Kept, not dropped: a hook registered late (a lazy chunk) must not cost the user their sets.
        if (!factory) continue;
        if (isLive(qc, entry.mutationKey, entry.vars.client_id)) continue;
        let hook = hooks.get(hash);
        if (!hook) hooks.set(hash, (hook = instantiate(factory)));
        hook.mutate(entry.vars as never);
    }
    if (discarded) toast.push(DISCARDED_MESSAGE, "info");
}

/** Mount once at the app root. Replays the signed-in user's stored writes, once per sign-in. */
export function useOutboxReplayer(): void {
    const qc = useQueryClient();
    const app = getCurrentInstance()?.appContext.app;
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
            void replayOutbox(user, qc, (factory) => {
                const run = () => scope.run(factory)!;
                return app ? app.runWithContext(run) : run();
            });
        },
        { immediate: true },
    );
}
