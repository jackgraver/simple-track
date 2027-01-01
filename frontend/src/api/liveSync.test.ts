import { afterEach, beforeEach, expect, it, vi } from "vitest";
import { effectScope, type EffectScope, nextTick } from "vue";

import { authStatus } from "~/composables/auth/session";
import { useLiveSync } from "./liveSync";
import { useOptimisticMutation } from "./optimistic";
import { queryClient } from "./queryClient";
import { trackingKeys } from "./tracking/keys";

vi.mock("~/composables/toast/useToast", () => ({ toast: { push: vi.fn() } }));

class FakeEventSource extends EventTarget {
    static readonly OPEN = 1;
    static readonly CLOSED = 2;
    static all: FakeEventSource[] = [];
    readyState = 1;
    onopen?: () => void;
    onerror?: () => void;
    constructor(readonly url: string) {
        super();
        FakeEventSource.all.push(this);
    }
    close() {
        this.readyState = FakeEventSource.CLOSED;
    }
    changed(data: string) {
        this.dispatchEvent(new MessageEvent("changed", { data }));
    }
}

const sources = FakeEventSource.all;
const page = Object.assign(new EventTarget(), { visibilityState: "visible" });
let scope: EffectScope;

function setVisibility(state: string) {
    page.visibilityState = state;
    page.dispatchEvent(new Event("visibilitychange"));
}

const isStale = () => queryClient.getQueryState(trackingKeys.groceryItems)?.isInvalidated;

beforeEach(() => {
    sources.length = 0;
    page.visibilityState = "visible";
    vi.stubGlobal("EventSource", FakeEventSource);
    vi.stubGlobal("document", page);
    authStatus.value = "authenticated";
    queryClient.setQueryData(trackingKeys.groceryItems, []);
    scope = effectScope();
});
afterEach(() => {
    scope.stop();
    queryClient.clear();
    vi.useRealTimers();
    vi.unstubAllGlobals();
});

it("marks the topic's queries stale when signalled, and ignores topics it doesn't know", () => {
    scope.run(useLiveSync);
    sources[0].changed("from-a-newer-server");
    expect(isStale()).toBe(false);
    sources[0].changed("grocery");
    expect(isStale()).toBe(true);
});

it("catches up when the stream opens", () => {
    scope.run(useLiveSync);
    sources[0].onopen?.();
    expect(isStale()).toBe(true);
});

it("waits for own pending writes before refetching", async () => {
    let finish!: () => void;
    scope.run(() => {
        useLiveSync();
        useOptimisticMutation<{ id: number }, void>({
            queryClient,
            mutationKey: ["test", "tick"],
            mutationFn: () => new Promise<void>((resolve) => (finish = resolve)),
            optimistic: () => [{ queryKey: trackingKeys.groceryItems, apply: (old: unknown[]) => old, revert: (cur: unknown[]) => cur }],
        }).mutate({ id: 1 });
    });
    await vi.waitFor(() => expect(finish).toBeDefined());
    sources[0].changed("grocery");
    expect(isStale()).toBe(false);
    finish();
    await vi.waitFor(() => expect(isStale()).toBe(true));
});

it("keeps the stream through a quick switch away, without refetching", () => {
    vi.useFakeTimers();
    scope.run(useLiveSync);
    setVisibility("hidden");
    vi.advanceTimersByTime(29_000);
    setVisibility("visible");
    vi.advanceTimersByTime(60_000);
    expect(sources).toHaveLength(1);
    expect(sources[0].readyState).toBe(FakeEventSource.OPEN);
    expect(isStale()).toBe(false);
});

it("disconnects when hidden for longer, and reconnects on return", () => {
    vi.useFakeTimers();
    scope.run(useLiveSync);
    setVisibility("hidden");
    vi.advanceTimersByTime(30_000);
    expect(sources[0].readyState).toBe(FakeEventSource.CLOSED);
    setVisibility("visible");
    expect(sources).toHaveLength(2);
});

it("reconnects after the device slept, when the timer never ran", () => {
    vi.useFakeTimers();
    scope.run(useLiveSync);
    setVisibility("hidden");
    vi.setSystemTime(Date.now() + 60 * 60_000);
    setVisibility("visible");
    expect(sources[0].readyState).toBe(FakeEventSource.CLOSED);
    expect(sources).toHaveLength(2);
});

it("disconnects on sign-out and stays disconnected", async () => {
    scope.run(useLiveSync);
    authStatus.value = "unauthenticated";
    await nextTick();
    expect(sources[0].readyState).toBe(FakeEventSource.CLOSED);
    setVisibility("visible");
    expect(sources).toHaveLength(1);
});

it("refetches once when no stream can be opened", () => {
    scope.run(useLiveSync);
    sources[0].close();
    sources[0].onerror?.();
    expect(isStale()).toBe(true);
});

it("reopens with a growing delay after an error response, which the browser doesn't retry", () => {
    vi.useFakeTimers();
    scope.run(useLiveSync);
    const fail = () => {
        sources[sources.length - 1].close();
        sources[sources.length - 1].onerror?.();
    };
    sources[0].onerror?.(); // a dropped stream: the browser is already reconnecting
    vi.advanceTimersByTime(60_000);
    expect(sources).toHaveLength(1);

    fail();
    vi.advanceTimersByTime(5_000);
    expect(sources).toHaveLength(2);
    fail();
    vi.advanceTimersByTime(5_000);
    expect(sources).toHaveLength(2);
    vi.advanceTimersByTime(5_000);
    expect(sources).toHaveLength(3);

    fail();
    scope.stop();
    vi.advanceTimersByTime(60_000);
    expect(sources).toHaveLength(3);
});
