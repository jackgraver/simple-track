import type { BlockType } from "~/api/workout/types";
import type { MenuItem } from "~/shared/ui";
import type { BlockKind } from "./kind";
import { cardioKind } from "./cardio/kind";
import { liftsKind } from "./lifts/kind";
import { mobilityKind } from "./mobility/kind";

/** In the order the block picker lists them. No components here: every gym page loads this file. */
export const BLOCK_KINDS: Record<BlockType, BlockKind> = {
    mobility: mobilityKind,
    lifts: liftsKind,
    cardio: cardioKind,
};

export const blockPickerItems: MenuItem[] = Object.entries(BLOCK_KINDS).map(([key, { label, icon }]) => ({ key, label, icon }));
