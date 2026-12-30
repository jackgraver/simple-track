import { reactive } from "vue";
import type { Owner } from "~/api/owner";
import type { SharingNode } from "~/api/sharing/parts.gen";

/** What a route that only changes data needs: write on a part, or your own data. */
export type RouteAccess = SharingNode | "own";

/** A module's root node: what a person switcher picks an owner for. */
export type ShareModule = Exclude<SharingNode, `${string}.${string}`>;

/**
 * Whose data each module shows, chosen per module: looking at Alice's diet leaves your gym yours.
 * Kept in memory only, so a relaunch always opens on your own data.
 */
const selected = reactive<Partial<Record<ShareModule, number>>>({});

export function selectedOwner(module: ShareModule | undefined): Owner {
    return module ? (selected[module] ?? null) : null;
}

export function selectOwner(module: ShareModule, owner: Owner): void {
    if (owner === null) delete selected[module];
    else selected[module] = owner;
}

/** Back to your own data: in every module, or only where `owner` was shown. */
export function resetOwners(owner?: number): ShareModule[] {
    const reset: ShareModule[] = [];
    for (const [module, id] of Object.entries(selected) as [ShareModule, number][]) {
        if (owner !== undefined && id !== owner) continue;
        delete selected[module];
        reset.push(module);
    }
    return reset;
}

export function isViewingOthers(): boolean {
    return Object.keys(selected).length > 0;
}

let notSharedHandler: ((owner: number) => void) | null = null;

/** Called when the server refused a request about `owner`'s data (403 `not_shared`). */
export function setNotSharedHandler(fn: ((owner: number) => void) | null): void {
    notSharedHandler = fn;
}

export function notifyNotShared(owner: number): void {
    notSharedHandler?.(owner);
}
