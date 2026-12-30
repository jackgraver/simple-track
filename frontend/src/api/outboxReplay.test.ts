import "fake-indexeddb/auto";

import type { QueryClient } from "@tanstack/vue-query";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { VueQueryPlugin } from "@tanstack/vue-query";
import { createRenderer, defineComponent, effectScope, h, nextTick, type EffectScope } from "vue";

import { toast } from "~/composables/toast/useToast";
import { forgetUser, setUserStorageOwner } from "~/utils/userStorage";

import { clearOutbox, listOutbox, putOutbox } from "./outbox";
import { useOptimisticMutation } from "./optimistic";
import { DISCARDED_MESSAGE, registerDurable, replayOutbox, useOutboxReplayer, type DurableHook } from "./outboxReplay";
import { createQueryClient } from "./queryClient";

vi.mock("~/composables/toast/useToast", () => ({ toast: { push: vi.fn() } }));

type Vars = { client_id: string; name: string };
const KEY = ["replay", "add"];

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

/** Every call made, sent yet or not. A replay makes all its calls before it resolves. */
const issued = () => qc.getMutationCache().getAll().map((m) => (m.state.variables as Vars).client_id);
const storedFor = async (user: number) => (await listOutbox(user)).map((e) => e.vars.client_id);

/** The replayer has seen the current user and replayed: outbox reads are queued, so this one follows its. */
async function replayerSettled() {
    await nextTick();
    await listOutbox(1);
}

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
        await vi.waitFor(() => expect(sent).toEqual(["b", "a", "c"]));
        await vi.waitFor(async () => expect(await storedFor(1)).toEqual([]));
        expect(toast.push).not.toHaveBeenCalled();
    });

    it("only replays the given user's entries", async () => {
        putOutbox(KEY, { client_id: "a", name: "A" });
        setUserStorageOwner(2);
        putOutbox(KEY, { client_id: "z", name: "Z" });
        await replayOutbox(2, () => qc, instantiate);
        expect(issued()).toEqual(["z"]);
        await vi.waitFor(() => expect(sent).toEqual(["z"]));
        expect(await storedFor(1)).toEqual(["a"]);
    });

    it("keeps entries whose hook isn't registered, silently", async () => {
        putOutbox(["replay", "unknown"], { client_id: "x", name: "X" });
        putOutbox(KEY, { client_id: "a", name: "A" });
        await replayOutbox(1, () => qc, instantiate);
        expect(issued()).toEqual(["a"]);
        await vi.waitFor(async () => expect(await storedFor(1)).toEqual(["x"]));
        expect(sent).toEqual(["a"]);
        expect(toast.push).not.toHaveBeenCalled();
    });

    it("drops entries from another outbox version", async () => {
        putOutbox(KEY, { client_id: "a", name: "A" });
        expect(await storedFor(1)).toEqual(["a"]);
        const db = await new Promise<IDBDatabase>((res) => {
            const req = indexedDB.open("st-outbox", 1);
            req.onsuccess = () => res(req.result);
        });
        const tx = db.transaction("entries", "readwrite");
        const committed = new Promise<void>((res) => (tx.oncomplete = () => res()));
        const store = tx.objectStore("entries");
        const all = await new Promise<Array<Record<string, unknown>>>((res) => {
            const r = store.getAll();
            r.onsuccess = () => res(r.result);
        });
        store.put({ ...all[0], appVersion: "0" });
        await committed;
        await replayOutbox(1, () => qc, instantiate);
        expect(issued()).toEqual([]);
        expect(await storedFor(1)).toEqual([]);
        expect(toast.push).toHaveBeenCalledWith(DISCARDED_MESSAGE, "info");
    });

    it("skips entries that are live in the mutation cache", async () => {
        hold = true;
        const add = scope.run(useAdd)!;
        add.mutate({ client_id: "a", name: "A" });
        await vi.waitFor(() => expect(sent).toEqual(["a"]));
        putOutbox(KEY, { client_id: "b", name: "B" });
        await replayOutbox(1, () => qc, instantiate);
        expect(issued()).toEqual(["a", "b"]);
        await vi.waitFor(() => expect(sent).toEqual(["a", "b"]));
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
        await vi.waitFor(() => expect(qc.getMutationCache().findAll({ status: "error" })).toHaveLength(1));
        expect(await storedFor(1)).toEqual(["a"]);
        await replayOutbox(1, () => qc, instantiate);
        expect(issued()).toEqual(["a"]);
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
        await vi.waitFor(() => expect(sent).toEqual(["a"]));
        setUserStorageOwner(1);
        await replayerSettled();
        expect(issued()).toEqual(["a"]);
        forgetUser();
        await nextTick();
        setUserStorageOwner(1);
        await replayerSettled();
        expect(issued()).toEqual(["a"]);
        app.unmount();
    });

    it("waits for a signed-in user", async () => {
        putOutbox(KEY, { client_id: "a", name: "A" });
        forgetUser();
        const app = mountReplayer();
        await replayerSettled();
        expect(issued()).toEqual([]);
        setUserStorageOwner(1);
        await vi.waitFor(() => expect(sent).toEqual(["a"]));
        app.unmount();
    });
});
