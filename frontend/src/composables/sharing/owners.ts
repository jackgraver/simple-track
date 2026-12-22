import { computed, hasInjectionContext, inject, watch, type InjectionKey, type Ref } from "vue";
import type { Owner } from "~/api/owner";
import { dropOwnerClients } from "~/api/queryClient";
import { SHARING_PARTS, type SharingNode } from "~/api/sharing/parts.gen";
import { atLeast, grantsFrom, refreshIncomingShares, resolveAccess, sharersOf, useIncomingShares } from "~/api/sharing/owners";
import type { Access } from "~/api/sharing/types";
import { isAuthenticated } from "~/composables/auth/session";
import { toast } from "~/composables/toast/useToast";
import { isViewingOthers, selectedOwner, selectOwner, setNotSharedHandler, type ShareModule } from "./selection";

/** Whose data a subtree shows: the route's module and the owner picked for it, fixed while mounted. */
export type OwnerScope = { readonly module: ShareModule | undefined; readonly owner: Owner };

/** How many person switchers the page shows: without one, AccessGate says whose data it is. */
export const switcherCountKey: InjectionKey<Ref<number>> = Symbol("switcherCount");

export const ownerScopeKey: InjectionKey<OwnerScope> = Symbol("ownerScope");

const OWN: OwnerScope = { module: undefined, owner: null };

/** The OwnerScope a dialog opened now should show, so it acts on the same person as the page. */
let active: OwnerScope = OWN;

export function activeOwnerScope(): OwnerScope {
    return active;
}

export function setActiveOwnerScope(scope: OwnerScope): () => void {
    active = scope;
    return () => {
        if (active === scope) active = OWN;
    };
}

export function useOwnerScope(): OwnerScope {
    // Composables that ask are also run outside a component (tests, replays): that is your own data.
    return hasInjectionContext() ? inject(ownerScopeKey, OWN) : OWN;
}

/**
 * What the signed-in user may do in the scope's data: everything on their own, else what the
 * owner's grants give (`resolveAccess`). For hiding actions only; the server refuses the rest.
 * Unknown while the grants load, which hides write actions rather than flashing them.
 */
export function useShareAccess() {
    const scope = useOwnerScope();
    const { owner } = scope;
    const { grants } = useIncomingShares(() => owner !== null);
    const can = (node: SharingNode, need: Access = "write") => {
        if (owner === null) return true;
        const mine = grantsFrom(grants.data.value?.incoming ?? [], owner, node.split(".")[0] as SharingNode);
        return atLeast(resolveAccess(mine, node), need);
    };
    const pending = computed(() => owner !== null && grants.isPending.value);
    return { owner, isOwn: owner === null, pending, can };
}

/** The people who can be switched to in `module`, the signed-in user aside. */
export function useSharers(module: () => ShareModule | undefined) {
    const { grants, people } = useIncomingShares(() => isAuthenticated.value && module() !== undefined);
    return computed(() => {
        const m = module();
        return m ? sharersOf(grants.data.value, people.data.value, m) : [];
    });
}

/** Whether the page's person switcher has anything to offer: someone shares this module, or it shows them now. */
export function useSwitcherShown() {
    const scope = useOwnerScope();
    const sharers = useSharers(() => scope.module);
    return computed(() => scope.module !== undefined && (sharers.value.length > 0 || scope.owner !== null));
}

function labelOf(module: ShareModule): string {
    return SHARING_PARTS.find((p) => p.node === module)?.label ?? module;
}

/**
 * Mount once at the app root. A module showing someone who no longer shares it (revoked, or a
 * feature turned off) goes back to the user's own data with a toast. A `not_shared` refusal
 * refetches the grants to find out; a refusal that only lacked write access changes nothing here.
 */
export function useOwnerFallback(): void {
    const { grants, people } = useIncomingShares(() => isAuthenticated.value && isViewingOthers());
    setNotSharedHandler(() => void refreshIncomingShares());
    watch(
        () => grants.data.value,
        (data) => {
            if (!data) return;
            const modules = SHARING_PARTS.map((p) => p.node).filter((n): n is ShareModule => !n.includes("."));
            for (const module of modules) {
                const owner = selectedOwner(module);
                if (owner === null) continue;
                if (data.incoming.some((g) => g.owner_id === owner && g.node === module && g.active)) continue;
                selectOwner(module, null);
                const name = people.data.value?.find((p) => p.id === owner)?.username ?? "They";
                toast.push(`${name} isn’t sharing ${labelOf(module)} with you any more`, "info");
                if (!data.incoming.some((g) => g.owner_id === owner && g.active)) dropOwnerClients(owner);
            }
        },
    );
}
