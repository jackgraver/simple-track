import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { effectScope, nextTick, ref } from "vue";
import { confirmationDelay, SPINNER_DELAY_MS, SPINNER_MIN_MS, useButtonPhase } from "./useButtonPhase";

beforeEach(() => vi.useFakeTimers());
afterEach(() => vi.useRealTimers());

function setup(initial = { loading: false, done: false }) {
    const loading = ref(initial.loading);
    const done = ref(initial.done);
    const phase = effectScope().run(() => useButtonPhase(loading, done))!;
    const set = async (next: { loading?: boolean; done?: boolean }) => {
        if (next.loading !== undefined) loading.value = next.loading;
        if (next.done !== undefined) done.value = next.done;
        await nextTick();
    };
    return { phase, set };
}

describe("useButtonPhase", () => {
    it("a fast save goes straight from idle to done, and back when done clears", async () => {
        const { phase, set } = setup();
        await set({ loading: true });
        vi.advanceTimersByTime(SPINNER_DELAY_MS - 1);
        expect(phase.value).toBe("idle");
        await set({ loading: false, done: true });
        expect(phase.value).toBe("done");
        vi.advanceTimersByTime(1000);
        expect(phase.value).toBe("done");
        await set({ done: false });
        expect(phase.value).toBe("idle");
    });

    it("a slow save shows pending after the delay, then done at once", async () => {
        const { phase, set } = setup();
        await set({ loading: true });
        vi.advanceTimersByTime(SPINNER_DELAY_MS);
        expect(phase.value).toBe("pending");
        vi.advanceTimersByTime(SPINNER_MIN_MS);
        await set({ loading: false, done: true });
        expect(phase.value).toBe("done");
        expect(await confirmationDelay()).toBe(0);
    });

    it("a save that ends just after the spinner appeared keeps it for the minimum", async () => {
        const { phase, set } = setup();
        await set({ loading: true });
        vi.advanceTimersByTime(SPINNER_DELAY_MS + 10);
        await set({ loading: false, done: true });
        expect(await confirmationDelay()).toBe(SPINNER_MIN_MS - 10);
        vi.advanceTimersByTime(SPINNER_MIN_MS - 11);
        expect(phase.value).toBe("pending");
        vi.advanceTimersByTime(1);
        expect(phase.value).toBe("done");
    });

    it("a failure returns to idle: unseen when fast, after the minimum when the spinner showed", async () => {
        const { phase, set } = setup();
        await set({ loading: true });
        vi.advanceTimersByTime(50);
        await set({ loading: false });
        vi.advanceTimersByTime(1000);
        expect(phase.value).toBe("idle");

        await set({ loading: true });
        vi.advanceTimersByTime(SPINNER_DELAY_MS + 100);
        await set({ loading: false });
        vi.advanceTimersByTime(SPINNER_MIN_MS - 101);
        expect(phase.value).toBe("pending");
        vi.advanceTimersByTime(1);
        expect(phase.value).toBe("idle");
    });

    it("never shows idle when loading clears a moment before done is set", async () => {
        const { phase, set } = setup();
        await set({ loading: true });
        vi.advanceTimersByTime(1000);
        await set({ loading: false });
        vi.advanceTimersByTime(20);
        expect(phase.value).toBe("pending");
        await set({ done: true });
        expect(phase.value).toBe("done");
    });

    it("stays pending when loading starts again during the minimum", async () => {
        const { phase, set } = setup();
        await set({ loading: true });
        vi.advanceTimersByTime(SPINNER_DELAY_MS + 10);
        await set({ loading: false });
        await set({ loading: true });
        vi.advanceTimersByTime(5000);
        expect(phase.value).toBe("pending");
    });

    it("a button that mounts loading or done shows it at once", () => {
        expect(setup({ loading: true, done: false }).phase.value).toBe("pending");
        expect(setup({ loading: false, done: true }).phase.value).toBe("done");
    });
});
