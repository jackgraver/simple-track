import { useInfiniteQuery, useQuery } from "@tanstack/vue-query";
import { computed, type MaybeRefOrGetter, toValue } from "vue";
import { isAdmin } from "~/composables/auth/session";
import { fetchAuthEvents, fetchUsers, inspectSetupLink } from "./endpoints";
import { accountKeys } from "./keys";
import type { AdminUsersResponse } from "./types";

export function useAdminUsers() {
    return useQuery({
        queryKey: accountKeys.users,
        queryFn: fetchUsers,
        select: (r: AdminUsersResponse) => r.users,
        enabled: computed(() => isAdmin.value),
    });
}

/** The feature registry; same request and cache entry as useAdminUsers. */
export function useFeatureCatalog() {
    return useQuery({
        queryKey: accountKeys.users,
        queryFn: fetchUsers,
        select: (r: AdminUsersResponse) => r.features,
        enabled: computed(() => isAdmin.value),
    });
}

export function useAuthEvents() {
    return useInfiniteQuery({
        queryKey: accountKeys.events,
        queryFn: ({ pageParam }) => fetchAuthEvents(pageParam || undefined),
        initialPageParam: 0,
        getNextPageParam: (last) => (last.length < 50 ? undefined : last[last.length - 1]?.id),
        enabled: computed(() => isAdmin.value),
    });
}

/** Not cached: the link's state is what matters, and it changes once it's used. */
export function useSetupLinkInfo(token: MaybeRefOrGetter<string>) {
    return useQuery({
        queryKey: computed(() => accountKeys.setupLink(toValue(token))),
        queryFn: () => inspectSetupLink(toValue(token)),
        retry: false,
        gcTime: 0,
        staleTime: Infinity,
    });
}
