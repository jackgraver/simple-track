<script lang="ts">
import { useSortable } from "@dnd-kit/vue/sortable";
import { cloneVNode, computed, defineComponent, h, ref, watchEffect, type ComponentPublicInstance, type PropType } from "vue";
import { reduceMotion, reorder as tuning } from "./motion";

/**
 * One item of a `Sortable`. Wraps its content in `tag`, or with `as-child` makes its single child the
 * item (for a component that renders its own `<li>`, such as `ListRow`).
 *
 * `variant` sets how a picked-up item looks (style.css): a `card` lifts with a shadow; a `row` lifts as
 * a solid row and leaves an empty slot behind, for rows that share one card; `plain` only scales, for
 * content that draws its own lifted look from the slot's `dragging`.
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
    },
    setup(props, { slots }) {
        const el = ref<HTMLElement | ComponentPublicInstance | null>(null);
        const transition = computed(() =>
            reduceMotion() ? null : { duration: tuning.duration * 1000, easing: "cubic-bezier(0.25, 1, 0.5, 1)" },
        );
        const { isDragging } = useSortable({
            id: () => props.id,
            index: () => props.index,
            disabled: () => props.disabled,
            transition,
            element: el,
        });

        // On the item's own root even when a child component (ListRow) passes attributes elsewhere;
        // dnd-kit's placeholder is a clone, so it carries it too.
        watchEffect(() => {
            const node = el.value && "$el" in el.value ? el.value.$el : el.value;
            if (node instanceof HTMLElement) node.dataset.sortable = props.variant;
        });

        return () => {
            const extra = {
                ref: el,
                class: props.disabled ? "" : "select-none [-webkit-touch-callout:none]",
            };
            const children = slots.default?.({ dragging: isDragging.value }) ?? [];
            const child = children[0];
            if (props.asChild && child) return cloneVNode(child, extra, true);
            return h(props.tag, extra, children);
        };
    },
});
</script>
