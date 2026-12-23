import { useMutation, useQueryClient } from "@tanstack/vue-query";
import { CALLER_TOASTS } from "~/api/queryClient";
import { trackingKeys } from "~/api/tracking/keys";
import {
    acceptGroceryInvite,
    cancelGroceryInvite,
    declineGroceryInvite,
    inviteToGrocery,
    leaveGrocery,
    putGrant,
} from "./endpoints";
import { sharingKeys } from "./keys";
import type { SharingNode } from "./parts.gen";
import type { GrantChoice, Grants, Grocery } from "./types";

/** The response is the caller's grants after the change, so it replaces the cache. The scope sends
 *  changes one at a time: an older answer can't overwrite a newer one. */
export function useSetGrant() {
    const qc = useQueryClient();
    return useMutation({
        meta: CALLER_TOASTS,
        scope: { id: "sharing-grants" },
        mutationFn: ({ granteeId, node, access }: { granteeId: number; node: SharingNode; access: GrantChoice }) =>
            putGrant(granteeId, node, access),
        onSuccess: (grants: Grants) => qc.setQueryData(sharingKeys.grants, grants),
    });
}

/** Every grocery action answers with the caller's membership after it. */
function useGroceryAction<T>(fn: (arg: T) => Promise<Grocery>) {
    const qc = useQueryClient();
    return useMutation({
        meta: CALLER_TOASTS,
        mutationFn: fn,
        onSuccess: (g: Grocery) => qc.setQueryData(sharingKeys.grocery, g),
        // Refused, usually because someone else changed the list or withdrew the invite: show what's there now.
        onError: () => void qc.invalidateQueries({ queryKey: sharingKeys.grocery }),
        // Joining or leaving changes whose items the grocery list shows.
        onSettled: () => {
            void qc.invalidateQueries({ queryKey: trackingKeys.groceryItems });
            void qc.invalidateQueries({ queryKey: trackingKeys.grocerySuggestionsAll });
        },
    });
}

export const useInviteToGrocery = () => useGroceryAction(inviteToGrocery);
export const useAcceptGroceryInvite = () => useGroceryAction(acceptGroceryInvite);
export const useDeclineGroceryInvite = () => useGroceryAction(declineGroceryInvite);
export const useCancelGroceryInvite = () => useGroceryAction(cancelGroceryInvite);
export const useLeaveGrocery = () => useGroceryAction((_: void) => leaveGrocery());
