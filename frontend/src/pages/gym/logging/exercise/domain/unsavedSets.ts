import type { UnsavedSetCounts } from "../composables/waitForPendingSets";

const sets = (n: number) => `${n} ${n === 1 ? "set" : "sets"}`;

export function unsavedSetsSummary({ failed, pending }: UnsavedSetCounts, online: boolean): string {
    const waiting = online ? "still saving" : "waiting for connection";
    if (failed > 0) {
        const parts = [`${sets(failed)} didn't save`];
        if (pending > 0) parts.push(`${pending} ${waiting}`);
        return `${parts.join(", ")}. Finish once they've all saved.`;
    }
    if (pending === 0) return "All sets saved.";
    const then = online ? "Finishes once saved." : "Finishes once you're back online.";
    return `${sets(pending)} ${waiting}. ${then}`;
}
