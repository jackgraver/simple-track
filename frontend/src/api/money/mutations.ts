import { getApiErrorMessage } from "~/api/httpError";
import { useOptimisticMutation, useServerMutation } from "~/api/optimistic";
import * as endpoints from "./endpoints";
import { compareBalances, compareTransactions, removeById, restoreById } from "./cache";
import { moneyKeys } from "./keys";
import type {
    AccountBalance,
    AccountSettings,
    AccountTransaction,
    ContributionRoomSettings,
    ContributionTypeRules,
} from "./types";

/**
 * Any money write can change balances, net worth and contribution room at
 * once, so every mutation refreshes the whole money cache on settle (skipped
 * while an optimistic sibling on an overlapping key is still pending).
 * Wait-for-server: `useServerMutation` toasts the API error once (the global
 * handler is suppressed), so call sites only catch to stop their own flow.
 * `failureMessage` is the toast fallback when the API sends no message.
 */
function useMoneyMutation<TArgs, TResult = unknown>(
    fn: (args: TArgs) => Promise<TResult>,
    failureMessage = "Couldn’t save",
) {
    return useServerMutation<TArgs, TResult>({
        mutationKey: moneyKeys.mutations.write,
        mutationFn: fn,
        errorMessage: (err) => getApiErrorMessage(err, failureMessage),
        invalidate: () => [moneyKeys.all],
    });
}

export type DeleteRowVars = { accountId: number; id: number };

/**
 * Delete a transaction: the row leaves the list now; account totals, net worth
 * and room stay as they are until the refetch on settle (partial optimistic).
 */
export function useDeleteTransaction() {
    return useOptimisticMutation<DeleteRowVars, void>({
        mutationKey: moneyKeys.mutations.deleteTransaction,
        mutationFn: ({ accountId, id }) => endpoints.deleteTransaction(accountId, id),
        optimistic: ({ accountId }) => [
            {
                queryKey: moneyKeys.transactions(accountId),
                apply: (old: AccountTransaction[], v: DeleteRowVars) => removeById(old, v.id),
                revert: (cur: AccountTransaction[], v: DeleteRowVars, snap: AccountTransaction[]) =>
                    restoreById(cur, snap, v.id, compareTransactions),
            },
        ],
        errorMessage: (err) => getApiErrorMessage(err, "Failed to delete transaction"),
        invalidate: () => [moneyKeys.all],
    });
}

/** Delete a balance: the history row leaves now; the current balance and charts refresh on settle. */
export function useDeleteBalance() {
    return useOptimisticMutation<DeleteRowVars, void>({
        mutationKey: moneyKeys.mutations.deleteBalance,
        mutationFn: ({ accountId, id }) => endpoints.deleteBalance(accountId, id),
        optimistic: ({ accountId }) => [
            {
                queryKey: moneyKeys.balances(accountId),
                apply: (old: AccountBalance[], v: DeleteRowVars) => removeById(old, v.id),
                revert: (cur: AccountBalance[], v: DeleteRowVars, snap: AccountBalance[]) =>
                    restoreById(cur, snap, v.id, compareBalances),
            },
        ],
        errorMessage: (err) => getApiErrorMessage(err, "Failed to delete balance"),
        invalidate: () => [moneyKeys.all],
    });
}

/** Create an account (with its opening balance), or save an existing one's settings. Resolves to its id. */
export function useSaveAccount() {
    return useMoneyMutation(
        async (v: { id: number | null; settings: AccountSettings; opening_balance: number | null; balance_date: string }) => {
            if (v.id !== null) {
                await endpoints.updateAccount(v.id, v.settings);
                return v.id;
            }
            const created = await endpoints.createAccount({
                ...v.settings,
                opening_balance: v.opening_balance,
                balance_date: v.balance_date,
            });
            return created.ID;
        },
        "Failed to save account",
    );
}

export function useUpdateAccount() {
    return useMoneyMutation(
        (v: { id: number; settings: AccountSettings }) => endpoints.updateAccount(v.id, v.settings),
        "Failed to update account",
    );
}

export function useDeleteAccount() {
    return useMoneyMutation(endpoints.deleteAccount, "Failed to delete account");
}

export function useSetBalance() {
    return useMoneyMutation(
        ({ accountId, ...args }: { accountId: number; balance: number; date: string }) =>
            endpoints.setBalance(accountId, args),
        "Failed to record balance",
    );
}

export function useSetBalances() {
    return useMoneyMutation(endpoints.setBalances, "Failed to save balances");
}

export function useCreateTransaction() {
    return useMoneyMutation(
        ({ accountId, ...payload }: { accountId: number } & Parameters<typeof endpoints.createTransaction>[1]) =>
            endpoints.createTransaction(accountId, payload),
        "Failed to add transaction",
    );
}

/**
 * Add a contribution type, or save an existing one: its shared rules (only when the user may edit
 * them) and the user's own room settings.
 */
export function useSaveContributionType() {
    return useMoneyMutation(
        async (v: {
            id: number | null;
            canEditRules: boolean;
            rules: ContributionTypeRules;
            room: ContributionRoomSettings;
        }) => {
            if (v.id === null) {
                await endpoints.createContributionType({ ...v.rules, ...v.room });
                return;
            }
            if (v.canEditRules) await endpoints.updateContributionType(v.id, v.rules);
            await endpoints.setContributionRoom(v.id, v.room);
        },
        "Failed to save",
    );
}

export function useAddContributionPreset() {
    return useMoneyMutation(endpoints.createContributionTypeFromPreset, "Failed to add account type");
}

export function useDeleteContributionType() {
    return useMoneyMutation(endpoints.deleteContributionType, "Failed to delete");
}

export function useUpsertContributionLimit() {
    return useMoneyMutation(
        (v: { id: number; year: number; amount: number }) => endpoints.upsertContributionLimit(v.id, v.year, v.amount),
        "Failed to save limit",
    );
}

export function useDeleteContributionLimit() {
    return useMoneyMutation(
        (v: { id: number; year: number }) => endpoints.deleteContributionLimit(v.id, v.year),
        "Failed to remove limit",
    );
}

export function useSaveBirthYear() {
    return useMoneyMutation(endpoints.saveBirthYear, "Failed to save birth year");
}
