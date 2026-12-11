import axios, { type AxiosRequestConfig, type AxiosResponse } from 'axios';
import { config } from '~/config/env';
import { markUnauthorized, notifyFeaturesChanged, notifyUnauthorized } from '~/composables/auth/session';
import { FEATURE_DISABLED_CODE, FEATURES_HEADER, featuresHeaderDiffers } from '~/composables/auth/features';

export const api = axios.create({
    baseURL: config.apiBase,
    headers: {
        "Content-Type": "application/json",
    },
    withCredentials: true,
    timeout: 10000,
});

export const apiClient = api;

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
        if (error.response?.status === 403 && error.response.data?.code === FEATURE_DISABLED_CODE) {
            notifyFeaturesChanged();
        } else {
            checkFeatures(error.response);
        }
        return Promise.reject(error);
    },
);
