import { apiGET } from "~/api/client";

/** One page of a picker's server search; each picker route has its own response shape. */
export async function searchRoute(path: string, params: Record<string, unknown>, signal?: AbortSignal): Promise<unknown> {
    return apiGET<unknown>(path, { params, signal });
}
