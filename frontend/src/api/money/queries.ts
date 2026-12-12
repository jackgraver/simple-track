import { queryOptions, useQuery } from "@tanstack/vue-query";
import { computed, type MaybeRefOrGetter, toValue } from "vue";
import * as endpoints from "./endpoints";
import { moneyKeys } from "./keys";

/** Single source for hooks and route prefetch. */
export const moneyQueries = {
    accounts: (includeArchived = false) =>
        queryOptions({
            queryKey: moneyKeys.accounts(includeArchived),
            queryFn: () => endpoints.fetchAccounts(includeArchived),
        }),
    netWorth: () =>
        queryOptions({
            queryKey: moneyKeys.netWorth,
            queryFn: endpoints.fetchNetWorthHistory,
        }),
};

export function useAccounts(includeArchived: MaybeRefOrGetter<boolean> = false) {
    return useQuery({
        queryKey: computed(() => moneyKeys.accounts(toValue(includeArchived))),
        queryFn: () => endpoints.fetchAccounts(toValue(includeArchived)),
        placeholderData: (previous) => previous,
    });
}

export function useAccount(id: MaybeRefOrGetter<number>) {
    return useQuery({
        queryKey: computed(() => moneyKeys.account(toValue(id))),
        queryFn: () => endpoints.fetchAccount(toValue(id)),
        enabled: computed(() => Number.isFinite(toValue(id))),
    });
}

export function useBalances(id: MaybeRefOrGetter<number>) {
    return useQuery({
        queryKey: computed(() => moneyKeys.balances(toValue(id))),
        queryFn: () => endpoints.fetchBalances(toValue(id)),
        enabled: computed(() => Number.isFinite(toValue(id))),
    });
}

export function useTransactions(id: MaybeRefOrGetter<number>) {
    return useQuery({
        queryKey: computed(() => moneyKeys.transactions(toValue(id))),
        queryFn: () => endpoints.fetchTransactions(toValue(id)),
        enabled: computed(() => Number.isFinite(toValue(id))),
    });
}

export function useNetWorthHistory() {
    return useQuery(moneyQueries.netWorth());
}

export function useContributionTypes() {
    return useQuery({
        queryKey: moneyKeys.contributionTypes,
        queryFn: endpoints.fetchContributionTypes,
    });
}

export function useContributionPresets() {
    return useQuery({
        queryKey: moneyKeys.presets,
        queryFn: endpoints.fetchContributionPresets,
        staleTime: Infinity,
    });
}
