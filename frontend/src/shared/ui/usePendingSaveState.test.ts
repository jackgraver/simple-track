import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { effectScope, nextTick, ref } from "vue";
import { usePendingSaveState } from "./usePendingSaveState";

describe("usePendingSaveState", () => {
    beforeEach(() => vi.useFakeTimers());
    afterEach(() => vi.useRealTimers());

    const setup = (failed = ref(false)) => {
        const pending = ref(true);
        const state = effectScope().run(() =>
            usePendingSaveState(pending, { failed }),
        )!;
        return { pending, failed, ...state };
    };

    it("shows nothing for a save that lands inside the delay", async () => {
        const { pending, saving, justSaved } = setup();
        vi.advanceTimersByTime(200);
        pending.value = false;
        await nextTick();
        vi.advanceTimersByTime(1000);
        expect(saving.value).toBe(false);
        expect(justSaved.value).toBe(false);
    });

    it("shows saving after the delay, then a brief saved confirmation", async () => {
        const { pending, saving, justSaved } = setup();
        vi.advanceTimersByTime(300);
        expect(saving.value).toBe(true);
        vi.advanceTimersByTime(700);
        pending.value = false;
        await nextTick();
        vi.advanceTimersByTime(0);
        expect(saving.value).toBe(false);
        expect(justSaved.value).toBe(true);
        vi.advanceTimersByTime(400);
        expect(justSaved.value).toBe(false);
    });

    it("keeps saving up for the minimum time when the save lands just past the delay", async () => {
        const { pending, saving, justSaved } = setup();
        vi.advanceTimersByTime(310);
        pending.value = false;
        await nextTick();
        expect(saving.value).toBe(true);
        vi.advanceTimersByTime(590);
        expect(saving.value).toBe(false);
        expect(justSaved.value).toBe(true);
    });

    it("shows no confirmation when the save failed", async () => {
        const { pending, failed, saving, justSaved } = setup();
        vi.advanceTimersByTime(300);
        failed.value = true;
        pending.value = false;
        await nextTick();
        vi.advanceTimersByTime(600);
        expect(saving.value).toBe(false);
        expect(justSaved.value).toBe(false);
    });

    it("clears the confirmation when it goes pending again", async () => {
        const { pending, justSaved } = setup();
        vi.advanceTimersByTime(300);
        pending.value = false;
        await nextTick();
        vi.advanceTimersByTime(600);
        expect(justSaved.value).toBe(true);
        pending.value = true;
        await nextTick();
        expect(justSaved.value).toBe(false);
    });
});
