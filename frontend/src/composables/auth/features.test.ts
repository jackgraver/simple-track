import { afterEach, describe, expect, it } from "vitest";
import { featuresHeaderDiffers, hasFeature } from "./features";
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

describe("featuresHeaderDiffers", () => {
    afterEach(() => {
        enabledFeatures.value = null;
    });

    it("matches the same keys in any order", () => {
        enabledFeatures.value = ["media", "diet"];
        expect(featuresHeaderDiffers("diet,media")).toBe(false);
        expect(featuresHeaderDiffers("diet")).toBe(true);
        expect(featuresHeaderDiffers("diet,media,finances")).toBe(true);
    });

    it("reads - as no features", () => {
        enabledFeatures.value = [];
        expect(featuresHeaderDiffers("-")).toBe(false);
        expect(featuresHeaderDiffers("diet")).toBe(true);
    });

    it("says nothing when either side is unknown", () => {
        enabledFeatures.value = null;
        expect(featuresHeaderDiffers("diet")).toBe(false);
        enabledFeatures.value = ["diet"];
        expect(featuresHeaderDiffers(undefined)).toBe(false);
    });
});
