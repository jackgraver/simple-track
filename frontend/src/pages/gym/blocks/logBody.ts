import type { Exercise, LogBlock } from "~/api/workout/types";

export type LogBodyProps = {
    block: LogBlock;
    current: boolean;
    /** Text typed into the body's add field. The parent holds it, since a collapsed block has no body. */
    draft: string;
};

/** What a block's body asks the logger to do. One event for every type, because Vue puts listeners a
 *  body doesn't declare on its root element. */
export type LogBodyAction =
    | { type: "open-exercise"; exerciseId: number }
    | { type: "add-exercise"; exerciseId: number; exercise?: Exercise }
    | { type: "remove-exercise"; exerciseId: number }
    | { type: "set-exercise-skipped"; exerciseId: number; skipped: boolean }
    | { type: "open-cardio" }
    | { type: "set-mobility"; checked: string[] }
    | { type: "set-mobility-items"; items: string[] }
    | { type: "set-draft"; text: string };

export type LogBodyEmits = { act: [action: LogBodyAction] };
