import "fake-indexeddb/auto";

import type { QueryClient } from "@tanstack/vue-query";
import { AxiosError, type AxiosResponse } from "axios";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { effectScope, type EffectScope } from "vue";

import { clearOutbox, listOutbox } from "~/api/outbox";
import { clientFor, createQueryClient, dropOwnerClients } from "~/api/queryClient";
import { setUserStorageOwner } from "~/utils/userStorage";
import type { LogSetVars } from "../cache/sets";

const http = vi.hoisted(() => ({ apiGET: vi.fn(), apiPOST: vi.fn(), apiPATCH: vi.fn(), apiDELETE: vi.fn() }));
vi.mock("~/api/client", () => http);
vi.mock("~/composables/toast/useToast", () => ({ toast: { push: vi.fn() } }));
const qcRef = vi.hoisted(() => ({ qc: null as unknown }));
vi.mock("@tanstack/vue-query", async (orig) => ({
    ...(await orig<typeof import("@tanstack/vue-query")>()),
    useQueryClient: () => qcRef.qc,
}));

import { useDeleteSet, useLogSet, useUpdateSet } from "./sets";

const ME = 1;
const ref = (client_id: string) => ({ client_id, date: "2026-11-22" as const, exercise_id: 7 });
const vars = (client_id: string): LogSetVars => ({
    ...ref(client_id),
    weight: 100,
    reps: 8,
    weight_setup: "",
    created_at: "2026-11-22T10:00:00Z",
});
// A 4xx fails at once, without the retry backoff.
const badRequest = () => new AxiosError("fail", "ERR_BAD_REQUEST", undefined, undefined, { status: 400 } as AxiosResponse);
const stored = async () => (await listOutbox(ME)).map((e) => `${e.mutationKey[3]} ${e.vars.client_id}`);

let scope: EffectScope;
function setup(qc: QueryClient) {
    qcRef.qc = qc;
    return scope.run(() => ({ log: useLogSet(), update: useUpdateSet(), del: useDeleteSet() }))!;
}

beforeEach(async () => {
    vi.clearAllMocks();
    setUserStorageOwner(ME);
    await clearOutbox(ME);
    scope = effectScope();
    http.apiPOST.mockRejectedValue(badRequest());
    http.apiPATCH.mockRejectedValue(badRequest());
    http.apiDELETE.mockResolvedValue({ exercise_removed: false });
});
afterEach(() => {
    scope.stop();
    dropOwnerClients();
});

describe("deleting a set whose save failed", () => {
    it("drops its stored create and edit, and keeps other sets' writes", async () => {
        const { log, update, del } = setup(createQueryClient(vi.fn()));
        await log.mutateAsync(vars("c1")).catch(() => {});
        await update.mutateAsync({ ...ref("c1"), reps: 9, weight: 100, weight_setup: "" }).catch(() => {});
        await log.mutateAsync(vars("c2")).catch(() => {});
        expect(await stored()).toEqual(["create c1", "update c1", "create c2"]);

        await del.mutateAsync(ref("c1"));
        expect(await stored()).toEqual(["create c2"]);
    });

    it("keeps the stored create when the delete fails", async () => {
        http.apiDELETE.mockRejectedValue(badRequest());
        const { log, del } = setup(createQueryClient(vi.fn()));
        await log.mutateAsync(vars("c1")).catch(() => {});
        await del.mutateAsync(ref("c1")).catch(() => {});
        expect(await stored()).toEqual(["create c1"]);
    });

    it("drops a create stored for someone else's data", async () => {
        const { log, del } = setup(clientFor(2));
        await log.mutateAsync(vars("c1")).catch(() => {});
        expect(await listOutbox(ME)).toEqual([expect.objectContaining({ owner: 2 })]);

        await del.mutateAsync(ref("c1"));
        expect(await stored()).toEqual([]);
    });
});
