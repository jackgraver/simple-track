import { afterEach, describe, expect, it } from "vitest";
import { hasFeature } from "./features";
import { enabledFeatures } from "./session";

describe("hasFeature", () => {
    afterEach(() => {
        enabledFeatures.value = null;
    });

    it("core (no key) is always on", () => {
        enabledFeatures.value = [];
        expect(hasFeature(undefined)).toBe(true);
    });

    it("follows the server's list", () => {
        enabledFeatures.value = ["diet"];
        expect(hasFeature("diet")).toBe(true);
        expect(hasFeature("finances")).toBe(false);
    });

    it("hides nothing while the server hasn't sent a list", () => {
        enabledFeatures.value = null;
        expect(hasFeature("finances")).toBe(true);
    });
});
