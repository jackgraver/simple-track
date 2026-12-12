import "fake-indexeddb/auto";

import { AxiosError, type AxiosResponse } from "axios";
import type { QueryClient } from "@tanstack/vue-query";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { effectScope, type EffectScope } from "vue";

import { clearOutbox, listOutbox } from "./outbox";
import { useOptimisticMutation, type CachePatch } from "./optimistic";
import { createQueryClient } from "./queryClient";
import { forgetUser, setUserStorageOwner } from "~/utils/userStorage";
import { toast } from "~/composables/toast/useToast";

vi.mock("~/composables/toast/useToast", () => ({ toast: { push: vi.fn() } }));

type Row = { client_id: string; name: string };
type Vars = { client_id: string; name: string };
const LIST = ["rows", "list"];
const KEY = ["rows", "add"];

const addRow: CachePatch<Vars, Row[]> = {
    queryKey: LIST,
    apply: (old, v) => [...old.filter((r) => r.client_id !== v.client_id), { client_id: v.client_id, name: v.name }],
    revert: (cur, v) => cur.filter((r) => r.client_id !== v.client_id),
};

function deferred<T>() {
    let resolve!: (v: T) => void;
    let reject!: (e: unknown) => void;
    const promise = new Promise<T>((res, rej) => {
        resolve = res;
        reject = rej;
    });
    return { promise, resolve, reject };
}

const notFound = () => new AxiosError("fail", "ERR_BAD_REQUEST", undefined, undefined, { status: 404 } as AxiosResponse);

const flush = () => new Promise((r) => setTimeout(r, 10));

let scope: EffectScope;
let qc: QueryClient;
let pending: ReturnType<typeof deferred<Row>>[];

function useAdd(opts: { durable?: boolean; onFailure?: "mark" | "rollback"; qc?: QueryClient; gone?: boolean } = {}) {
    return scope.run(() =>
        useOptimisticMutation<Vars, Row>({
            mutationKey: KEY,
            mutationFn: () => {
                const d = deferred<Row>();
                pending.push(d);
                return d.promise;
            },
            optimistic: () => [addRow],
            queryClient: opts.qc ?? qc,
            durable: opts.durable,
            onFailure: opts.onFailure,
            ...(opts.gone && { goneMessage: () => "gone" }),
        }),
    )!;
}

beforeEach(async () => {
    setUserStorageOwner(1);
    await clearOutbox(1);
    qc = createQueryClient(vi.fn());
    qc.setQueryData<Row[]>(LIST, []);
    pending = [];
    scope = effectScope();
});
afterEach(() => scope.stop());

