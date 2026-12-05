import type { LiftGain } from "~/pages/gym/logging/domain/sessionSummary";

// Gains are success, drops are warn (a lighter day isn't an error, so never danger), unchanged and
// first-time are neutral. Always a word or sign too.
export type LiftDelta = { text: string; tone: "up" | "down" | "flat" };

export function liftDelta(l: LiftGain): LiftDelta {
    if (l.deltaWeight == null) return { text: "First time", tone: "flat" };
    if (l.deltaWeight > 0) return { text: `+${l.deltaWeight} lb`, tone: "up" };
    if (l.deltaWeight < 0) return { text: `−${Math.abs(l.deltaWeight)} lb`, tone: "down" };
    if (l.deltaReps && l.deltaReps > 0) return { text: `+${l.deltaReps} ${l.deltaReps === 1 ? "rep" : "reps"}`, tone: "up" };
    if (l.deltaReps && l.deltaReps < 0) return { text: `−${Math.abs(l.deltaReps)} reps`, tone: "down" };
    return { text: "Same as last", tone: "flat" };
}

export const liftDeltaClass = { up: "text-success", down: "text-warn", flat: "text-fg-muted" } as const;

export const topSetText = (l: LiftGain) => `Top set ${l.top.weight > 0 ? `${l.top.weight} lb` : "BW"} × ${l.top.reps}`;
