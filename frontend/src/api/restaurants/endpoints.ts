import { api } from "~/api/client";
import type { Dish, DishInput, Restaurant, RestaurantDetail, RestaurantInput } from "./types";

const base = "/diet/restaurants";

export async function listRestaurants() {
    const response = await api.get<{ restaurants: Restaurant[] }>(base);
    return response.data.restaurants;
}

export async function getRestaurant(id: number) {
    const response = await api.get<{ restaurant: RestaurantDetail }>(`${base}/${id}`);
    return response.data.restaurant;
}

export async function createRestaurant(payload: RestaurantInput) {
    const response = await api.post<{ restaurant: RestaurantDetail }>(base, payload);
    return response.data.restaurant;
}

export async function updateRestaurant(id: number, payload: RestaurantInput) {
    const response = await api.patch<{ restaurant: RestaurantDetail }>(`${base}/${id}`, payload);
    return response.data.restaurant;
}

export async function deleteRestaurant(id: number) {
    await api.delete(`${base}/${id}`);
}

/** Rank want-to-try restaurants, top first. A subset swaps among the places it already holds. */
export async function reorderWantToTry(ids: number[]) {
    await api.put(`${base}/want-to-try/order`, { ids });
}

export async function addDish(restaurantId: number, payload: DishInput) {
    const response = await api.post<{ dish: Dish; restaurant: RestaurantDetail }>(`${base}/${restaurantId}/dishes`, payload);
    return response.data;
}

export async function updateDish(restaurantId: number, dishId: number, payload: DishInput) {
    const response = await api.patch<{ dish: Dish; restaurant: RestaurantDetail }>(`${base}/${restaurantId}/dishes/${dishId}`, payload);
    return response.data;
}

export async function deleteDish(restaurantId: number, dishId: number) {
    const response = await api.delete<{ restaurant: RestaurantDetail }>(`${base}/${restaurantId}/dishes/${dishId}`);
    return response.data.restaurant;
}
