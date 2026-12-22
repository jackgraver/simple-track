import { apiDELETE, apiGET, apiPOST, apiPUT } from "~/api/client";
import type { SharingNode } from "./parts.gen";
import type { GrantChoice, Grants, Grocery, Person } from "./types";

export async function fetchPeople(): Promise<Person[]> {
    return apiGET<Person[]>("/sharing/people");
}

export async function fetchGrants(): Promise<Grants> {
    return apiGET<Grants>("/sharing/grants");
}

export async function putGrant(granteeId: number, node: SharingNode, access: GrantChoice): Promise<Grants> {
    return apiPUT<Grants>("/sharing/grants", { grantee_id: granteeId, node, access });
}

export async function fetchGrocery(): Promise<Grocery> {
    return apiGET<Grocery>("/sharing/grocery");
}

export async function inviteToGrocery(userId: number): Promise<Grocery> {
    return apiPOST<Grocery>("/sharing/grocery/invites", { user_id: userId });
}

export async function acceptGroceryInvite(listId: number): Promise<Grocery> {
    return apiPOST<Grocery>(`/sharing/grocery/invites/${listId}/accept`);
}

export async function declineGroceryInvite(listId: number): Promise<Grocery> {
    return apiDELETE<Grocery>(`/sharing/grocery/invites/${listId}`);
}

export async function cancelGroceryInvite(userId: number): Promise<Grocery> {
    return apiDELETE<Grocery>(`/sharing/grocery/members/${userId}`);
}

export async function leaveGrocery(): Promise<Grocery> {
    return apiPOST<Grocery>("/sharing/grocery/leave");
}
