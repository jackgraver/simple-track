import "fake-indexeddb/auto";

import { effectScope } from "vue";
import type { AxiosAdapter, InternalAxiosRequestConfig } from "axios";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";

import { notifyNotShared, resetOwners, selectOwner, setNotSharedHandler } from "~/composables/sharing/selection";
import { setUserStorageOwner } from "~/utils/userStorage";

import { api, LOST_OWNER_MESSAGE, OWNER_HEADER } from "./client";
import { useOptimisticMutation } from "./optimistic";
import { clearOutbox, listOutbox, outboxId } from "./outbox";
import { keepOwner, runAs } from "./owner";
import { registerDurable, replayOutbox, type DurableHook } from "./outboxReplay";
import { clientFor, createQueryClient, dropOwnerClients, ownerOf, queryClient } from "./queryClient";

vi.mock("~/composables/toast/useToast", () => ({ toast: { push: vi.fn() } }));

const ME = 1;
const ALICE = 7;
const flush = () => new Promise((r) => setTimeout(r, 10));

let sent: { url: string; owner: string | undefined }[];
let status: number;
let body: unknown;

const adapter: AxiosAdapter = async (config: InternalAxiosRequestConfig) => {
    sent.push({ url: config.url ?? "", owner: config.headers.get(OWNER_HEADER)?.toString() });
    const response = { status, statusText: "", headers: {}, data: body, config };
    if (status >= 400) throw Object.assign(new Error(`status ${status}`), { config, response, isAxiosError: true });
    return response;
};

const get = (url: string, config = {}) => api.get(url, { adapter, ...config }).then((r) => r.data);
const ownersSent = () => sent.map((s) => s.owner ?? null);

beforeEach(async () => {
    setUserStorageOwner(ME);
    await clearOutbox(ME);
    sent = [];
    status = 200;
    body = {};
    resetOwners();
});
afterEach(() => {
    dropOwnerClients();
    queryClient.clear();
    setNotSharedHandler(null);
});

describe("X-Owner", () => {
    it("names the owner a request runs as, and nobody for your own", async () => {
        await runAs(ALICE, () => get("/diet/logs/today"));
        await runAs(null, () => get("/diet/logs/today"));
        await runAs(ME, () => get("/diet/logs/today"));
        expect(ownersSent()).toEqual([String(ALICE), null, null]);
    });

    it("never goes to auth, admin or sharing routes, or a selfOnly call", async () => {
        await runAs(ALICE, () => Promise.all([get("/auth/me"), get("/admin/users"), get("/sharing/grants"), get("/media/lookup", { selfOnly: true })]));
        expect(ownersSent()).toEqual([null, null, null, null]);
    });

    it("is read when the request is issued: an await in between loses it unless kept", async () => {
        const lost = runAs(ALICE, async () => {
            await flush();
            return get("/workout/sets");
        });
        const kept = runAs(ALICE, async () => {
            const asOwner = keepOwner();
            await flush();
            return asOwner(() => get("/workout/sets"));
        });
        await Promise.all([lost, kept]);
        expect(ownersSent()).toEqual([null, String(ALICE)]);
    });

    it("refuses a request with no owner while a module shows someone else's data", async () => {
        selectOwner("diet", ALICE);
        await expect(get("/diet/logs/today")).rejects.toThrow(LOST_OWNER_MESSAGE);
        await expect(get("/auth/me")).resolves.toEqual({});
        await expect(runAs(null, () => get("/diet/logs/today"))).resolves.toEqual({});
    });

    it("reports a not_shared refusal about an owner", async () => {
        const refused = vi.fn();
        setNotSharedHandler(refused);
        status = 403;
        body = { code: "not_shared", error: "This isn't shared with you" };
        await expect(runAs(ALICE, () => get("/diet/logs/today"))).rejects.toThrow();
        await expect(runAs(null, () => get("/diet/logs/today"))).rejects.toThrow();
        expect(refused).toHaveBeenCalledTimes(1);
        expect(refused).toHaveBeenCalledWith(ALICE);
        notifyNotShared(ALICE);
        expect(refused).toHaveBeenCalledTimes(2);
    });
});

