import { describe, expect, it, vi } from "vitest";

import { useDeleteBalance, useDeleteTransaction } from "./mutations";
import type { AccountBalance, AccountTransaction } from "./types";

const tx = (ID: number, date: string): AccountTransaction => ({
    ID,
    account_id: 1,
    kind: "deposit",
    amount: 10,
    date,
    note: "",
});
const bal = (ID: number, date: string): AccountBalance => ({ ID, account_id: 1, date, balance: 100 });

// The hooks use useMutation, which needs a component; exercise the optimistic config directly.
vi.mock("~/api/optimistic", () => ({
    useOptimisticMutation: (opts: unknown) => opts,
    useServerMutation: (opts: unknown) => opts,
}));
vi.mock("./endpoints", () => ({ deleteTransaction: vi.fn(), deleteBalance: vi.fn() }));

describe("delete hooks (partial optimistic)", () => {
    it("transaction: patches only the transactions list; totals refetch on settle", () => {
        const opts = useDeleteTransaction() as any;
        const [patch, ...rest] = opts.optimistic({ accountId: 5, id: 2 });
        expect(rest).toEqual([]);
        expect(patch.queryKey).toEqual(["money", "account", 5, "transactions"]);
        expect(patch.apply([tx(1, "2026-01-01"), tx(2, "2026-01-02")], { accountId: 5, id: 2 }).map((t: AccountTransaction) => t.ID)).toEqual([1]);
        expect(opts.invalidate()).toEqual([["money"]]);
    });

    it("balance: patches only the balances list; revert restores the row", () => {
        const opts = useDeleteBalance() as any;
        const [patch] = opts.optimistic({ accountId: 5, id: 2 });
        expect(patch.queryKey).toEqual(["money", "account", 5, "balances"]);
        const snap = [bal(2, "2026-02-01"), bal(1, "2026-01-01")];
        expect(patch.revert([bal(1, "2026-01-01")], { accountId: 5, id: 2 }, snap).map((b: AccountBalance) => b.ID)).toEqual([2, 1]);
    });
});

