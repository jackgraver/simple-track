import axios, { type AxiosRequestConfig, type AxiosResponse } from 'axios';
import { config } from '~/config/env';
import { markUnauthorized, notifyFeaturesChanged, notifyUnauthorized } from '~/composables/auth/session';
import { FEATURE_DISABLED_CODE, FEATURES_HEADER, featuresHeaderDiffers } from '~/composables/auth/features';
import { isViewingOthers, notifyNotShared } from '~/composables/sharing/selection';
import { currentUserId } from '~/utils/userStorage';
import { requestOwner } from './owner';

declare module "axios" {
    interface AxiosRequestConfig {
        /**
         * The route is owner-only (no `auth.Need`) but is called from a module that may be showing
         * someone else's data, about something that isn't theirs (a catalog lookup): never send X-Owner.
         */
        selfOnly?: boolean;
    }
}

export const OWNER_HEADER = "X-Owner";
export const NOT_SHARED_CODE = "not_shared";
export const LOST_OWNER_MESSAGE = "Couldn’t tell whose data this is, so it wasn’t sent";

/** Never about anyone's module data: the server refuses X-Owner on these. */
const SELF_PATHS = ["/auth", "/admin", "/sharing"];

export const api = axios.create({
    baseURL: config.apiBase,
    headers: {
        "Content-Type": "application/json",
    },
    withCredentials: true,
    timeout: 10000,
});

export const apiGET = async <T = unknown>(url: string, config?: AxiosRequestConfig): Promise<T> => {
    const response = await api.get<T>(url, config);
    return response.data as T;
};

export const apiPOST = async <T = unknown>(
    url: string,
    data?: unknown,
    config?: AxiosRequestConfig,
): Promise<T> => {
    const response = await api.post<T>(url, data, config);
    return response.data as T;
};

export const apiPUT = async <T = unknown>(
    url: string,
    data: unknown,
    config?: AxiosRequestConfig,
): Promise<T> => {
    const response = await api.put<T>(url, data, config);
    return response.data as T;
};

export const apiPATCH = async <T = unknown>(
    url: string,
    data: unknown,
    config?: AxiosRequestConfig,
): Promise<T> => {
    const response = await api.patch<T>(url, data, config);
    return response.data as T;
};

export const apiDELETE = async <T = unknown>(url: string, config?: AxiosRequestConfig): Promise<T> => {
    const response = await api.delete<T>(url, config);
    return response.data as T;
};

function isSelfPath(url: string): boolean {
    return SELF_PATHS.some((p) => url === p || url.startsWith(`${p}/`) || url.startsWith(`${p}?`));
}

/**
 * Names the owner (owner.ts) in X-Owner. A module request made outside any query or mutation
 * function while a module shows someone else's data is refused rather than guessed: it lost its
 * owner across an `await` (use `keepOwner`), and sending it as your own could put your data in
 * their cache.
 */
api.interceptors.request.use(
    (config) => {
        const url = typeof config.url === "string" ? config.url : "";
        if (config.selfOnly || isSelfPath(url)) return config;
        const owner = requestOwner();
        if (owner === undefined && isViewingOthers()) throw new Error(LOST_OWNER_MESSAGE);
        if (owner != null && owner !== currentUserId.value) config.headers.set(OWNER_HEADER, String(owner));
        return config;
    },
    null,
    { synchronous: true },
);

/** The owner a refused request was about, when the refusal is a `not_shared` one. */
function refusedOwner(error: { response?: AxiosResponse; config?: AxiosRequestConfig }): number | null {
    if (error.response?.status !== 403 || error.response.data?.code !== NOT_SHARED_CODE) return null;
    const raw = error.config?.headers?.[OWNER_HEADER];
    const owner = Number(raw);
    return raw != null && Number.isInteger(owner) && owner > 0 ? owner : null;
}

function isAuthCredentialRequest(url: string): boolean {
    return (
        url.includes("/auth/me") ||
        url.includes("/auth/login") ||
        url.includes("/auth/register") ||
        url.includes("/auth/setup")
    );
}

// The auth requests apply the features they return themselves.
function checkFeatures(response: AxiosResponse | undefined) {
    if (!response) return;
    const reqUrl = typeof response.config?.url === "string" ? response.config.url : "";
    if (!isAuthCredentialRequest(reqUrl) && featuresHeaderDiffers(response.headers?.[FEATURES_HEADER])) {
        notifyFeaturesChanged();
    }
}

api.interceptors.response.use(
    (response) => {
        checkFeatures(response);
        return response;
    },
    (error) => {
        if (error.response?.status === 401) {
            markUnauthorized();
            const reqUrl = typeof error.config?.url === "string" ? error.config.url : "";
            if (!isAuthCredentialRequest(reqUrl)) {
                notifyUnauthorized();
            }
        }
        const refused = refusedOwner(error);
        if (refused !== null) notifyNotShared(refused);
        if (error.response?.status === 403 && error.response.data?.code === FEATURE_DISABLED_CODE) {
            notifyFeaturesChanged();
        } else {
            checkFeatures(error.response);
        }
        return Promise.reject(error);
    },
);
