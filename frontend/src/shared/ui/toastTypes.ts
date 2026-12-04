export type ToastTone = "success" | "error" | "info";
export type ToastAction = { label: string; onClick: () => void };
export type ToastItem = {
    id: number;
    message: string;
    tone: ToastTone;
    action?: ToastAction;
    duration: number;
    /** High-priority toasts (errors, actions by default) aren't replaced by a plain toast; see useToast. */
    priority?: boolean;
    open: boolean;
};
