import type { QueryClient } from "@tanstack/vue-query";
import { getApiErrorMessage } from "~/api/httpError";
import { removeRow, reorderSlots } from "~/api/listCache";
import { useOptimisticMutation, useServerMutation } from "~/api/optimistic";
import { upsertRow } from "./cache";
import { addDish, createRestaurant, deleteDish, deleteRestaurant, reorderWantToTry, setCover, updateDish, updateRestaurant } from "./endpoints";
import { restaurantKeys, restaurantMutationKeys } from "./keys";
import type { Dish, DishInput, Restaurant, RestaurantDetail, RestaurantInput } from "./types";

function storeDetail(qc: QueryClient, detail: RestaurantDetail) {
    qc.setQueryData(restaurantKeys.detail(detail.ID), detail);
    qc.setQueryData<Restaurant[]>(restaurantKeys.list, (old) => (old ? upsertRow(old, detail) : old));
}

export function useCreateRestaurant() {
    return useServerMutation<RestaurantInput, RestaurantDetail>({
        mutationKey: restaurantMutationKeys.create,
        mutationFn: createRestaurant,
        reconcile: (detail, _v, qc) => storeDetail(qc, detail),
        invalidate: () => [restaurantKeys.list],
        errorMessage: (err) => getApiErrorMessage(err, "Couldn't add the restaurant"),
    });
}

export function useUpdateRestaurant() {
    return useServerMutation<{ id: number; payload: RestaurantInput }, RestaurantDetail>({
        mutationKey: restaurantMutationKeys.update,
        mutationFn: ({ id, payload }) => updateRestaurant(id, payload),
        reconcile: (detail, _v, qc) => storeDetail(qc, detail),
        invalidate: () => [restaurantKeys.list],
        errorMessage: (err) => getApiErrorMessage(err, "Couldn't save the restaurant"),
    });
}

export function useSetCover() {
    return useServerMutation<{ id: number; url: string | null }, RestaurantDetail>({
        mutationKey: restaurantMutationKeys.cover,
        mutationFn: ({ id, url }) => setCover(id, url),
        reconcile: (detail, _v, qc) => storeDetail(qc, detail),
        invalidate: () => [restaurantKeys.list],
        errorMessage: (err) => getApiErrorMessage(err, "Couldn't save the cover"),
    });
}

export function useDeleteRestaurant() {
    return useServerMutation<number, void>({
        mutationKey: restaurantMutationKeys.remove,
        mutationFn: deleteRestaurant,
        reconcile: (_d, id, qc) => {
            qc.removeQueries({ queryKey: restaurantKeys.detail(id), exact: true });
            qc.setQueryData<Restaurant[]>(restaurantKeys.list, (old) => old && removeRow(old, { id }));
        },
        invalidate: () => [restaurantKeys.list],
        errorMessage: (err) => getApiErrorMessage(err, "Couldn't delete the restaurant"),
    });
}

/** Optimistic, in one scope so quick successive moves reach the server in order. */
export function useReorderWantToTry() {
    return useOptimisticMutation<number[], void>({
        mutationKey: restaurantMutationKeys.reorder,
        mutationFn: reorderWantToTry,
        scope: () => ({ id: "restaurants:want-to-try-order" }),
        optimistic: () => [{ queryKey: restaurantKeys.list, apply: (old: Restaurant[], ids) => reorderSlots(old, ids) }],
        invalidate: () => [restaurantKeys.list],
        errorMessage: (err) => getApiErrorMessage(err, "Couldn't reorder"),
    });
}

type DishResult = { dish: Dish; restaurant: RestaurantDetail };

export function useAddDish() {
    return useServerMutation<{ restaurantId: number; payload: DishInput }, DishResult>({
        mutationKey: restaurantMutationKeys.addDish,
        mutationFn: ({ restaurantId, payload }) => addDish(restaurantId, payload),
        reconcile: ({ restaurant }, _v, qc) => storeDetail(qc, restaurant),
        invalidate: () => [restaurantKeys.list],
        errorMessage: (err) => getApiErrorMessage(err, "Couldn't add the dish"),
    });
}

export function useUpdateDish() {
    return useServerMutation<{ restaurantId: number; dishId: number; payload: DishInput }, DishResult>({
        mutationKey: restaurantMutationKeys.updateDish,
        mutationFn: ({ restaurantId, dishId, payload }) => updateDish(restaurantId, dishId, payload),
        reconcile: ({ restaurant }, _v, qc) => storeDetail(qc, restaurant),
        invalidate: () => [restaurantKeys.list],
        errorMessage: (err) => getApiErrorMessage(err, "Couldn't save the dish"),
    });
}

export function useDeleteDish() {
    return useServerMutation<{ restaurantId: number; dishId: number }, RestaurantDetail>({
        mutationKey: restaurantMutationKeys.removeDish,
        mutationFn: ({ restaurantId, dishId }) => deleteDish(restaurantId, dishId),
        reconcile: (restaurant, _v, qc) => storeDetail(qc, restaurant),
        invalidate: () => [restaurantKeys.list],
        errorMessage: (err) => getApiErrorMessage(err, "Couldn't delete the dish"),
    });
}
