import { useMutation, useQueryClient } from "@tanstack/vue-query";
import { CALLER_TOASTS } from "~/api/queryClient";
import {
    changePassword,
    completeSetup,
    createSetupLink,
    createUser,
    setUserDisabled,
    setUserFeature,
    updateProfileColor,
} from "./endpoints";
import { accountKeys } from "./keys";
import type { FeatureSetting } from "./types";

/** Account changes also write audit events, so both lists refresh. */
function useInvalidateAccounts() {
    const qc = useQueryClient();
    return () => {
        void qc.invalidateQueries({ queryKey: accountKeys.users });
        void qc.invalidateQueries({ queryKey: accountKeys.events });
    };
}

export function useCreateUser() {
    const invalidate = useInvalidateAccounts();
    return useMutation({ meta: CALLER_TOASTS, mutationFn: createUser, onSettled: invalidate });
}

export function useCreateSetupLink() {
    const invalidate = useInvalidateAccounts();
    return useMutation({ meta: CALLER_TOASTS, mutationFn: createSetupLink, onSettled: invalidate });
}

export function useSetUserDisabled() {
    const invalidate = useInvalidateAccounts();
    return useMutation({
        meta: CALLER_TOASTS, // settings/users toasts the error
        mutationFn: ({ id, disabled }: { id: number; disabled: boolean }) => setUserDisabled(id, disabled),
        onSettled: invalidate,
    });
}

export function useSetUserFeature() {
    const invalidate = useInvalidateAccounts();
    return useMutation({
        meta: CALLER_TOASTS, // FeaturesOverlay toasts the error
        mutationFn: ({ id, feature, value }: { id: number; feature: string; value: FeatureSetting }) =>
            setUserFeature(id, feature, value),
        onSettled: invalidate,
    });
}

export function useUpdateProfileColor() {
    const qc = useQueryClient();
    return useMutation({
        meta: CALLER_TOASTS,
        mutationFn: updateProfileColor,
        onSettled: () => void qc.invalidateQueries({ queryKey: accountKeys.users }),
    });
}

export function useChangePassword() {
    return useMutation({
        meta: CALLER_TOASTS,
        mutationFn: ({ current, next }: { current: string; next: string }) => changePassword(current, next),
    });
}

export function useCompleteSetup() {
    return useMutation({
        meta: CALLER_TOASTS,
        mutationFn: ({ token, password }: { token: string; password: string }) => completeSetup(token, password),
    });
}
