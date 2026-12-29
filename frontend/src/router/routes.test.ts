import { describe, expect, it } from "vitest";
import { createMemoryHistory, createRouter } from "vue-router";
import type { FeatureKey } from "~/composables/auth/features";
import { appRoutes } from "./routes";

// Where each feature's pages live. Typed by FeatureKey, so a new feature has to be added here.
const featurePaths: Record<FeatureKey, string[]> = {
    diet: ["/diet", "/grocery"],
    finances: ["/finances", "/finance"],
    media: ["/media"],
    progress: ["/home", "/progress"],
    time: ["/time"],
};

function expectedFeature(path: string): FeatureKey | undefined {
    for (const [key, prefixes] of Object.entries(featurePaths) as [FeatureKey, string[]][]) {
        if (prefixes.some((p) => path === p || path.startsWith(`${p}/`))) return key;
    }
    return undefined;
}

const samplePath = (pattern: string) => pattern.replace(/:\w+(\([^)]*\))?/g, "1");

describe("route features", () => {
    const router = createRouter({ history: createMemoryHistory(), routes: appRoutes });
    const records = router.getRoutes().filter((r) => !r.path.includes("pathMatch"));

    it.each(records.map((r) => [r.path]))("%s has the feature of its path", (pattern) => {
        const path = samplePath(pattern);
        const resolved = router.resolve(path);
        expect(resolved.matched[resolved.matched.length - 1]?.path).toBe(pattern);
        expect(resolved.meta.feature).toBe(expectedFeature(path));
    });

    it("covers every feature", () => {
        const gated = new Set(records.map((r) => expectedFeature(r.path)).filter(Boolean));
        expect([...gated].sort()).toEqual(Object.keys(featurePaths).sort());
    });
});
