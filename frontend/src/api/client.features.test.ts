import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import type { AxiosAdapter } from "axios";
import { api } from "./client";
import { enabledFeatures, setFeaturesChangedHandler } from "~/composables/auth/session";

function respondWith(status: number, headers: Record<string, string>, data: unknown = {}): AxiosAdapter {
    return async (config) => {
        const response = { status, statusText: "", headers, data, config };
        if (status >= 400) {
            throw Object.assign(new Error(`status ${status}`), { config, response, isAxiosError: true });
        }
        return response;
    };
}

describe("api client: features changed", () => {
    const changed = vi.fn();

    beforeEach(() => {
        changed.mockClear();
        setFeaturesChangedHandler(changed);
        enabledFeatures.value = ["diet", "media"];
    });

    afterEach(() => {
        enabledFeatures.value = null;
    });

    it("stays quiet while X-Features matches", async () => {
        await api.get("/workout/logs", { adapter: respondWith(200, { "x-features": "diet,media" }) });
        expect(changed).not.toHaveBeenCalled();
    });

    it("reports a changed X-Features once per response", async () => {
        await api.get("/workout/logs", { adapter: respondWith(200, { "x-features": "diet,media,finances" }) });
        expect(changed).toHaveBeenCalledTimes(1);
    });

    it("reads X-Features on error responses too", async () => {
        await expect(api.get("/diet/plans", { adapter: respondWith(400, { "x-features": "diet" }) })).rejects.toThrow();
        expect(changed).toHaveBeenCalledTimes(1);
    });

    it("reports a feature_disabled 403 once", async () => {
        const adapter = respondWith(403, { "x-features": "diet" }, { code: "feature_disabled", feature: "media" });
        await expect(api.get("/media/stats", { adapter })).rejects.toThrow();
        expect(changed).toHaveBeenCalledTimes(1);
    });

    it("leaves /auth/me to apply its own list", async () => {
        await api.get("/auth/me", { adapter: respondWith(200, { "x-features": "diet" }) });
        expect(changed).not.toHaveBeenCalled();
    });
});
