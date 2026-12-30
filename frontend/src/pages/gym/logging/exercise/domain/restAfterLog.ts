import type { SetSide } from "~/api/workout/types";
import { otherSide } from "./unilateral";

export type RestAfterLog =
    | { kind: "start" }
    /** A first side: the clock starts, waiting on the switch to `nextSide`. */
    | { kind: "startSwitch"; nextSide: SetSide }
    /** The second side: rest keeps counting from the first. */
    | { kind: "endSwitch" };

/** What the rest clock does when a new set is logged. `side` is null for a bilateral set. */
export function restAfterLog(side: SetSide | null, completesPair: boolean): RestAfterLog {
    if (!side) return { kind: "start" };
    return completesPair ? { kind: "endSwitch" } : { kind: "startSwitch", nextSide: otherSide(side) };
}
