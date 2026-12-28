<script lang="ts">
import { useDeepSignal } from "@dnd-kit/vue/composables";
import { useSortable } from "@dnd-kit/vue/sortable";
import { cloneVNode, computed, defineComponent, h, ref, watch, watchEffect, type ComponentPublicInstance, type PropType } from "vue";
import { reduceMotion, reorder as tuning } from "./motion";
import { stackCollision } from "./stackCollision";

/**
 * One item of a `Sortable`. Wraps its content in `tag`, or with `as-child` makes its single child the
 * item (for a component that renders its own `<li>`, such as `ListRow`).
 *
 * `variant` sets how a picked-up item looks (style.css): a `card` lifts with a shadow; a `row` lifts as
 * a solid row and leaves an empty slot behind, for rows that share one card; `plain` only scales, for
 * content that draws its own lifted look from the slot's `dragging`.
 *
 * `handle` (a CSS selector inside the item) limits pick-up to that part, for an item whose content has
 * controls or a `Sortable` of its own. The handle then needs `select-none` itself.
 *
 * `uneven` is for a one-column list whose items differ a lot in height: they swap when the held one's
 * edge passes the other's middle, not when the pointer is over it.
 *
 * The slot gets `dragging` and `position`, the index the item would have if dropped now. `held` fires
 * when it is picked up, before dnd-kit measures the list, and again once it has settled after the drop.
 */
export default defineComponent({
    name: "SortableItem",
    props: {
        id: { type: [String, Number] as PropType<string | number>, required: true },
        index: { type: Number, required: true },
        disabled: { type: Boolean, default: false },
        tag: { type: String, default: "div" },
        asChild: { type: Boolean, default: false },
        variant: { type: String as PropType<"card" | "row" | "plain">, default: "card" },
        handle: { type: String, default: "" },
        uneven: { type: Boolean, default: false },
    },
    emits: { held: (_held: boolean, _position: number) => true },
    setup(props, { slots, emit }) {
        const el = ref<HTMLElement | ComponentPublicInstance | null>(null);
        const root = computed(() => {
            const node = el.value && "$el" in el.value ? el.value.$el : el.value;
            return node instanceof HTMLElement ? node : null;
        });
        const transition = computed(() =>
            reduceMotion() ? null : { duration: tuning.duration * 1000, easing: "cubic-bezier(0.25, 1, 0.5, 1)" },
        );
        const { sortable, isDragging, isDropping, isDragSource } = useSortable({
            id: () => props.id,
            index: () => props.index,
            disabled: () => props.disabled,
            transition,
            collisionDetector: () => (props.uneven ? stackCollision : undefined),
            element: el,
            handle: () => (props.handle ? root.value?.querySelector<HTMLElement>(props.handle) : undefined),
        });

        const tracked = useDeepSignal(sortable);
        const position = computed(() => tracked.value.index);
        watch(
            () => isDragSource.value || isDragging.value || isDropping.value,
            (held) => emit("held", held, position.value),
            { flush: "sync" },
        );

        // On the item's own root even when a child component (ListRow) passes attributes elsewhere;
        // dnd-kit's placeholder is a clone, so it carries it too.
        watchEffect(() => {
            if (root.value) root.value.dataset.sortable = props.variant;
        });

        return () => {
            const extra = {
                ref: el,
                class: props.disabled || props.handle ? "" : "select-none [-webkit-touch-callout:none]",
            };
            const children = slots.default?.({ dragging: isDragging.value, position: position.value }) ?? [];
            const child = children[0];
            if (props.asChild && child) return cloneVNode(child, extra, true);
            return h(props.tag, extra, children);
        };
    },
});
</script>
