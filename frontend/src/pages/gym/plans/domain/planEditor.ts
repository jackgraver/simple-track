import type { PlanBlock, PlanBlockConfig, WorkoutPlan } from "~/api/workout/types";
import type { Now } from "./frequency";

/** Shared by every `blocks/<type>/PlanEditor.vue`, which must declare all of it: Vue puts undeclared
 *  props and listeners on the component's root element. */
export type PlanEditorProps = { plan: WorkoutPlan; block: PlanBlock; now: Now; readonly: boolean };

/** `save` carries the block's own fields; the page sends them and shows the save state in the heading. */
export type PlanEditorEmits = { save: [config: PlanBlockConfig] };
