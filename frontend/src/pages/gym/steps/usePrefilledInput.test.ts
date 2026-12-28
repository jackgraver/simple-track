import { afterEach, beforeEach, describe, expect, it } from "vitest";
import { effectScope, nextTick, ref, type EffectScope } from "vue";
import { usePrefilledInput } from "./usePrefilledInput";

describe("usePrefilledInput", () => {
    let scope: EffectScope;
    beforeEach(() => {
        scope = effectScope();
    });
    afterEach(() => scope.stop());

    const setup = (initial: string) => {
        const day = ref(0);
        const saved = ref(initial);
        const input = scope.run(() => usePrefilledInput(day, saved))!;
        return { day, saved, input };
    };

    it("starts with the value already saved", () => {
        expect(setup("5000").input.value).toBe("5000");
    });

    it("fills an empty field when the logs load", async () => {
        const { saved, input } = setup("");
        saved.value = "5000";
        await nextTick();
        expect(input.value).toBe("5000");
    });

    it("keeps text typed before the logs load", async () => {
        const { saved, input } = setup("");
        input.value = "7000";
        saved.value = "5000";
        await nextTick();
        expect(input.value).toBe("7000");
    });

    it("follows a refetch while untouched, and keeps typed text through one", async () => {
        const { saved, input } = setup("5000");
        saved.value = "6000";
        await nextTick();
        expect(input.value).toBe("6000");
        input.value = "7000";
        saved.value = "6500";
        await nextTick();
        expect(input.value).toBe("7000");
    });

    it("loads the picked day's value over typed text, and is empty on a day without one", async () => {
        const { day, saved, input } = setup("5000");
        input.value = "7000";
        day.value = 1;
        saved.value = "";
        await nextTick();
        expect(input.value).toBe("");
        day.value = 2;
        saved.value = "7200";
        await nextTick();
        expect(input.value).toBe("7200");
    });

    it("clears typed text when the picked day has the same saved value", async () => {
        const { day, input } = setup("5000");
        input.value = "7000";
        day.value = 1;
        await nextTick();
        expect(input.value).toBe("5000");
    });

    it("returns to the saved value when an optimistic save rolls back", async () => {
        const { saved, input } = setup("5000");
        input.value = "7000";
        saved.value = "7000";
        await nextTick();
        saved.value = "5000";
        await nextTick();
        expect(input.value).toBe("5000");
    });
});
