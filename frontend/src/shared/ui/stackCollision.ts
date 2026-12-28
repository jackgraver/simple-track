import type { Draggable, Droppable, DroppableInput } from "@dnd-kit/dom";
import { isSortable } from "@dnd-kit/vue/sortable";

type CollisionDetector = NonNullable<DroppableInput["collisionDetector"]>;
type Span = { top: number; height: number };

/**
 * How far the held item's leading edge is past the middle of `other`, in px: positive once they should
 * swap. Measuring from the edge leaves the pair settled after a swap whatever their heights; dnd-kit's
 * default (the pointer is inside `other`) swaps a short item and a tall one back and forth.
 */
export function pastMiddle(held: Span, other: Span, otherIsBelow: boolean): number {
    const middle = other.top + other.height / 2;
    return otherIsBelow ? held.top + held.height - middle : middle - held.top;
}

/** Collision rule for a one-column `Sortable` whose items differ in height. */
export const stackCollision: CollisionDetector = (input) => {
    // The detector is typed with dnd-kit's DOM-free base classes; in a browser they are always these.
    const droppable = input.droppable as unknown as Droppable;
    const source = input.dragOperation.source as unknown as Draggable | null;
    const { shape } = input.dragOperation;
    if (!shape || !droppable.shape || !isSortable(source) || !isSortable(droppable)) return null;
    const collision = (value: number) => ({ id: droppable.id, value, type: 0, priority: 2 });
    if (droppable.id === source.id) return collision(0);

    // offsetHeight, because the held item's shape includes the lift scale.
    const height = source.element instanceof HTMLElement ? source.element.offsetHeight : shape.current.boundingRectangle.height;
    const held = { top: shape.current.center.y - height / 2, height };
    const { top, height: otherHeight } = droppable.shape.boundingRectangle;
    const otherIsBelow = droppable.index > source.index;
    if (pastMiddle(held, { top, height: otherHeight }, otherIsBelow) <= 0) return null;
    // The furthest one passed wins, so a fast drag lands where it is let go.
    return collision(1 + Math.abs(droppable.index - source.index));
};
