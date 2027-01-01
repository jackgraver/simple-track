import type { QueryKey } from "@tanstack/vue-query";
import { onScopeDispose, watch } from "vue";

import { isAuthenticated } from "~/composables/auth/session";
import { config } from "~/config/env";
import { refetchWhenSettled } from "./optimistic";
import { queryClient } from "./queryClient";
import { sharingKeys } from "./sharing/keys";
import { trackingKeys } from "./tracking/keys";

/** What to refetch per topic (backend/internal/events). All in the signed-in user's own cache. */
const TOPIC_KEYS: Record<string, readonly QueryKey[]> = {
    grocery: [trackingKeys.groceryItems, sharingKeys.grocery],
};

const FIRST_RETRY_MS = 5_000;
const MAX_RETRY_MS = 60_000;

function refetchTopic(topic: string) {
    for (const key of TOPIC_KEYS[topic] ?? []) refetchWhenSettled(queryClient, key);
}

/** Opens the event stream and keeps it open until the returned function is called. */
function connect(): () => void {
    let source: EventSource;
    let timer: ReturnType<typeof setTimeout> | undefined;
    let retryMs = FIRST_RETRY_MS;

    function open() {
        source = new EventSource(`${config.apiBase}/events`);
        source.onopen = () => {
            retryMs = FIRST_RETRY_MS;
            // Changes made while disconnected were never signalled.
            Object.keys(TOPIC_KEYS).forEach(refetchTopic);
        };
        source.addEventListener("changed", (e: MessageEvent<string>) => refetchTopic(e.data));
        source.onerror = () => {
            // The browser retries a dropped stream itself, but gives up on an error response (a 502
            // during a deploy).
            if (source.readyState !== EventSource.CLOSED) return;
            timer = setTimeout(open, retryMs);
            retryMs = Math.min(retryMs * 2, MAX_RETRY_MS);
        };
    }

    open();
    return () => {
        clearTimeout(timer);
        source.close();
    };
}

/**
 * Mount once at the app root. Refetches what other people and devices change, while signed in and
 * visible: phones drop a hidden app's connection anyway, and coming back reconnects.
 */
export function useLiveSync(): void {
    let disconnect: (() => void) | undefined;

    function update() {
        const wanted = isAuthenticated.value && document.visibilityState === "visible";
        if (wanted) disconnect ??= connect();
        else {
            disconnect?.();
            disconnect = undefined;
        }
    }

    watch(isAuthenticated, update, { immediate: true });
    document.addEventListener("visibilitychange", update);
    onScopeDispose(() => {
        document.removeEventListener("visibilitychange", update);
        disconnect?.();
    });
}
