import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { effectScope, nextTick, ref } from "vue";

import { announcement } from "./announce";
import { PENDING_DELAY_MS, PENDING_MIN_MS, useButtonPhase } from "./useButtonPhase";
import { useSavedFlash } from "./useSavedFlash";

beforeEach(() => vi.useFakeTimers());
afterEach(() => vi.useRealTimers());

const setup = () => {
    const scope = effectScope();
    return { scope, saved: scope.run(useSavedFlash)! };
};

describe("useSavedFlash", () => {
    it("marks only its key, for a moment, and reads the message out", async () => {
        const { saved } = setup();
        saved.flash("Cup saved", 2);
        expect([saved.isSaved(2), saved.isSaved(1), saved.isSaved()]).toEqual([true, false, false]);
        await nextTick();
        expect(announcement.value).toBe("Cup saved");
        vi.advanceTimersByTime(1500);
        expect(saved.isSaved(2)).toBe(false);
    });

    it("a second save restarts the moment", () => {
        const { saved } = setup();
        saved.flash("Saved");
        vi.advanceTimersByTime(1000);
        saved.flash("Saved");
        vi.advanceTimersByTime(1000);
        expect(saved.isSaved()).toBe(true);
    });

    it("hold is false when the view closed meanwhile", async () => {
        const open = setup();
        const stays = open.saved.hold("Saved");
        await vi.advanceTimersByTimeAsync(650);
        expect(await stays).toBe(true);

        const closed = setup();
        const gone = closed.saved.hold("Saved");
        closed.scope.stop();
        await vi.advanceTimersByTimeAsync(650);
        expect(await gone).toBe(false);
    });

    it("hold counts from when the button shows done, not from when the save ended", async () => {
        const { scope, saved } = setup();
        const loading = ref(false);
        const phase = scope.run(() => useButtonPhase(loading, () => saved.isSaved()))!;
        loading.value = true;
        await nextTick();
        await vi.advanceTimersByTimeAsync(PENDING_DELAY_MS + 50);

        let closed = false;
        loading.value = false;
        void saved.hold("Saved").then(() => (closed = true));
        await vi.advanceTimersByTimeAsync(PENDING_MIN_MS - 50);
        expect(phase.value).toBe("done");
        await vi.advanceTimersByTimeAsync(649);
        expect(closed).toBe(false);
        await vi.advanceTimersByTimeAsync(1);
        expect(closed).toBe(true);
    });

    it("still reads the message out after its view is gone", async () => {
        const { scope, saved } = setup();
        scope.stop();
        saved.flash("Meal logged");
        await nextTick();
        expect(announcement.value).toBe("Meal logged");
    });
});
