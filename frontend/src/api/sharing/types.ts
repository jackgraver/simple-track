import type { FeatureKey } from "~/composables/auth/features";
import type { SharingNode } from "./parts.gen";

export type Access = "read" | "write";

/** What PUT /sharing/grants takes: inherit removes the grant (a part then follows its module). */
export type GrantChoice = Access | "inherit";

export interface Person {
    id: number;
    username: string;
    profile_color: string;
    features: FeatureKey[];
}

export interface OutgoingGrant {
    grantee_id: number;
    node: SharingNode;
    access: Access;
}

/** `active` is false while either side has the module's feature off. */
export interface IncomingGrant {
    owner_id: number;
    node: SharingNode;
    access: Access;
    active: boolean;
}

export interface Grants {
    outgoing: OutgoingGrant[];
    incoming: IncomingGrant[];
}

export interface GroceryMember {
    user_id: number;
    username: string;
    profile_color: string;
    status: "pending" | "accepted";
    invited_by: number | null;
}

export interface GroceryList {
    id: number;
    members: GroceryMember[];
}

export interface Grocery {
    list: GroceryList | null;
    invites: GroceryList[];
}
