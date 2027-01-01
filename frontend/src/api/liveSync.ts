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
/** How long a hidden tab stays connected, so a quick switch away and back costs nothing. */
const HIDDEN_GRACE_MS = 30_000;

function refetchTopic(topic: string) {
    for (const key of TOPIC_KEYS[topic] ?? []) refetchWhenSettled(queryClient, key);
}

function refetchAll() {
    Object.keys(TOPIC_KEYS).forEach(refetchTopic);
}

type Connection = { isOpen: () => boolean; close: () => void };

/** Opens the event stream and keeps it open until closed. */
function connect(): Connection {
    let source: EventSource;
    let timer: ReturnType<typeof setTimeout> | undefined;
    let retryMs = FIRST_RETRY_MS;
    let attempted = false;

    function open() {
        source = new EventSource(`${config.apiBase}/events`);
        source.onopen = () => {
            attempted = true;
            retryMs = FIRST_RETRY_MS;
            refetchAll(); // changes made while disconnected were never signalled
        };
        source.addEventListener("changed", (e: MessageEvent<string>) => refetchTopic(e.data));
        source.onerror = () => {
            // The browser retries a dropped stream itself, but gives up on an error response (a 502
            // during a deploy).
            if (source.readyState !== EventSource.CLOSED) return;
            // Without a stream, coming back to the app still shows the latest.
            if (!attempted) refetchAll();
            attempted = true;
            timer = setTimeout(open, retryMs);
            retryMs = Math.min(retryMs * 2, MAX_RETRY_MS);
        };
    }

    open();
    return {
        isOpen: () => source.readyState === EventSource.OPEN,
        close: () => {
            clearTimeout(timer);
            source.close();
        },
    };
}

/**
 * Mount once at the app root. Refetches what other people and devices change, while signed in and
 * visible: phones drop a hidden app's connection anyway, and coming back reconnects.
 */
export function useLiveSync(): void {
    let connection: Connection | undefined;
    let hiddenAt: number | undefined;
    let graceTimer: ReturnType<typeof setTimeout> | undefined;

    function disconnect() {
        clearTimeout(graceTimer);
        connection?.close();
        connection = undefined;
    }

    function update() {
        clearTimeout(graceTimer);
        if (!isAuthenticated.value) {
            disconnect();
            return;
        }
        if (document.visibilityState !== "visible") {
            hiddenAt ??= Date.now();
            graceTimer = setTimeout(disconnect, HIDDEN_GRACE_MS);
            return;
        }
        // Timers stop while a device sleeps, so the stream can look open long after it died.
        const expired = hiddenAt !== undefined && Date.now() - hiddenAt >= HIDDEN_GRACE_MS;
        const returnedWithoutStream = hiddenAt !== undefined && !connection?.isOpen();
        hiddenAt = undefined;
        if (expired || returnedWithoutStream) disconnect();
        connection ??= connect();
    }

    watch(isAuthenticated, update, { immediate: true });
    document.addEventListener("visibilitychange", update);
    onScopeDispose(() => {
        document.removeEventListener("visibilitychange", update);
        disconnect();
    });
}
