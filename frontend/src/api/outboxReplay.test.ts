import "fake-indexeddb/auto";

import type { QueryClient } from "@tanstack/vue-query";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { VueQueryPlugin } from "@tanstack/vue-query";
import { createRenderer, defineComponent, effectScope, h, type EffectScope } from "vue";

import { toast } from "~/composables/toast/useToast";
import { forgetUser, setUserStorageOwner } from "~/utils/userStorage";

import { clearOutbox, listOutbox, putOutbox } from "./outbox";
import { useOptimisticMutation } from "./optimistic";
import { DISCARDED_MESSAGE, registerDurable, replayOutbox, useOutboxReplayer, type DurableHook } from "./outboxReplay";
import { createQueryClient } from "./queryClient";

vi.mock("~/composables/toast/useToast", () => ({ toast: { push: vi.fn() } }));

type Vars = { client_id: string; name: string };
const KEY = ["replay", "add"];
const flush = () => new Promise((r) => setTimeout(r, 10));

let qc: QueryClient;
let scope: EffectScope;
let sent: string[];
let hold: boolean;

function useAdd() {
    return useOptimisticMutation<Vars, Vars>({
        mutationKey: KEY,
        mutationFn: (v) => {
            sent.push(v.client_id);
            return hold ? new Promise<Vars>(() => {}) : Promise.resolve(v);
        },
        onFailure: "mark",
        optimistic: () => [],
        durable: true,
        queryClient: qc,
    });
}

registerDurable(KEY, () => useAdd() as unknown as DurableHook);

const instantiate = (factory: () => DurableHook) => scope.run(factory)!;

beforeEach(async () => {
    setUserStorageOwner(1);
    await clearOutbox(1);
    await clearOutbox(2);
    qc = createQueryClient(vi.fn());
    scope = effectScope();
    sent = [];
    hold = false;
    vi.mocked(toast.push).mockClear();
});
afterEach(() => scope.stop());

describe("replayOutbox", () => {
    it("re-issues stored entries in seq order", async () => {
        putOutbox(KEY, { client_id: "b", name: "B" });
        putOutbox(KEY, { client_id: "a", name: "A" });
        putOutbox(KEY, { client_id: "c", name: "C" });
        await replayOutbox(1, () => qc, instantiate);
        await flush();
        expect(sent).toEqual(["b", "a", "c"]);
        expect(await listOutbox(1)).toEqual([]);
        expect(toast.push).not.toHaveBeenCalled();
    });

    it("only replays the given user's entries", async () => {
        putOutbox(KEY, { client_id: "a", name: "A" });
        setUserStorageOwner(2);
        putOutbox(KEY, { client_id: "z", name: "Z" });
        await replayOutbox(2, () => qc, instantiate);
        await flush();
        expect(sent).toEqual(["z"]);
        expect((await listOutbox(1)).map((e) => e.vars.client_id)).toEqual(["a"]);
    });

    it("keeps entries whose hook isn't registered, silently", async () => {
        putOutbox(["replay", "unknown"], { client_id: "x", name: "X" });
        putOutbox(KEY, { client_id: "a", name: "A" });
        await replayOutbox(1, () => qc, instantiate);
        await flush();
        expect(sent).toEqual(["a"]);
        expect((await listOutbox(1)).map((e) => e.vars.client_id)).toEqual(["x"]);
        expect(toast.push).not.toHaveBeenCalled();
    });

    it("drops entries from another outbox version", async () => {
        putOutbox(KEY, { client_id: "a", name: "A" });
        await flush();
        const db = await new Promise<IDBDatabase>((res) => {
            const req = indexedDB.open("st-outbox", 1);
            req.onsuccess = () => res(req.result);
        });
        const store = db.transaction("entries", "readwrite").objectStore("entries");
        const all = await new Promise<Array<Record<string, unknown>>>((res) => {
            const r = store.getAll();
            r.onsuccess = () => res(r.result);
        });
        store.put({ ...all[0], appVersion: "0" });
        await new Promise((r) => setTimeout(r, 20));
        await replayOutbox(1, () => qc, instantiate);
        await flush();
        expect(sent).toEqual([]);
        expect(await listOutbox(1)).toEqual([]);
        expect(toast.push).toHaveBeenCalledWith(DISCARDED_MESSAGE, "info");
    });

    it("skips entries that are live in the mutation cache", async () => {
        hold = true;
        const add = scope.run(useAdd)!;
        add.mutate({ client_id: "a", name: "A" });
        await flush();
        expect(sent).toEqual(["a"]);
        putOutbox(KEY, { client_id: "b", name: "B" });
        await replayOutbox(1, () => qc, instantiate);
        await flush();
        expect(sent).toEqual(["a", "b"]);
    });

    it("skips a failed entry in the cache instead of duplicating it", async () => {
        const failing = vi.fn().mockRejectedValue(new Error("boom"));
        const fail = scope.run(() =>
            useOptimisticMutation<Vars, Vars>({
                mutationKey: KEY,
                mutationFn: failing,
                onFailure: "mark",
                optimistic: () => [],
                durable: true,
                queryClient: qc,
            }),
        )!;
        fail.mutate({ client_id: "a", name: "A" });
        await flush();
        await replayOutbox(1, () => qc, instantiate);
        await flush();
        expect(sent).toEqual([]);
        expect(failing).toHaveBeenCalledTimes(1);
    });
});

describe("useOutboxReplayer", () => {
    type N = { parent?: N };
    const { createApp } = createRenderer<N, N>({
        patchProp: () => {},
        insert: (el, parent) => void (el.parent = parent),
        remove: () => {},
        createElement: () => ({}),
        createText: () => ({}),
        createComment: () => ({}),
        setText: () => {},
        setElementText: () => {},
        parentNode: (n) => n.parent ?? null,
        nextSibling: () => null,
    });

    function mountReplayer() {
        const app = createApp(
            defineComponent({
                setup() {
                    useOutboxReplayer();
                    return () => h("div");
                },
            }),
        );
        app.use(VueQueryPlugin, { queryClient: qc });
        app.mount({});
        return app;
    }

    it("replays once per sign-in, not per navigation, and again after re-login", async () => {
        putOutbox(KEY, { client_id: "a", name: "A" });
        hold = true;
        const app = mountReplayer();
        await flush();
        expect(sent).toEqual(["a"]);
        setUserStorageOwner(1);
        await flush();
        expect(sent).toEqual(["a"]);
        forgetUser();
        await flush();
        setUserStorageOwner(1);
        await flush();
        expect(sent).toEqual(["a"]);
        app.unmount();
    });

    it("waits for a signed-in user", async () => {
        putOutbox(KEY, { client_id: "a", name: "A" });
        forgetUser();
        const app = mountReplayer();
        await flush();
        expect(sent).toEqual([]);
        setUserStorageOwner(1);
        await flush();
        expect(sent).toEqual(["a"]);
        app.unmount();
    });
});
