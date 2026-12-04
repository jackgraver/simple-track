import { watch } from "vue";
import type { SetRowStatus } from "~/api/workout/setsCache";

export type UnsavedSetCounts = { failed: number; pending: number };

export type PendingSetsResult = "saved" | "failed" | "timeout" | "cancelled";

export function countUnsavedSets(rows: readonly { status: SetRowStatus }[]): UnsavedSetCounts {
    let failed = 0;
    let pending = 0;
    for (const row of rows) {
        if (row.status === "error") failed++;
        else if (row.status === "pending") pending++;
    }
    return { failed, pending };
}

const settledAs = ({ failed, pending }: UnsavedSetCounts): "saved" | "failed" | null => {
    if (failed > 0) return "failed";
    return pending === 0 ? "saved" : null;
};

/**
 * Waits until no set is pending ("saved"), any set has failed ("failed"), `timeoutMs` passes
 * ("timeout") or `signal` aborts ("cancelled"). Resolves at once when nothing is pending.
 */
export function waitForPendingSets(
    rows: () => readonly { status: SetRowStatus }[],
    timeoutMs: number,
    signal?: AbortSignal,
): Promise<PendingSetsResult> {
    if (signal?.aborted) return Promise.resolve("cancelled");
    const now = settledAs(countUnsavedSets(rows()));
    if (now) return Promise.resolve(now);

    return new Promise((resolve) => {
        const done = (result: PendingSetsResult) => {
            stop();
            clearTimeout(timer);
            signal?.removeEventListener("abort", onAbort);
            resolve(result);
        };
        const onAbort = () => done("cancelled");
        const stop = watch(
            () => settledAs(countUnsavedSets(rows())),
            (result) => {
                if (result) done(result);
            },
        );
        const timer = setTimeout(() => done("timeout"), timeoutMs);
        signal?.addEventListener("abort", onAbort);
    });
}
