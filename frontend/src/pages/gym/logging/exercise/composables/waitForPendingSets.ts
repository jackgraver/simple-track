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
 * ("timeout", only when given) or any of `signals` aborts ("cancelled"). Resolves at once when
 * nothing is pending.
 */
export function waitForPendingSets(
    rows: () => readonly { status: SetRowStatus }[],
    { timeoutMs, signals = [] }: { timeoutMs?: number; signals?: readonly (AbortSignal | undefined)[] } = {},
): Promise<PendingSetsResult> {
    const active = signals.filter((s) => s != null);
    if (active.some((s) => s.aborted)) return Promise.resolve("cancelled");
    const now = settledAs(countUnsavedSets(rows()));
    if (now) return Promise.resolve(now);

    return new Promise((resolve) => {
        const done = (result: PendingSetsResult) => {
            stop();
            if (timer != null) clearTimeout(timer);
            for (const s of active) s.removeEventListener("abort", onAbort);
            resolve(result);
        };
        const onAbort = () => done("cancelled");
        const stop = watch(
            () => settledAs(countUnsavedSets(rows())),
            (result) => {
                if (result) done(result);
            },
        );
        const timer = timeoutMs != null ? setTimeout(() => done("timeout"), timeoutMs) : null;
        for (const s of active) s.addEventListener("abort", onAbort);
    });
}
