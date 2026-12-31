import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { defineComponent } from "vue";
import { createMemoryHistory, createRouter } from "vue-router";
import { queryClient } from "~/api/queryClient";

import { loadRouteComponents, preloadRouteChunks } from "./preloadChunks";

const Loaded = defineComponent({ render: () => null });

function setup() {
    const lazyA = vi.fn(() => Promise.resolve({ default: Loaded }));
    const lazyB = vi.fn(() => Promise.resolve({ default: Loaded }));
    const router = createRouter({
        history: createMemoryHistory(),
        routes: [
            { path: "/", component: Loaded },
            { path: "/a", name: "a", component: lazyA },
            { path: "/b", name: "b", component: lazyB },
            { path: "/c", name: "c", component: Loaded },
        ],
    });
    return { router, lazyA, lazyB };
}

describe("preloadRouteChunks", () => {
    beforeEach(() => vi.useFakeTimers());
    afterEach(() => {
        vi.useRealTimers();
        vi.unstubAllGlobals();
        queryClient.clear();
    });

    it("loads only the named lazy routes, once idle", async () => {
        const { router, lazyA, lazyB } = setup();
        await router.push("/");
        preloadRouteChunks(router, ["a", "c", "missing"]);
        expect(lazyA).not.toHaveBeenCalled();
        await vi.runAllTimersAsync();
        expect(lazyA).toHaveBeenCalledOnce();
        expect(lazyB).not.toHaveBeenCalled();
    });

    it("waits for the landing page's code", async () => {
        const { router, lazyA } = setup();
        let arrive!: (c: { default: typeof Loaded }) => void;
        router.addRoute({ path: "/slow", component: () => new Promise((r) => (arrive = r)) });
        const landing = router.push("/slow");
        preloadRouteChunks(router, ["a"]);
        await vi.advanceTimersByTimeAsync(5000);
        expect(lazyA).not.toHaveBeenCalled();
        arrive({ default: Loaded });
        await landing;
        await vi.runAllTimersAsync();
        expect(lazyA).toHaveBeenCalledOnce();
    });

    it("waits for the landing page's data", async () => {
        const { router, lazyA } = setup();
        await router.push("/");
        let answer!: (v: string) => void;
        void queryClient.fetchQuery({ queryKey: ["slow"], queryFn: () => new Promise<string>((r) => (answer = r)) });
        preloadRouteChunks(router, ["a"]);
        await vi.advanceTimersByTimeAsync(5000);
        expect(lazyA).not.toHaveBeenCalled();
        answer("done");
        await vi.advanceTimersByTimeAsync(5000);
        expect(lazyA).toHaveBeenCalledOnce();
    });

    it("stops waiting for a request that hangs", async () => {
        const { router, lazyA } = setup();
        await router.push("/");
        const hung = queryClient.fetchQuery({ queryKey: ["hung"], queryFn: () => new Promise<string>(() => undefined) });
        hung.catch(() => undefined); // afterEach cancels it, which rejects
        preloadRouteChunks(router, ["a"]);
        await vi.advanceTimersByTimeAsync(15_000);
        expect(lazyA).toHaveBeenCalledOnce();
    });

    it("skips Save-Data connections", async () => {
        vi.stubGlobal("navigator", { connection: { saveData: true } });
        const { router, lazyA } = setup();
        await router.push("/");
        preloadRouteChunks(router, ["a"]);
        await vi.runAllTimersAsync();
        expect(lazyA).not.toHaveBeenCalled();
    });

    it("swallows a failed chunk load", async () => {
        const { router } = setup();
        await router.push("/");
        const failing = vi.fn(() => Promise.reject(new Error("offline")));
        router.addRoute({ path: "/d", name: "d", component: failing });
        preloadRouteChunks(router, ["d"]);
        await vi.runAllTimersAsync();
        expect(failing).toHaveBeenCalledOnce();
    });
});

describe("loadRouteComponents", () => {
    it("loads the lazy components of every matched record, parents included", () => {
        const parent = vi.fn(() => Promise.resolve({ default: Loaded }));
        const child = vi.fn(() => Promise.resolve({ default: Loaded }));
        const router = createRouter({
            history: createMemoryHistory(),
            routes: [{ path: "/p", component: parent, children: [{ path: "c", name: "c", component: child }] }],
        });
        loadRouteComponents(router.resolve("/p/c"));
        expect(parent).toHaveBeenCalledOnce();
        expect(child).toHaveBeenCalledOnce();
    });

    it("skips loaded components and swallows a failed load", () => {
        const failing = vi.fn(() => Promise.reject(new Error("offline")));
        const router = createRouter({
            history: createMemoryHistory(),
            routes: [
                { path: "/x", component: Loaded },
                { path: "/y", component: failing },
            ],
        });
        expect(() => loadRouteComponents(router.resolve("/x"))).not.toThrow();
        loadRouteComponents(router.resolve("/y"));
        expect(failing).toHaveBeenCalledOnce();
    });
});