describe("a cache per owner", () => {
    it("keeps each person's entries apart under the same key", async () => {
        const fetchDay = () => get("/diet/logs/today").then(() => sent[sent.length - 1]!.owner ?? "me");
        const alice = clientFor(ALICE);
        expect(clientFor(ALICE)).toBe(alice);
        expect(clientFor(null)).toBe(queryClient);
        expect(ownerOf(alice)).toBe(ALICE);
        await queryClient.fetchQuery({ queryKey: ["diet", "day"], queryFn: fetchDay });
        await alice.fetchQuery({ queryKey: ["diet", "day"], queryFn: fetchDay });
        expect(queryClient.getQueryData(["diet", "day"])).toBe("me");
        expect(alice.getQueryData(["diet", "day"])).toBe(String(ALICE));
        await queryClient.invalidateQueries({ queryKey: ["diet"] });
        expect(alice.getQueryState(["diet", "day"])?.isInvalidated).toBe(false);
    });

    it("runs a refetch as its owner whatever runs around it", async () => {
        const alice = clientFor(ALICE);
        await alice.fetchQuery({ queryKey: ["k"], queryFn: () => get("/diet/logs/today") });
        await runAs(null, () => alice.refetchQueries({ queryKey: ["k"] }));
        expect(ownersSent()).toEqual([String(ALICE), String(ALICE)]);
    });

    it("drops a person's cache", async () => {
        const alice = clientFor(ALICE);
        alice.setQueryData(["k"], 1);
        dropOwnerClients(ALICE);
        expect(clientFor(ALICE)).not.toBe(alice);
        expect(clientFor(ALICE).getQueryData(["k"])).toBeUndefined();
    });
});

type Vars = { client_id: string };
const KEY = ["owner-test", "add"];

function useAdd(qc: ReturnType<typeof createQueryClient>) {
    return useOptimisticMutation<Vars, unknown>({
        mutationKey: KEY,
        mutationFn: () => get("/workout/sets"),
        optimistic: () => [],
        onFailure: "mark",
        scope: () => ({ id: "one-at-a-time" }),
        durable: true,
        queryClient: qc,
    });
}

describe("mutations and the outbox", () => {
    it("send as the cache's owner, after waiting for their scope", async () => {
        const scope = effectScope();
        const mine = scope.run(() => useAdd(queryClient))!;
        const hers = scope.run(() => useAdd(clientFor(ALICE)))!;
        await Promise.all([mine.mutateAsync({ client_id: "a" }), hers.mutateAsync({ client_id: "b" })]);
        expect(ownersSent()).toEqual([null, String(ALICE)]);
        scope.stop();
    });

    it("store the owner with the entry, and your own entries keep their old id", async () => {
        const scope = effectScope();
        const hers = scope.run(() => useAdd(clientFor(ALICE)))!;
        status = 500;
        hers.mutate({ client_id: "b" });
        await flush();
        const [entry] = await listOutbox(ME);
        expect(entry?.owner).toBe(ALICE);
        expect(entry?.id).toBe(outboxId(ME, KEY, "b", ALICE));
        expect(outboxId(ME, KEY, "b")).toBe(`${ME}|${JSON.stringify(KEY)}|b`);
        scope.stop();
    });

    it("replay an entry as its owner, unless it is still live in their cache", async () => {
        const scope = effectScope();
        status = 500;
        scope.run(() => useAdd(clientFor(ALICE)))!.mutate({ client_id: "b" });
        await flush();
        expect((await listOutbox(ME)).length).toBe(1);
        status = 200;
        sent = [];
        registerDurable(KEY, () => ({}) as DurableHook);
        const used: unknown[] = [];
        const replay = () =>
            replayOutbox(ME, clientFor, (_factory, qc) => {
                used.push(ownerOf(qc));
                return scope.run(() => useAdd(qc as ReturnType<typeof createQueryClient>))! as unknown as DurableHook;
            });
        await replay();
        expect(used).toEqual([]);
        // A relaunch: the failed call is no longer in her cache, only in the outbox.
        clientFor(ALICE).getMutationCache().clear();
        await replay();
        await flush();
        expect(used).toEqual([ALICE]);
        expect(ownersSent()).toEqual([String(ALICE)]);
        scope.stop();
    });
});
