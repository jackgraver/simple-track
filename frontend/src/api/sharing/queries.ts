import { useQuery } from "@tanstack/vue-query";
import { fetchGrants, fetchGrocery, fetchPeople } from "./endpoints";
import { sharingKeys } from "./keys";

export function usePeople() {
    return useQuery({ queryKey: sharingKeys.people, queryFn: fetchPeople });
}

export function useGrants() {
    return useQuery({ queryKey: sharingKeys.grants, queryFn: fetchGrants });
}

export function useGroceryMembership() {
    return useQuery({ queryKey: sharingKeys.grocery, queryFn: fetchGrocery });
}