describe("durable outbox", () => {
    it("stores each call on mutate in tap order", async () => {
        const add = useAdd({ durable: true });
        add.mutate({ client_id: "b", name: "B" });
        add.mutate({ client_id: "a", name: "A" });
        await flush();
        const entries = await listOutbox(1);
        expect(entries.map((e) => e.vars.client_id)).toEqual(["b", "a"]);
        expect(entries[0].seq).toBeLessThan(entries[1].seq);
        expect(entries[0].mutationKey).toEqual(KEY);
    });

    it("removes the entry on success", async () => {
        const add = useAdd({ durable: true });
        add.mutate({ client_id: "a", name: "A" });
        await flush();
        expect(await listOutbox(1)).toHaveLength(1);
        pending[0].resolve({ client_id: "a", name: "A" });
        await flush();
        expect(await listOutbox(1)).toHaveLength(0);
    });

    it("an earlier call's success keeps a later call's entry on the same client_id", async () => {
        const add = useAdd({ durable: true });
        add.mutate({ client_id: "a", name: "first" });
        add.mutate({ client_id: "a", name: "second" });
        await flush();
        pending[0].resolve({ client_id: "a", name: "first" });
        await flush();
        expect((await listOutbox(1)).map((e) => e.vars.name)).toEqual(["second"]);
        pending[1].resolve({ client_id: "a", name: "second" });
        await flush();
        expect(await listOutbox(1)).toEqual([]);
    });

    it("keeps a failed 'mark' entry until dismissed", async () => {
        const add = useAdd({ durable: true, onFailure: "mark" });
        const vars = { client_id: "a", name: "A" };
        add.mutate(vars);
        await flush();
        pending[0].reject(new Error("boom"));
        await flush();
        expect(await listOutbox(1)).toHaveLength(1);
        add.dismiss(vars);
        await flush();
        expect(await listOutbox(1)).toHaveLength(0);
    });

    it("forgets a 'mark' call on a 404 when the hook says its target can be gone", async () => {
        const add = useAdd({ durable: true, onFailure: "mark", gone: true });
        add.mutate({ client_id: "a", name: "A" });
        await flush();
        pending[0].reject(notFound());
        await flush();
        expect(await listOutbox(1)).toHaveLength(0);
        expect(qc.getMutationCache().findAll({ status: "error" })).toEqual([]);
        expect(toast.push).toHaveBeenCalledWith("gone", "info");
    });

    it("keeps a failed 'mark' entry on a 404 without goneMessage", async () => {
        const add = useAdd({ durable: true, onFailure: "mark" });
        add.mutate({ client_id: "a", name: "A" });
        await flush();
        pending[0].reject(notFound());
        await flush();
        expect(await listOutbox(1)).toHaveLength(1);
    });

    it("keeps the original seq when a failed call is retried", async () => {
        const add = useAdd({ durable: true, onFailure: "mark" });
        add.mutate({ client_id: "a", name: "A" });
        add.mutate({ client_id: "b", name: "B" });
        await flush();
        const before = await listOutbox(1);
        pending[0].reject(new Error("boom"));
        await flush();
        add.retry({ client_id: "a", name: "A" });
        await flush();
        const after = await listOutbox(1);
        expect(after.map((e) => [e.vars.client_id, e.seq])).toEqual(before.map((e) => [e.vars.client_id, e.seq]));
    });

    it("re-mutating a stored call doesn't duplicate or reorder it", async () => {
        const add = useAdd({ durable: true });
        add.mutate({ client_id: "a", name: "A" });
        add.mutate({ client_id: "b", name: "B" });
        await flush();
        const before = await listOutbox(1);
        add.mutate(before[0].vars as Vars);
        await flush();
        const after = await listOutbox(1);
        expect(after.map((e) => [e.vars.client_id, e.seq])).toEqual(before.map((e) => [e.vars.client_id, e.seq]));
    });

    it("removes the entry when a 'rollback' call fails", async () => {
        const add = useAdd({ durable: true });
        add.mutate({ client_id: "a", name: "A" });
        await flush();
        expect(await listOutbox(1)).toHaveLength(1);
        pending[0].reject(new Error("boom"));
        await flush();
        expect(await listOutbox(1)).toHaveLength(0);
    });

    it("never touches the outbox for non-durable hooks", async () => {
        const add = useAdd();
        add.mutate({ client_id: "a", name: "A" });
        await flush();
        expect(await listOutbox(1)).toHaveLength(0);
    });

    it("ignores vars without a client_id", async () => {
        const add = scope.run(() =>
            useOptimisticMutation<{ name: string }, Row>({
                mutationKey: ["rows", "noid"],
                mutationFn: () => new Promise(() => {}),
                optimistic: () => [],
                queryClient: qc,
                durable: true,
            }),
        )!;
        add.mutate({ name: "A" });
        await flush();
        expect(await listOutbox(1)).toHaveLength(0);
    });

    it("still runs the mutation when IndexedDB is unavailable", async () => {
        vi.resetModules();
        vi.stubGlobal("indexedDB", undefined);
        try {
            const { useOptimisticMutation: useOpt } = await import("./optimistic");
            const { setUserStorageOwner: setOwner } = await import("~/utils/userStorage");
            const { createQueryClient: create } = await import("./queryClient");
            const client = create(vi.fn());
            client.setQueryData<Row[]>(LIST, []);
            setOwner(1);
            const fn = vi.fn(async (v: Vars) => ({ client_id: v.client_id, name: v.name }));
            const add = scope.run(() =>
                useOpt<Vars, Row>({
                    mutationKey: KEY,
                    mutationFn: fn,
                    optimistic: () => [addRow],
                    queryClient: client,
                    durable: true,
                }),
            )!;
            add.mutate({ client_id: "a", name: "A" });
            await flush();
            expect(fn).toHaveBeenCalledTimes(1);
            expect(client.getQueryData<Row[]>(LIST)).toEqual([{ client_id: "a", name: "A" }]);
        } finally {
            vi.unstubAllGlobals();
        }
    });

    describe("401", () => {
        const httpError = (status: number) =>
            new AxiosError("fail", "ERR_BAD_RESPONSE", undefined, undefined, { status } as AxiosResponse);

        beforeEach(() => vi.mocked(toast.push).mockClear());

        it("'mark': keeps the entry, leaves no failed mutation or row, no toast", async () => {
            const add = useAdd({ durable: true, onFailure: "mark" });
            add.mutate({ client_id: "a", name: "A" });
            await flush();
            forgetUser();
            pending[0].reject(httpError(401));
            await flush();
            expect(await listOutbox(1)).toHaveLength(1);
            expect(qc.getMutationCache().findAll({ mutationKey: KEY, status: "error" })).toEqual([]);
            expect(qc.getQueryData<Row[]>(LIST)).toEqual([]);
            expect(toast.push).not.toHaveBeenCalled();
        });

        it("'rollback': keeps the entry even while the user is still known, no toast", async () => {
            const add = useAdd({ durable: true });
            add.mutate({ client_id: "a", name: "A" });
            await flush();
            pending[0].reject(httpError(401));
            await flush();
            expect(await listOutbox(1)).toHaveLength(1);
            expect(qc.getQueryData<Row[]>(LIST)).toEqual([]);
            expect(toast.push).not.toHaveBeenCalled();
        });

        it("is not retried", async () => {
            const add = scope.run(() =>
                useOptimisticMutation<Vars, Row>({
                    mutationKey: KEY,
                    mutationFn: () => {
                        const d = deferred<Row>();
                        pending.push(d);
                        return d.promise;
                    },
                    optimistic: () => [addRow],
                    queryClient: qc,
                    durable: true,
                    retry: 3,
                    retryDelay: 0,
                }),
            )!;
            add.mutate({ client_id: "a", name: "A" });
            await flush();
            pending[0].reject(httpError(401));
            await flush();
            expect(pending).toHaveLength(1);
        });

        it("non-durable 401 still rolls back and toasts", async () => {
            const add = useAdd();
            add.mutate({ client_id: "a", name: "A" });
            await flush();
            pending[0].reject(httpError(401));
            await flush();
            expect(qc.getQueryData<Row[]>(LIST)).toEqual([]);
            expect(toast.push).toHaveBeenCalledTimes(1);
        });

        it("durable 500 in 'mark' mode keeps the entry and the failed row", async () => {
            const add = useAdd({ durable: true, onFailure: "mark" });
            add.mutate({ client_id: "a", name: "A" });
            await flush();
            pending[0].reject(httpError(500));
            await flush();
            expect(await listOutbox(1)).toHaveLength(1);
            expect(qc.getMutationCache().findAll({ mutationKey: KEY, status: "error" })).toHaveLength(1);
            expect(qc.getQueryData<Row[]>(LIST)).toEqual([{ client_id: "a", name: "A" }]);
        });
    });
});
