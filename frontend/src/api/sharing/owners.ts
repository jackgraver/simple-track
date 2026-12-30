import { queryOptions, useQuery } from "@tanstack/vue-query";
import { computed, type MaybeRefOrGetter, toValue } from "vue";
import { queryClient, STALE } from "~/api/queryClient";
import { fetchGrants, fetchPeople } from "./endpoints";
import { sharingKeys } from "./keys";
import type { SharingNode } from "./parts.gen";
import type { Access, Grants, IncomingGrant, Person } from "./types";

/** Same keys as the settings page's `useGrants` / `usePeople`, so they share one cache entry. */
export const grantsQuery = queryOptions({ queryKey: sharingKeys.grants, queryFn: fetchGrants, staleTime: STALE.default });
export const peopleQuery = queryOptions({ queryKey: sharingKeys.people, queryFn: fetchPeople, staleTime: STALE.catalog });

export type AccessLevel = Access | "none";

const RANK: Record<AccessLevel, number> = { none: 0, read: 1, write: 2 };

export function moduleOf(node: SharingNode): SharingNode {
    return node.split(".")[0] as SharingNode;
}

function covers(grant: SharingNode, node: SharingNode): boolean {
    return grant === node || node.startsWith(`${grant}.`);
}

/**
 * The access one owner's grants give on `node`: none without a grant on its module, else the
 * lowest grant on its path. The same rule as the server's `sharing.Resolve`; only for hiding
 * actions, the server decides.
 */
export function resolveAccess(grants: ReadonlyMap<SharingNode, Access>, node: SharingNode): AccessLevel {
    let got: AccessLevel | undefined = grants.get(moduleOf(node));
    if (got === undefined) return "none";
    for (const [n, a] of grants) {
        if (covers(n, node) && RANK[a] < RANK[got]) got = a;
    }
    return got;
}

export function atLeast(have: AccessLevel, need: Access): boolean {
    return RANK[have] >= RANK[need];
}

/** One owner's active grants to the signed-in user in `module`, by node. */
export function grantsFrom(incoming: readonly IncomingGrant[], owner: number, module: SharingNode): Map<SharingNode, Access> {
    return new Map(
        incoming.filter((g) => g.owner_id === owner && g.active && moduleOf(g.node) === module).map((g) => [g.node, g.access]),
    );
}

/** People whose grant on `module` itself is active: they can be switched to there. */
export function sharersOf(grants: Grants | undefined, people: readonly Person[] | undefined, module: SharingNode): Person[] {
    const ids = new Set((grants?.incoming ?? []).filter((g) => g.node === module && g.active).map((g) => g.owner_id));
    return (people ?? []).filter((p) => ids.has(p.id));
}

/**
 * What others share with the signed-in user, from the own-data cache wherever it is called from:
 * a page showing someone else's data has their cache injected, but these are always yours.
 */
export function useIncomingShares(enabled: MaybeRefOrGetter<boolean> = true) {
    const on = computed(() => toValue(enabled));
    const grants = useQuery({ ...grantsQuery, enabled: on }, queryClient);
    const people = useQuery({ ...peopleQuery, enabled: on }, queryClient);
    return { grants, people };
}

/** Fetch the grants again (after a refusal: they may have changed). */
export function refreshIncomingShares(): Promise<Grants | undefined> {
    return queryClient.fetchQuery({ ...grantsQuery, staleTime: 0 }).catch(() => undefined);
}
